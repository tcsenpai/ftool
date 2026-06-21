package main

import (
	"encoding/base64"
	"os"
	"strconv"
	"strings"
)

// cmdRead: ftool read <path> [--start N] [--end N]
// 1-based line range; --end -1 or omitted = EOF. Content returned base64 so any
// bytes survive the terminal buffer intact.
func cmdRead(args []string) {
	f := parseFlags(args, nil)
	if len(f.pos) != 1 {
		fail("usage: ftool read <path> [--start N] [--end N]")
	}
	path := f.pos[0]

	raw, err := os.ReadFile(path)
	if err != nil {
		fail("read failed: %s", err)
	}

	// Split into lines, preserving the fact that a trailing newline yields a
	// final empty element we drop, so total_lines matches `wc -l`-ish intent.
	text := string(raw)
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	total := len(lines)

	start := parseIntFlag(f, "start", 1)
	end := parseIntFlag(f, "end", -1)
	if start < 1 {
		start = 1
	}
	if end == -1 || end > total {
		end = total
	}

	var content string
	if start <= total && start <= end {
		content = strings.Join(lines[start-1:end], "\n")
		if end == total && strings.HasSuffix(text, "\n") {
			content += "\n"
		}
	}

	out(map[string]any{
		"ok":          true,
		"path":        abs(path),
		"start":       start,
		"end":         end,
		"total_lines": total,
		"content_b64": base64.StdEncoding.EncodeToString([]byte(content)),
	})
}

func parseIntFlag(f flags, key string, def int) int {
	v, ok := f.str[key]
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		fail("--%s must be an integer", key)
	}
	return n
}
