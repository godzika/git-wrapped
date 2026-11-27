// Package ui renders git-wrapped's stats for the terminal: a static report
// and an interactive, Wrapped-style story.
package ui

import (
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	colorful "github.com/lucasb-eyer/go-colorful"
)

var (
	pink   = lipgloss.AdaptiveColor{Light: "#D7005F", Dark: "#FF5FAF"}
	purple = lipgloss.AdaptiveColor{Light: "#5F00D7", Dark: "#AF87FF"}
	cyan   = lipgloss.AdaptiveColor{Light: "#0087AF", Dark: "#5FD7FF"}
	green  = lipgloss.AdaptiveColor{Light: "#008700", Dark: "#5FFF87"}
	yellow = lipgloss.AdaptiveColor{Light: "#AF8700", Dark: "#FFD75F"}
	orange = lipgloss.AdaptiveColor{Light: "#D75F00", Dark: "#FFAF5F"}
	muted  = lipgloss.AdaptiveColor{Light: "#6C6C6C", Dark: "#8A8A8A"}
	faint  = lipgloss.AdaptiveColor{Light: "#D0D0D0", Dark: "#3A3A3A"}

	palette = []lipgloss.TerminalColor{pink, purple, cyan, green, yellow, orange}

	mutedText  = lipgloss.NewStyle().Foreground(muted)
	faintText  = lipgloss.NewStyle().Foreground(faint)
	boldText   = lipgloss.NewStyle().Bold(true)
	italicText = lipgloss.NewStyle().Italic(true)
)

var (
	gradientDark  = []string{"#FF5FAF", "#AF87FF", "#5FD7FF"}
	gradientLight = []string{"#D7005F", "#5F00D7", "#0087AF"}
)

var (
	darkOnce sync.Once
	dark     bool
)

// isDark asks the terminal for its background color once and caches it.
func isDark() bool {
	darkOnce.Do(func() { dark = lipgloss.HasDarkBackground() })
	return dark
}

func fg(c lipgloss.TerminalColor) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

// Gradient paints lines with a pink → purple → cyan gradient from left to right.
func Gradient(lines []string, bold bool) string {
	hexes := gradientLight
	if isDark() {
		hexes = gradientDark
	}
	stops := make([]colorful.Color, len(hexes))
	for i, h := range hexes {
		stops[i], _ = colorful.Hex(h)
	}

	width := 0
	for _, l := range lines {
		width = max(width, len([]rune(l)))
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		var b strings.Builder
		for x, r := range []rune(l) {
			if r == ' ' {
				b.WriteRune(r)
				continue
			}
			t := 0.0
			if width > 1 {
				t = float64(x) / float64(width-1)
			}
			st := lipgloss.NewStyle().Foreground(lipgloss.Color(blend(stops, t)))
			if bold {
				st = st.Bold(true)
			}
			b.WriteString(st.Render(string(r)))
		}
		out[i] = b.String()
	}
	return strings.Join(out, "\n")
}

func blend(stops []colorful.Color, t float64) string {
	if t <= 0 {
		return stops[0].Hex()
	}
	if t >= 1 {
		return stops[len(stops)-1].Hex()
	}
	seg := t * float64(len(stops)-1)
	i := int(seg)
	return stops[i].BlendLuv(stops[i+1], seg-float64(i)).Clamped().Hex()
}
