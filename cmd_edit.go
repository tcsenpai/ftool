package main

import (
	"os"
	"strings"
)

// cmdEdit: ftool edit <path> --old-b64 <B64> --new-b64 <B64> [--all] [--force-local]
// Default refuses non-unique matches (prevents wrong-occurrence edits). --all
// replaces every occurrence.
func cmdEdit(args []string) {
	f := parseFlags(args, map[string]bool{"all": true, "force-local": true})
	if len(f.pos) != 1 {
		fail("usage: ftool edit <path> --old-b64 <B64> --new-b64 <B64> [--all]")
	}
	guardSSH(f.bool["force-local"])

	path := f.pos[0]
	oldB64, ok := f.str["old-b64"]
	if !ok {
		fail("edit requires --old-b64")
	}
	newB64, ok := f.str["new-b64"]
	if !ok {
		fail("edit requires --new-b64")
	}
	oldStr := string(decodeB64(oldB64, "old"))
	newStr := string(decodeB64(newB64, "new"))
	if oldStr == "" {
		fail("--old-b64 decodes to empty string; nothing to match")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		fail("read failed: %s", err)
	}
	content := string(raw)

	n := strings.Count(content, oldStr)
	if n == 0 {
		failExtra(map[string]any{"path": abs(path)}, "old string not found")
	}
	if n > 1 && !f.bool["all"] {
		failExtra(map[string]any{"path": abs(path), "matches": n},
			"old string not unique (%d matches); pass --all to replace all", n)
	}

	var result string
	var replaced int
	if f.bool["all"] {
		result = strings.ReplaceAll(content, oldStr, newStr)
		replaced = n
	} else {
		result = strings.Replace(content, oldStr, newStr, 1)
		replaced = 1
	}

	if err := os.WriteFile(path, []byte(result), 0o644); err != nil {
		fail("write failed: %s", err)
	}
	out(map[string]any{"ok": true, "path": abs(path), "replacements": replaced})
}
