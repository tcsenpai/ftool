package main

import (
	"os"
	"path/filepath"
)

// cmdWrite: ftool write <path> --b64 <BASE64> [--mkdirs] [--force-local]
func cmdWrite(args []string) {
	f := parseFlags(args, map[string]bool{"mkdirs": true, "force-local": true})
	if len(f.pos) != 1 {
		fail("usage: ftool write <path> --b64 <BASE64> [--mkdirs]")
	}
	guardSSH(f.bool["force-local"])

	path := f.pos[0]
	b64, ok := f.str["b64"]
	if !ok {
		fail("write requires --b64 <content>")
	}
	content := decodeB64(b64, "content")

	_, statErr := os.Stat(path)
	created := os.IsNotExist(statErr)

	if f.bool["mkdirs"] {
		if dir := filepath.Dir(path); dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				fail("mkdirs failed: %s", err)
			}
		}
	} else if dir := filepath.Dir(path); dir != "" {
		if _, err := os.Stat(dir); err != nil {
			fail("parent dir does not exist: %s (pass --mkdirs)", dir)
		}
	}

	if err := os.WriteFile(path, content, 0o644); err != nil {
		fail("write failed: %s", err)
	}
	out(map[string]any{"ok": true, "path": abs(path), "bytes": len(content), "created": created})
}
