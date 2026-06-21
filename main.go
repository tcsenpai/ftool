// ftool — file primitives for an agent trapped behind a terminal-only MCP.
// Every command prints exactly one JSON object to stdout. Content crosses the
// shell as base64 (--b64) so heredoc/quoting corruption is impossible.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const version = "0.1.0"

// out is the single JSON envelope every command emits.
func out(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		// Should never happen with our own structs; fall back to a raw error.
		fmt.Printf(`{"ok":false,"error":%q}`+"\n", err.Error())
		os.Exit(1)
	}
	fmt.Println(string(b))
}

// fail prints an error envelope and exits non-zero.
func fail(format string, args ...any) {
	out(map[string]any{"ok": false, "error": fmt.Sprintf(format, args...)})
	os.Exit(1)
}

// failExtra is fail with extra structured fields (e.g. match counts, ssh flag).
func failExtra(extra map[string]any, format string, args ...any) {
	m := map[string]any{"ok": false, "error": fmt.Sprintf(format, args...)}
	for k, v := range extra {
		m[k] = v
	}
	out(m)
	os.Exit(1)
}

// inSSH reports whether we're running inside an SSH session.
func inSSH() bool {
	return os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != ""
}

// guardSSH aborts mutating ops in an SSH session unless --force-local was given.
func guardSSH(forceLocal bool) {
	if inSSH() && !forceLocal {
		failExtra(map[string]any{"ssh": true},
			"refusing file op inside SSH session (pass --force-local to override)")
	}
}

// decodeB64 decodes a base64 arg or fails with a clear error.
func decodeB64(s, label string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		fail("invalid base64 for %s", label)
	}
	return b
}

// abs resolves a path to absolute for unambiguous output; falls back to input.
func abs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return a
}

// flags is a tiny arg parser: positionals + --key value / --bool.
// We avoid the stdlib flag package because each subcommand has its own set and
// we want positionals interleaved with flags (agent-friendly).
type flags struct {
	pos  []string
	str  map[string]string
	bool map[string]bool
}

// parseFlags splits args into positionals, string flags, and bool flags.
// boolFlags lists which --keys take no value.
func parseFlags(args []string, boolFlags map[string]bool) flags {
	f := flags{str: map[string]string{}, bool: map[string]bool{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) > 2 && a[:2] == "--" {
			key := a[2:]
			if boolFlags[key] {
				f.bool[key] = true
				continue
			}
			if i+1 >= len(args) {
				fail("flag --%s needs a value", key)
			}
			f.str[key] = args[i+1]
			i++
			continue
		}
		f.pos = append(f.pos, a)
	}
	return f
}

func main() {
	if len(os.Args) < 2 {
		fail("usage: ftool <write|edit|read|grep|ls|diff|version> ...")
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	switch cmd {
	case "write":
		cmdWrite(args)
	case "edit":
		cmdEdit(args)
	case "read":
		cmdRead(args)
	case "grep":
		cmdGrep(args)
	case "ls":
		cmdLs(args)
	case "diff":
		cmdDiff(args)
	case "version", "-v", "--version":
		out(map[string]any{"ok": true, "version": version})
	default:
		fail("unknown command %q (want write|edit|read|grep|ls|diff|version)", cmd)
	}
}
