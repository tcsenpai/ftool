package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Build the binary once, run real CLI invocations against it. This is the honest
// check: it exercises arg parsing, the JSON envelope, and the SSH guard exactly
// as the agent will hit them.

var bin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ftool-test")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "ftool")
	build := exec.Command("go", "build", "-o", bin, ".")
	if outp, err := build.CombinedOutput(); err != nil {
		panic("build failed: " + string(outp))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// run executes ftool and returns the parsed JSON object + raw exit success.
func run(t *testing.T, env []string, args ...string) (map[string]any, bool) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	outp, err := cmd.CombinedOutput()
	var m map[string]any
	if jerr := json.Unmarshal(outp, &m); jerr != nil {
		t.Fatalf("output not JSON: %q (err %v)", string(outp), jerr)
	}
	return m, err == nil
}

func TestWriteReadRoundtripWithShellHostileContent(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f.txt")
	// Content that would shred a heredoc: quotes, $, backticks, newlines, unicode.
	content := "line1 'single' \"double\"\n$VAR `cmd` \\backslash\nüñîçödé 日本語\n"

	m, ok := run(t, nil, "write", p, "--b64", b64(content))
	if !ok || m["ok"] != true {
		t.Fatalf("write failed: %v", m)
	}
	if m["created"] != true {
		t.Errorf("expected created=true, got %v", m["created"])
	}

	m, ok = run(t, nil, "read", p)
	if !ok || m["ok"] != true {
		t.Fatalf("read failed: %v", m)
	}
	got, _ := base64.StdEncoding.DecodeString(m["content_b64"].(string))
	if string(got) != content {
		t.Errorf("roundtrip mismatch:\n got %q\nwant %q", got, content)
	}
}

func TestWriteParentMissing(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "nope", "f.txt")
	m, ok := run(t, nil, "write", p, "--b64", b64("x"))
	if ok || m["ok"] != false {
		t.Fatalf("expected failure without --mkdirs, got %v", m)
	}
	m, ok = run(t, nil, "write", p, "--b64", b64("x"), "--mkdirs")
	if !ok || m["ok"] != true {
		t.Fatalf("--mkdirs should succeed: %v", m)
	}
}

func TestEditUniqueNotFoundNonUnique(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f.txt")
	os.WriteFile(p, []byte("aXa\nbXb\n"), 0o644)

	// not found
	m, _ := run(t, nil, "edit", p, "--old-b64", b64("ZZZ"), "--new-b64", b64("q"))
	if m["ok"] != false || !strings.Contains(m["error"].(string), "not found") {
		t.Errorf("want not-found error, got %v", m)
	}

	// non-unique without --all
	m, _ = run(t, nil, "edit", p, "--old-b64", b64("X"), "--new-b64", b64("Y"))
	if m["ok"] != false || m["matches"].(float64) != 2 {
		t.Errorf("want non-unique error w/ matches=2, got %v", m)
	}

	// --all replaces both
	m, ok := run(t, nil, "edit", p, "--old-b64", b64("X"), "--new-b64", b64("Y"), "--all")
	if !ok || m["replacements"].(float64) != 2 {
		t.Errorf("want 2 replacements, got %v", m)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "aYa\nbYb\n" {
		t.Errorf("edit --all wrong result: %q", got)
	}
}

func TestGrepLiteralAndRegex(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("foo\nFOObar\nbaz\n"), 0o644)

	m, _ := run(t, nil, "grep", "foo", dir)
	if m["count"].(float64) != 1 { // literal, case-sensitive: only "foo"
		t.Errorf("literal grep count=%v want 1", m["count"])
	}
	m, _ = run(t, nil, "grep", "foo", dir, "--ignore-case")
	if m["count"].(float64) != 2 {
		t.Errorf("ignore-case grep count=%v want 2", m["count"])
	}
	m, _ = run(t, nil, "grep", "^b", dir, "--regex")
	if m["count"].(float64) != 1 {
		t.Errorf("regex grep count=%v want 1", m["count"])
	}
}

func TestLsRecursive(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "top.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "sub", "deep.txt"), []byte("y"), 0o644)

	m, _ := run(t, nil, "ls", dir)
	if len(m["entries"].([]any)) != 2 { // top.txt + sub
		t.Errorf("flat ls entries=%d want 2", len(m["entries"].([]any)))
	}
	m, _ = run(t, nil, "ls", dir, "--recursive")
	if len(m["entries"].([]any)) != 3 { // top.txt, sub, sub/deep.txt
		t.Errorf("recursive ls entries=%d want 3", len(m["entries"].([]any)))
	}
}

func TestDiff(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f.txt")
	os.WriteFile(p, []byte("a\nb\nc\n"), 0o644)

	m, _ := run(t, nil, "diff", p, "--b64", b64("a\nb\nc\n"))
	if m["changed"] != false {
		t.Errorf("identical content should be unchanged, got %v", m)
	}
	m, _ = run(t, nil, "diff", p, "--b64", b64("a\nB\nc\n"))
	if m["changed"] != true || !strings.Contains(m["diff"].(string), "- b") || !strings.Contains(m["diff"].(string), "+ B") {
		t.Errorf("diff wrong: %v", m)
	}
}

func TestSSHGuardBlocksWrite(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f.txt")

	m, ok := run(t, []string{"SSH_CONNECTION=1.2.3.4 5 6.7.8.9 22"}, "write", p, "--b64", b64("x"))
	if ok || m["ok"] != false || m["ssh"] != true {
		t.Errorf("SSH should block write, got %v", m)
	}
	if _, err := os.Stat(p); err == nil {
		t.Errorf("file should not have been written under SSH guard")
	}

	// --force-local bypasses
	m, ok = run(t, []string{"SSH_CONNECTION=1.2.3.4 5 6.7.8.9 22"}, "write", p, "--b64", b64("x"), "--force-local")
	if !ok || m["ok"] != true {
		t.Errorf("--force-local should bypass SSH guard, got %v", m)
	}

	// read is allowed under SSH (read-only)
	m, ok = run(t, []string{"SSH_CONNECTION=1.2.3.4 5 6.7.8.9 22"}, "read", p)
	if !ok || m["ok"] != true {
		t.Errorf("read should be allowed under SSH, got %v", m)
	}
}
