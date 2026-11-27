package ui

import "strings"

// A tiny 3×5 pixel font. Each pixel is drawn two cells wide so it looks
// square in a terminal.
var glyphs = map[rune][5]string{
	'0': {"###", "#.#", "#.#", "#.#", "###"},
	'1': {".#.", "##.", ".#.", ".#.", "###"},
	'2': {"###", "..#", "###", "#..", "###"},
	'3': {"###", "..#", ".##", "..#", "###"},
	'4': {"#.#", "#.#", "###", "..#", "..#"},
	'5': {"###", "#..", "###", "..#", "###"},
	'6': {"###", "#..", "###", "#.#", "###"},
	'7': {"###", "..#", "..#", ".#.", ".#."},
	'8': {"###", "#.#", "###", "#.#", "###"},
	'9': {"###", "#.#", "###", "..#", "###"},
	',': {".", ".", ".", "#", "#"},
	'.': {".", ".", ".", ".", "#"},
	'+': {"...", ".#.", "###", ".#.", "..."},
	'-': {"...", "...", "###", "...", "..."},
	' ': {".", ".", ".", ".", "."},
}

// bigText renders s in the block font. Unsupported characters are skipped.
func bigText(s string) []string {
	var rows [5]strings.Builder
	n := 0
	for _, r := range s {
		g, ok := glyphs[r]
		if !ok {
			continue
		}
		for y := range rows {
			if n > 0 {
				rows[y].WriteString("  ")
			}
			for _, px := range g[y] {
				if px == '#' {
					rows[y].WriteString("██")
				} else {
					rows[y].WriteString("  ")
				}
			}
		}
		n++
	}
	out := make([]string, len(rows))
	for y := range rows {
		out[y] = rows[y].String()
	}
	return out
}

func bigTextWidth(s string) int { return len([]rune(bigText(s)[0])) }
