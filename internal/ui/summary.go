package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/godzika/git-wrapped/internal/stats"
)

// SummaryCard is a compact, screenshot-friendly recap.
func SummaryCard(s *stats.Stats) string {
	lines := []string{
		Gradient([]string{fmt.Sprintf("GIT WRAPPED %d", s.Year)}, true) + mutedText.Render("  ·  ") + boldText.Render(s.Who),
		"",
		kv("Commits", boldText.Render(Num(s.Commits))),
		kv("Active days", boldText.Render(Num(s.ActiveDays))),
		kv("Longest streak", boldText.Render(plural(s.Streak.Days, "day", "days"))),
		kv("Lines", fg(green).Bold(true).Render("+"+Num(s.Added))+"  "+fg(orange).Bold(true).Render("−"+Num(s.Deleted))),
	}
	if len(s.Languages) > 0 {
		l := s.Languages[0]
		lines = append(lines, kv("Top language", boldText.Render(l.Name)+mutedText.Render(fmt.Sprintf(" · %.0f%%", l.Percent))))
	}
	lines = append(lines,
		kv("Peak hour", boldText.Render(fmt.Sprintf("%02d:00", s.PeakHour()))),
		kv("Favorite day", boldText.Render(weekdayNames[s.PeakWeekday()])),
		kv("Persona", s.Persona.Emoji+" "+fg(pink).Bold(true).Render(s.Persona.Title)),
		"",
		mutedText.Render(projectURL),
	)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(purple).
		Padding(1, 3).
		Render(strings.Join(lines, "\n"))
}
