package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// cmdGrep: ftool grep <pattern> <path> [--glob G] [--regex] [--ignore-case]
// Default: literal substring. --regex: Go regexp. Recurses dirs, skips binary
// files and .git/.
func cmdGrep(args []string) {
	f := parseFlags(args, map[string]bool{"regex": true, "ignore-case": true})
	if len(f.pos) != 2 {
		fail("usage: ftool grep <pattern> <path> [--glob G] [--regex] [--ignore-case]")
	}
	pattern, root := f.pos[0], f.pos[1]
	glob := f.str["glob"]
	ignoreCase := f.bool["ignore-case"]

	var re *regexp.Regexp
	if f.bool["regex"] {
		expr := pattern
		if ignoreCase {
			expr = "(?i)" + expr
		}
		var err error
		re, err = regexp.Compile(expr)
		if err != nil {
			fail("invalid regex: %s", err)
		}
	}

	needle := pattern
	if ignoreCase {
		needle = strings.ToLower(pattern)
	}

	type match struct {
		File string `json:"file"`
		Line int    `json:"line"`
		Text string `json:"text"`
	}
	matches := []match{}

	walk := func(p string) {
		raw, err := os.ReadFile(p)
		if err != nil {
			return
		}
		if bytes.IndexByte(raw, 0) >= 0 { // binary sniff
			return
		}
		for i, line := range strings.Split(string(raw), "\n") {
			var hit bool
			if re != nil {
				hit = re.MatchString(line)
			} else if ignoreCase {
				hit = strings.Contains(strings.ToLower(line), needle)
			} else {
				hit = strings.Contains(line, needle)
			}
			if hit {
				matches = append(matches, match{File: abs(p), Line: i + 1, Text: line})
			}
		}
	}

	info, err := os.Stat(root)
	if err != nil {
		fail("path error: %s", err)
	}
	if info.IsDir() {
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if d.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			if glob != "" {
				ok, _ := filepath.Match(glob, d.Name())
				if !ok {
					return nil
				}
			}
			walk(p)
			return nil
		})
	} else {
		walk(root)
	}

	out(map[string]any{"ok": true, "pattern": pattern, "matches": matches, "count": len(matches)})
}
