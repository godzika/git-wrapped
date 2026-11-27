package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var eighths = [8]string{"", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}

// hbar draws a horizontal bar value/top of width cells, with 1/8 precision.
func hbar(value, top float64, width int) string {
	if top <= 0 || value <= 0 {
		return ""
	}
	units := int(math.Round(value / top * float64(width*8)))
	units = min(max1(units), width*8)
	return strings.Repeat("█", units/8) + eighths[units%8]
}

func max1(n int) int { return max(n, 1) }

type barRow struct {
	Label string
	Value string
	N     float64
	Color lipgloss.TerminalColor
}

// barList renders labelled horizontal bars. scale (0..1) grows them for
// animation.
func barList(rows []barRow, barWidth int, scale float64) string {
	labelW, valueW, top := 0, 0, 0.0
	for _, r := range rows {
		labelW = max(labelW, lipgloss.Width(r.Label))
		valueW = max(valueW, lipgloss.Width(r.Value))
		top = math.Max(top, r.N)
	}
	lines := make([]string, len(rows))
	for i, r := range rows {
		bar := padRight(hbar(r.N*scale, top, barWidth), barWidth)
		lines[i] = padRight(r.Label, labelW) + "  " + fg(r.Color).Render(bar) + "  " + mutedText.Render(padLeft(r.Value, valueW))
	}
	return strings.Join(lines, "\n")
}

var vblocks = [9]string{" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

// HourChart draws commits per hour of day as columns, colored by time of
// day. Each column is barW cells wide; scale (0..1) grows the bars.
func HourChart(hours [24]int, height, barW int, scale float64) string {
	top := 0
	for _, v := range hours {
		top = max(top, v)
	}
	step := barW + 1
	var lines []string
	for row := height - 1; row >= 0; row-- {
		var b strings.Builder
		for h, v := range hours {
			units := 0
			if top > 0 && v > 0 && scale > 0 {
				units = max1(int(math.Round(float64(v) * scale / float64(top) * float64(height*8))))
			}
			fill := units - row*8
			switch {
			case row == 0 && units == 0:
				b.WriteString(faintText.Render(strings.Repeat("▁", barW)))
			case fill <= 0:
				b.WriteString(strings.Repeat(" ", barW))
			default:
				b.WriteString(fg(hourColor(h)).Render(strings.Repeat(vblocks[min(fill, 8)], barW)))
			}
			b.WriteByte(' ')
		}
		lines = append(lines, b.String())
	}
	axis := []rune(strings.Repeat(" ", 24*step))
	every := 3
	if barW < 2 {
		every = 6
	}
	for h := 0; h < 24; h += every {
		copy(axis[h*step:], []rune(fmt.Sprintf("%02d", h)))
	}
	lines = append(lines, mutedText.Render(string(axis)))
	return strings.Join(lines, "\n")
}

func hourColor(h int) lipgloss.TerminalColor {
	switch {
	case h < 5:
		return purple
	case h < 12:
		return yellow
	case h < 18:
		return cyan
	case h < 22:
		return pink
	default:
		return purple
	}
}

func clockQuip(h int) string {
	switch {
	case h < 5:
		return "The bugs come out at night. So do you."
	case h < 9:
		return "Up before the coffee is ready."
	case h < 12:
		return "Morning focus mode."
	case h < 17:
		return "Afternoon flow state."
	case h < 21:
		return "Shipping before dinner."
	default:
		return "Late-night deploys, anyone?"
	}
}
