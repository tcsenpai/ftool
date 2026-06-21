package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// cmdLs: ftool ls <path> [--recursive] [--depth N]
// Symlinks reported as type "symlink", not followed.
func cmdLs(args []string) {
	f := parseFlags(args, map[string]bool{"recursive": true})
	if len(f.pos) != 1 {
		fail("usage: ftool ls <path> [--recursive] [--depth N]")
	}
	root := f.pos[0]
	recursive := f.bool["recursive"]
	depth := parseIntFlag(f, "depth", -1) // -1 = unlimited

	type entry struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Size int64  `json:"size"`
		Mode string `json:"mode"`
	}
	entries := []entry{}

	classify := func(info fs.FileInfo) string {
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			return "symlink"
		case info.IsDir():
			return "dir"
		default:
			return "file"
		}
	}

	if !recursive {
		des, err := os.ReadDir(root)
		if err != nil {
			fail("ls failed: %s", err)
		}
		for _, de := range des {
			info, err := de.Info()
			if err != nil {
				continue
			}
			entries = append(entries, entry{
				Name: de.Name(), Type: classify(info),
				Size: info.Size(), Mode: fmt.Sprintf("%04o", info.Mode().Perm()),
			})
		}
	} else {
		rootClean := filepath.Clean(root)
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if p == rootClean {
				return nil
			}
			if depth >= 0 {
				rel, _ := filepath.Rel(rootClean, p)
				if strings.Count(rel, string(os.PathSeparator)) >= depth {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(rootClean, p)
			entries = append(entries, entry{
				Name: rel, Type: classify(info),
				Size: info.Size(), Mode: fmt.Sprintf("%04o", info.Mode().Perm()),
			})
			return nil
		})
	}

	out(map[string]any{"ok": true, "path": abs(root), "entries": entries})
}
