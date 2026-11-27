package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var weekdayNames = [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

// Num formats n with thousands separators: 1234567 → "1,234,567".
func Num(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return Num(n) + " " + many
}

func padRight(s string, w int) string {
	if d := w - lipgloss.Width(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func padLeft(s string, w int) string {
	if d := w - lipgloss.Width(s); d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}

// truncLeft keeps the end of s (the interesting part of a path).
func truncLeft(s string, w int) string {
	if w < 2 || lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r))+1 > w {
		r = r[1:]
	}
	return "…" + string(r)
}

// repoPath shows repo/path in w cells, shortening the middle of the path so
// both the repository and the file name stay readable.
func repoPath(repo, path string, w int) string {
	full := repo + "/" + path
	if lipgloss.Width(full) <= w {
		return full
	}
	repo = truncRight(repo, max(w/3, 4))
	return repo + "/" + truncLeft(path, w-lipgloss.Width(repo)-1)
}

func truncRight(s string, w int) string {
	if w < 2 || lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r))+1 > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// padBlock right-pads every line of s to the same width, so lipgloss keeps
// the block intact when it centers it.
func padBlock(s string) string {
	lines := strings.Split(s, "\n")
	w := 0
	for _, l := range lines {
		w = max(w, lipgloss.Width(l))
	}
	for i, l := range lines {
		lines[i] = padRight(l, w)
	}
	return strings.Join(lines, "\n")
}

func dayLabel(t time.Time) string { return t.Format("Jan 2") }

func dayRange(a, b time.Time) string {
	if a.Equal(b) {
		return dayLabel(a)
	}
	return dayLabel(a) + " – " + dayLabel(b)
}

func spaced(s string) string {
	r := []rune(s)
	parts := make([]string, len(r))
	for i, c := range r {
		parts[i] = string(c)
	}
	return strings.Join(parts, " ")
}
