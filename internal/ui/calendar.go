package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	heatDark  = [5]string{"#2A2A35", "#4C2A85", "#7E3FBF", "#C44FC0", "#FF6EC7"}
	heatLight = [5]string{"#EBEDF0", "#E3C6F5", "#C38FE8", "#A14FD6", "#7A1FB8"}
)

const calendarGutter = 4

func heatStyles() [5]lipgloss.Style {
	hexes := heatLight
	if isDark() {
		hexes = heatDark
	}
	var st [5]lipgloss.Style
	for i, h := range hexes {
		st[i] = lipgloss.NewStyle().Foreground(lipgloss.Color(h))
	}
	return st
}

// heatLevels buckets each day into 0 (nothing) … 4 (on fire), using
// quartiles of the active days so one crazy day doesn't wash out the rest.
func heatLevels(daily []int) []int {
	var active []int
	for _, n := range daily {
		if n > 0 {
			active = append(active, n)
		}
	}
	out := make([]int, len(daily))
	if len(active) == 0 {
		return out
	}
	slices.Sort(active)
	q := func(p float64) int { return active[int(p*float64(len(active)-1))] }
	q1, q2, q3, top := q(0.25), q(0.5), q(0.75), active[len(active)-1]
	for i, n := range daily {
		switch {
		case n == 0:
			out[i] = 0
		case top <= 4:
			out[i] = n
		case n <= q1:
			out[i] = 1
		case n <= q2:
			out[i] = 2
		case n <= q3:
			out[i] = 3
		default:
			out[i] = 4
		}
	}
	return out
}

func calendarWeeks(year, days int) (weeks, offset int) {
	jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	offset = (int(jan1.Weekday()) + 6) % 7 // Monday = 0
	return (offset + days + 6) / 7, offset
}

// calendarWidth is how many cells Calendar needs.
func calendarWidth(year int, wide bool) int {
	weeks, _ := calendarWeeks(year, 366)
	if wide {
		return calendarGutter + weeks*2
	}
	return calendarGutter + weeks
}

// Calendar renders a contribution heatmap for one year, a column per week.
// Only the first reveal days are lit (for animation); pass -1 for all.
func Calendar(daily []int, year int, wide bool, reveal int) string {
	if reveal < 0 {
		reveal = len(daily)
	}
	levels := heatLevels(daily)
	styles := heatStyles()
	weeks, offset := calendarWeeks(year, len(daily))
	cellW := 1
	if wide {
		cellW = 2
	}

	label := []rune(strings.Repeat(" ", calendarGutter+weeks*cellW+3))
	nextFree := 0
	for m := time.January; m <= time.December; m++ {
		day := time.Date(year, m, 1, 0, 0, 0, 0, time.UTC).YearDay() - 1
		col := calendarGutter + (offset+day)/7*cellW
		if col < nextFree {
			continue
		}
		copy(label[col:], []rune(m.String()[:3]))
		nextFree = col + 4
	}
	rows := []string{mutedText.Render(strings.TrimRight(string(label), " "))}

	names := [7]string{"Mon", "", "Wed", "", "Fri", "", "Sun"}
	for row := range 7 {
		var b strings.Builder
		b.WriteString(mutedText.Render(fmt.Sprintf("%-*s", calendarGutter, names[row])))
		for w := range weeks {
			idx := w*7 + row - offset
			if idx < 0 || idx >= len(daily) {
				b.WriteString(strings.Repeat(" ", cellW))
				continue
			}
			lvl := levels[idx]
			if idx >= reveal {
				lvl = 0
			}
			b.WriteString(styles[lvl].Render("■"))
			if wide {
				b.WriteByte(' ')
			}
		}
		rows = append(rows, b.String())
	}
	return strings.Join(rows, "\n")
}

func calendarLegend() string {
	styles := heatStyles()
	var b strings.Builder
	b.WriteString(mutedText.Render("Less "))
	for _, st := range styles {
		b.WriteString(st.Render("■"))
	}
	b.WriteString(mutedText.Render(" More"))
	return b.String()
}
