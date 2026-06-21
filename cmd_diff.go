package main

import (
	"os"
	"strings"
)

// cmdDiff: ftool diff <path> --b64 <NEW_B64>
// Pure preview — never writes. Emits a unified-ish diff of on-disk vs proposed.
func cmdDiff(args []string) {
	f := parseFlags(args, nil)
	if len(f.pos) != 1 {
		fail("usage: ftool diff <path> --b64 <NEW_B64>")
	}
	path := f.pos[0]
	b64, ok := f.str["b64"]
	if !ok {
		fail("diff requires --b64 <proposed content>")
	}
	proposed := string(decodeB64(b64, "content"))

	var current string
	if raw, err := os.ReadFile(path); err == nil {
		current = string(raw)
	} // missing file => current empty, diff shows full add

	if current == proposed {
		out(map[string]any{"ok": true, "path": abs(path), "changed": false, "diff": ""})
		return
	}
	a := splitLines(current)
	b := splitLines(proposed)
	out(map[string]any{"ok": true, "path": abs(path), "changed": true, "diff": unifiedDiff(a, b)})
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// lcs returns the length table for the longest common subsequence of a and b.
func lcs(a, b []string) [][]int {
	m, n := len(a), len(b)
	t := make([][]int, m+1)
	for i := range t {
		t[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if a[i] == b[j] {
				t[i][j] = t[i+1][j+1] + 1
			} else if t[i+1][j] >= t[i][j+1] {
				t[i][j] = t[i+1][j]
			} else {
				t[i][j] = t[i][j+1]
			}
		}
	}
	return t
}

// unifiedDiff walks the LCS table and emits +/- lines. No hunk headers/context —
// agent just needs to see what changed; keeping it minimal and dependency-free.
func unifiedDiff(a, b []string) string {
	t := lcs(a, b)
	var sb strings.Builder
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			sb.WriteString("  " + a[i] + "\n")
			i++
			j++
		} else if t[i+1][j] >= t[i][j+1] {
			sb.WriteString("- " + a[i] + "\n")
			i++
		} else {
			sb.WriteString("+ " + b[j] + "\n")
			j++
		}
	}
	for ; i < len(a); i++ {
		sb.WriteString("- " + a[i] + "\n")
	}
	for ; j < len(b); j++ {
		sb.WriteString("+ " + b[j] + "\n")
	}
	return sb.String()
}
