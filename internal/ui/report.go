package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/godzika/git-wrapped/internal/stats"
)

const projectURL = "github.com/godzika/git-wrapped"

// Report renders the whole recap as one static page that fits termWidth.
func Report(s *stats.Stats, termWidth int) string {
	if termWidth <= 0 {
		termWidth = 100
	}
	width := min(termWidth, 124) - 4 // page padding
	colW := width
	if width >= 92 {
		colW = (width - 4) / 2
	}

	parts := []string{
		header(s),
		flow(statTiles(s), width),
		card("Your year in commits", purple, calendarSection(s, width-3), width),
		card("When you code", cyan, clockSection(s, width-3), width),
	}

	var cards []string
	if len(s.Languages) > 0 {
		cards = append(cards, card("Languages", green, languagesSection(s, colW-3, 1), colW))
	}
	if len(s.Repos) > 1 {
		cards = append(cards, card("Repositories", yellow, countsSection(s.Repos, "commit", "commits", colW-3, 1), colW))
	}
	if s.Everyone && len(s.Authors) > 1 {
		cards = append(cards, card("Top contributors", orange, countsSection(s.Authors, "commit", "commits", colW-3, 1), colW))
	}
	if len(s.TopFiles) > 0 {
		cards = append(cards, card("Most edited files", cyan, filesSection(s, colW-3, 0, 5), colW))
	}
	if s.Messages.FavoriteWord != "" {
		cards = append(cards, card("In your own words", pink, messagesSection(s, colW-3), colW))
	}
	if s.Biggest != nil && s.Biggest.Lines > 0 {
		cards = append(cards, card("Biggest commit", orange, biggestSection(s, colW-3), colW))
	}
	if len(cards) > 0 {
		parts = append(parts, grid(cards, width, 4))
	}

	parts = append(parts,
		card("Your coding persona", pink, personaSection(s), width),
		mutedText.Render("✨ made with git-wrapped · "+projectURL),
	)
	return lipgloss.NewStyle().Padding(1, 2).Render(strings.Join(parts, "\n\n"))
}

func header(s *stats.Stats) string {
	year := Gradient(bigText(strconv.Itoa(s.Year)), true)
	info := strings.Join([]string{
		Gradient([]string{"G I T   W R A P P E D"}, true),
		mutedText.Render("your year in code"),
		"",
		boldText.Render(s.Who) + mutedText.Render(" · "+plural(len(s.Repos), "repository", "repositories")),
	}, "\n")
	return lipgloss.JoinHorizontal(lipgloss.Center, year, "    ", info)
}

// card is a titled section with a colored bar down its left side.
func card(title string, accent lipgloss.TerminalColor, body string, width int) string {
	head := lipgloss.NewStyle().Bold(true).Foreground(accent).Render(strings.ToUpper(title))
	st := lipgloss.NewStyle().
		BorderStyle(lipgloss.ThickBorder()).
		BorderLeft(true).
		BorderForeground(accent).
		PaddingLeft(2)
	if width > 0 {
		st = st.Width(width - 1)
	}
	return st.Render(head + "\n\n" + body)
}

// grid lays cards out two per row when they fit, otherwise one per row.
func grid(cards []string, width, gap int) string {
	var rows []string
	for i := 0; i < len(cards); {
		if i+1 < len(cards) && lipgloss.Width(cards[i])+gap+lipgloss.Width(cards[i+1]) <= width {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards[i], strings.Repeat(" ", gap), cards[i+1]))
			i += 2
			continue
		}
		rows = append(rows, cards[i])
		i++
	}
	return strings.Join(rows, "\n\n")
}

// flow wraps blocks onto as many rows as needed to fit width.
func flow(items []string, width int) string {
	var rows, row []string
	rowW := 0
	for _, it := range items {
		w := lipgloss.Width(it)
		if len(row) > 0 && rowW+w > width {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, row...))
			row, rowW = nil, 0
		}
		row = append(row, it)
		rowW += w
	}
	if len(row) > 0 {
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, row...))
	}
	return strings.Join(rows, "\n\n")
}

func statTiles(s *stats.Stats) []string {
	tile := func(value, label string, c lipgloss.TerminalColor) string {
		v := lipgloss.NewStyle().Bold(true).Foreground(c).Render(value)
		return lipgloss.NewStyle().PaddingRight(5).Render(v + "\n" + mutedText.Render(label))
	}
	return []string{
		tile(Num(s.Commits), "commits", pink),
		tile(Num(s.ActiveDays), "active days", purple),
		tile(Num(s.Streak.Days), "day streak", yellow),
		tile("+"+Num(s.Added), "lines added", green),
		tile("−"+Num(s.Deleted), "lines deleted", orange),
		tile(Num(s.FilesTouched), "files touched", cyan),
	}
}

func fact(emoji, label, value string) string {
	return emoji + "  " + mutedText.Render(padRight(label, 15)) + value
}

func kv(label, value string) string {
	return mutedText.Render(padRight(label, 17)) + value
}

func calendarSection(s *stats.Stats, w int) string {
	wide := w >= calendarWidth(s.Year, true)
	month := s.PeakMonth()
	return strings.Join([]string{
		Calendar(s.Daily, s.Year, wide, -1),
		"",
		calendarLegend(),
		"",
		fact("🔥", "Longest streak", boldText.Render(plural(s.Streak.Days, "day", "days"))+
			mutedText.Render("  "+dayRange(s.Streak.Start, s.Streak.End))),
		fact("📈", "Busiest day", boldText.Render(dayLabel(s.Busiest.Date))+
			mutedText.Render(" · "+plural(s.Busiest.Commits, "commit", "commits"))),
		fact("📆", "Busiest month", boldText.Render(month.String())+
			mutedText.Render(" · "+plural(s.Months[month-1], "commit", "commits"))),
	}, "\n")
}

func clockSection(s *stats.Stats, w int) string {
	barW := 2
	if w < 74 {
		barW = 1
	}
	peak := s.PeakHour()
	left := HourChart(s.Hours, 6, barW, 1) + "\n\n" +
		fact("⏰", "Peak hour", boldText.Render(fmt.Sprintf("%02d:00", peak))+mutedText.Render(" · "+clockQuip(peak)))
	right := weekdayBars(s, 1)
	if lipgloss.Width(left)+6+lipgloss.Width(right) <= w {
		return lipgloss.JoinHorizontal(lipgloss.Top, left, "      ", right)
	}
	return left + "\n\n" + right
}

func weekdayBars(s *stats.Stats, scale float64) string {
	peak := s.PeakWeekday()
	rows := make([]barRow, 7)
	for i := range rows {
		c := lipgloss.TerminalColor(purple)
		if i == peak {
			c = pink
		}
		rows[i] = barRow{Label: weekdayNames[i][:3], Value: Num(s.Weekdays[i]), N: float64(s.Weekdays[i]), Color: c}
	}
	return barList(rows, 20, scale)
}

func languagesSection(s *stats.Stats, w int, scale float64) string {
	top := s.Languages[:min(6, len(s.Languages))]
	labelW := 0
	for _, l := range top {
		labelW = max(labelW, lipgloss.Width(l.Name))
	}
	rows := make([]barRow, len(top))
	for i, l := range top {
		rows[i] = barRow{Label: l.Name, Value: fmt.Sprintf("%.1f%%", l.Percent), N: l.Percent, Color: palette[i%len(palette)]}
	}
	return barList(rows, clamp(w-labelW-10, 8, 30), scale)
}

func countsSection(counts []stats.Count, one, many string, w int, scale float64) string {
	top := counts[:min(6, len(counts))]
	labelW := 0
	for _, c := range top {
		labelW = max(labelW, min(lipgloss.Width(c.Name), 24))
	}
	rows := make([]barRow, len(top))
	for i, c := range top {
		rows[i] = barRow{Label: truncRight(c.Name, 24), Value: Num(c.Count), N: float64(c.Count), Color: palette[i%len(palette)]}
	}
	return barList(rows, clamp(w-labelW-12, 8, 30), scale)
}

// filesSection lists TopFiles[from:from+n], numbered from from+1.
func filesSection(s *stats.Stats, w, from, n int) string {
	top := s.TopFiles[min(from, len(s.TopFiles)):min(from+n, len(s.TopFiles))]
	nameW := max(w-10, 10)
	lines := make([]string, len(top))
	for i, f := range top {
		name := truncLeft(f.Name, nameW)
		if len(s.Repos) > 1 {
			name = repoPath(f.Repo, f.Name, nameW)
		}
		lines[i] = mutedText.Render(fmt.Sprintf("%d. ", from+i+1)) +
			padRight(name, nameW) +
			fg(cyan).Render(padLeft(fmt.Sprintf("%d×", f.Count), 6))
	}
	return strings.Join(lines, "\n")
}

func messagesSection(s *stats.Stats, w int) string {
	m := s.Messages
	fixPct := int(math.Round(float64(m.Fixes) * 100 / float64(s.Commits)))
	return strings.Join([]string{
		kv("Favorite opener", fg(pink).Bold(true).Render("“"+m.FavoriteWord+"”")+
			mutedText.Render(" · "+plural(m.FavoriteCount, "time", "times"))),
		kv("Fix commits", boldText.Render(Num(m.Fixes))+mutedText.Render(fmt.Sprintf(" · %d%% of all", fixPct))),
		kv("Average length", boldText.Render(fmt.Sprintf("%.0f", m.AvgLength))+mutedText.Render(" characters")),
		kv("Shortest", italicText.Render("“"+truncRight(m.Shortest, max(w-19, 8))+"”")),
	}, "\n")
}

func biggestSection(s *stats.Stats, w int) string {
	b := s.Biggest
	hash := b.Hash
	if len(hash) > 7 {
		hash = hash[:7]
	}
	return strings.Join([]string{
		fg(green).Bold(true).Render(Num(b.Lines)) + mutedText.Render(" lines changed in one go"),
		"",
		italicText.Render("“" + truncRight(b.Subject, max(w-2, 8)) + "”"),
		mutedText.Render(b.Repo + " · " + dayLabel(b.When) + " · " + hash),
	}, "\n")
}

func personaSection(s *stats.Stats) string {
	p := s.Persona
	lines := []string{
		p.Emoji + "  " + Gradient([]string{strings.ToUpper(p.Title)}, true),
		"",
		p.Desc,
	}
	if len(s.Badges) > 0 {
		lines = append(lines, "", mutedText.Render("Also unlocked"))
		for _, b := range s.Badges {
			lines = append(lines, b.Emoji+"  "+boldText.Render(b.Title)+mutedText.Render(" · "+b.Desc))
		}
	}
	return strings.Join(lines, "\n")
}

func clamp(v, lo, hi int) int { return max(lo, min(v, hi)) }
