package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/godzika/git-wrapped/internal/stats"
)

// animFrames is how many frames (at 60fps) each slide animates for.
const animFrames = 60

// A slide renders itself at animation time t (0 → 1) for a terminal width.
type slide func(s *stats.Stats, t float64, width int) string

// PlayStory shows the recap as full-screen slides, one stat at a time.
func PlayStory(s *stats.Stats) error {
	isDark() // query the terminal before Bubble Tea takes over stdin
	_, err := tea.NewProgram(newStory(s), tea.WithAltScreen()).Run()
	return err
}

type storyModel struct {
	s      *stats.Stats
	slides []slide
	idx    int
	frame  int
	gen    int // bumps on every slide change so stale ticks are ignored
	w, h   int
}

type tickMsg struct{ gen int }

func newStory(s *stats.Stats) storyModel {
	return storyModel{s: s, slides: buildSlides(s)}
}

func buildSlides(s *stats.Stats) []slide {
	out := []slide{introSlide, commitsSlide, linesSlide, calendarSlide, clockSlide}
	if len(s.Languages) > 0 {
		out = append(out, languagesSlide)
	}
	if len(s.Repos) > 1 {
		out = append(out, reposSlide)
	}
	if len(s.TopFiles) > 0 {
		out = append(out, filesSlide)
	}
	if s.Messages.FavoriteWord != "" {
		out = append(out, messagesSlide)
	}
	if s.Biggest != nil && s.Biggest.Lines > 0 {
		out = append(out, biggestSlide)
	}
	return append(out, personaSlide, summarySlide)
}

func tick(gen int) tea.Cmd {
	return tea.Tick(time.Second/60, func(time.Time) tea.Msg { return tickMsg{gen: gen} })
}

func (m storyModel) Init() tea.Cmd { return tick(m.gen) }

func (m storyModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tickMsg:
		if msg.gen != m.gen || m.frame >= animFrames {
			return m, nil
		}
		m.frame++
		if m.frame < animFrames {
			return m, tick(m.gen)
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "right", "l", " ", "enter", "n", "down", "j", "pgdown":
			if m.idx == len(m.slides)-1 {
				return m, tea.Quit
			}
			return m.goTo(m.idx + 1)
		case "left", "h", "backspace", "p", "up", "k", "pgup":
			if m.idx > 0 {
				return m.goTo(m.idx - 1)
			}
		}
	}
	return m, nil
}

func (m storyModel) goTo(i int) (tea.Model, tea.Cmd) {
	m.idx, m.frame = i, 0
	m.gen++
	return m, tick(m.gen)
}

func (m storyModel) View() string {
	if m.w == 0 {
		return ""
	}
	t := float64(m.frame) / animFrames
	content := m.slides[m.idx](m.s, t, m.w)
	hint := mutedText.Render(fmt.Sprintf("%d/%d  ·  ← → navigate  ·  q quit", m.idx+1, len(m.slides)))
	body := lipgloss.Place(m.w, max(m.h-4, 1), lipgloss.Center, lipgloss.Center, content)
	return "\n" + m.progress(t) + "\n" + body + "\n" + lipgloss.PlaceHorizontal(m.w, lipgloss.Center, hint)
}

// progress draws Instagram-style segments, one per slide.
func (m storyModel) progress(t float64) string {
	n := len(m.slides)
	seg := max((m.w-4-(n-1))/n, 1)
	parts := make([]string, n)
	for i := range parts {
		switch {
		case i < m.idx:
			parts[i] = fg(pink).Render(strings.Repeat("━", seg))
		case i == m.idx:
			done := int(math.Round(float64(seg) * ease(t)))
			parts[i] = fg(pink).Render(strings.Repeat("━", done)) + faintText.Render(strings.Repeat("━", seg-done))
		default:
			parts[i] = faintText.Render(strings.Repeat("━", seg))
		}
	}
	return "  " + strings.Join(parts, " ")
}

// ease is a cubic ease-out: fast start, gentle landing.
func ease(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return 1 - math.Pow(1-t, 3)
}

func countUp(n int, t float64) int { return int(math.Round(float64(n) * ease(t))) }

// stack centers each block under the previous one.
func stack(parts ...string) string {
	for i, p := range parts {
		parts[i] = padBlock(p)
	}
	return lipgloss.JoinVertical(lipgloss.Center, parts...)
}

func lead(s string) string { return mutedText.Render(s) }

// bigNum renders n in the block font, or as plain bold text if it won't fit.
func bigNum(n, width int) string {
	txt := Num(n)
	if bigTextWidth(txt)+4 > width {
		return Gradient([]string{txt}, true)
	}
	return Gradient(bigText(txt), true)
}

func introSlide(s *stats.Stats, _ float64, w int) string {
	greeting := "Hey " + s.Who + ", let's look back at your year in code."
	if s.Everyone {
		greeting = "Let's look back at a year of commits."
	}
	return stack(
		Gradient(bigText(strconv.Itoa(s.Year)), true),
		"",
		Gradient([]string{"G I T   W R A P P E D"}, true),
		"",
		"",
		lead(truncRight(greeting, w-4)),
		"",
		mutedText.Render("press → to begin"),
	)
}

func commitsSlide(s *stats.Stats, t float64, w int) string {
	who := "This year you made"
	if s.Everyone {
		who = "This year, everyone made"
	}
	return stack(
		lead(who),
		"",
		bigNum(countUp(s.Commits, t), w),
		"",
		boldText.Render("commits"),
		"",
		lead(fmt.Sprintf("across %s, on %s.",
			plural(len(s.Repos), "repository", "repositories"),
			plural(s.ActiveDays, "different day", "different days"))),
	)
}

func linesSlide(s *stats.Stats, t float64, w int) string {
	quip := fmt.Sprintf("That's about %s lines for every day you showed up.", Num(s.Added/max(s.ActiveDays, 1)))
	if s.Deleted > s.Added {
		quip = "More deleted than written. The best code is no code. 🧹"
	}
	return stack(
		lead("You wrote"),
		"",
		bigNum(countUp(s.Added, t), w),
		"",
		boldText.Render("lines of code"),
		"",
		lead("and deleted ")+fg(orange).Bold(true).Render(Num(countUp(s.Deleted, t)))+lead(" more."),
		"",
		lead(quip),
	)
}

func calendarSlide(s *stats.Stats, t float64, w int) string {
	wide := w >= calendarWidth(s.Year, true)+6
	reveal := int(math.Round(float64(len(s.Daily)) * ease(t)))
	return stack(
		lead("Every square is a day you shipped something"),
		"",
		Calendar(s.Daily, s.Year, wide, reveal),
		"",
		calendarLegend(),
		"",
		"",
		"🔥 "+boldText.Render(fmt.Sprintf("%d-day streak", s.Streak.Days))+lead("  "+dayRange(s.Streak.Start, s.Streak.End)),
		"",
		lead("Your busiest day was ")+boldText.Render(dayLabel(s.Busiest.Date))+
			lead(", with "+plural(s.Busiest.Commits, "commit.", "commits.")),
	)
}

func clockSlide(s *stats.Stats, t float64, w int) string {
	barW := 2
	if w < 80 {
		barW = 1
	}
	peak := s.PeakHour()
	return stack(
		lead("Your coding clock"),
		"",
		HourChart(s.Hours, 8, barW, ease(t)),
		"",
		"",
		boldText.Render(fmt.Sprintf("You're at your best around %02d:00", peak)),
		lead(clockQuip(peak)),
		"",
		lead("Favorite day of the week: ")+fg(pink).Bold(true).Render(weekdayNames[s.PeakWeekday()]),
	)
}

func languagesSlide(s *stats.Stats, t float64, w int) string {
	top := s.Languages[0]
	return stack(
		lead("Your #1 language was"),
		"",
		Gradient([]string{spaced(strings.ToUpper(top.Name))}, true),
		"",
		lead(fmt.Sprintf("%.0f%% of every line you wrote", top.Percent)),
		"",
		"",
		languagesSection(s, min(w-8, 60), ease(t)),
	)
}

func reposSlide(s *stats.Stats, t float64, w int) string {
	top := s.Repos[0]
	return stack(
		lead("Where you spent your time"),
		"",
		Gradient([]string{spaced(strings.ToUpper(truncRight(top.Name, 30)))}, true),
		"",
		lead(plural(top.Count, "commit", "commits")+" in your top repository"),
		"",
		"",
		countsSection(s.Repos, "commit", "commits", min(w-8, 60), ease(t)),
	)
}

func filesSlide(s *stats.Stats, _ float64, w int) string {
	f := s.TopFiles[0]
	where := f.Repo + " · "
	if len(s.Repos) < 2 {
		where = ""
	}
	parts := []string{
		lead("The file you just couldn't leave alone"),
		"",
		fg(cyan).Bold(true).Render(truncLeft(f.Name, w-8)),
		lead(where + "changed in " + plural(f.Count, "commit", "commits")),
	}
	if len(s.TopFiles) > 1 {
		parts = append(parts, "", "", lead("Runners-up"), "", filesSection(s, min(w-8, 56), 1, 4))
	}
	return stack(parts...)
}

func messagesSlide(s *stats.Stats, _ float64, w int) string {
	m := s.Messages
	parts := []string{
		lead("Your favorite way to start a commit message"),
		"",
		Gradient([]string{"“ " + spaced(strings.ToUpper(m.FavoriteWord)) + " ”"}, true),
		"",
		lead("used " + plural(m.FavoriteCount, "time", "times")),
		"",
		"",
	}
	if m.Fixes > 0 {
		parts = append(parts, lead("You fixed something ")+boldText.Render(plural(m.Fixes, "time", "times"))+lead(". 🐛"))
	}
	parts = append(parts, lead("Shortest message of the year: ")+italicText.Render("“"+truncRight(m.Shortest, w-40)+"”"))
	return stack(parts...)
}

func biggestSlide(s *stats.Stats, t float64, w int) string {
	b := s.Biggest
	return stack(
		lead("Your biggest commit changed"),
		"",
		bigNum(countUp(b.Lines, t), w),
		"",
		boldText.Render("lines"),
		"",
		italicText.Render("“"+truncRight(b.Subject, w-8)+"”"),
		lead(b.Repo+" · "+dayLabel(b.When)),
	)
}

func personaSlide(s *stats.Stats, t float64, w int) string {
	if t < 0.6 {
		return stack(lead("And your coding persona is…"), "", "", "🥁", "", mutedText.Render("drumroll"))
	}
	p := s.Persona
	parts := []string{
		lead("And your coding persona is…"),
		"",
		"",
		p.Emoji,
		"",
		Gradient([]string{spaced(strings.ToUpper(p.Title))}, true),
		"",
		truncRight(p.Desc, w-4),
	}
	if len(s.Badges) > 0 {
		parts = append(parts, "", "", lead("Also unlocked"))
		for _, b := range s.Badges[:min(4, len(s.Badges))] {
			parts = append(parts, b.Emoji+" "+boldText.Render(b.Title))
		}
	}
	return stack(parts...)
}

func summarySlide(s *stats.Stats, _ float64, _ int) string {
	return stack(
		SummaryCard(s),
		"",
		lead("Screenshot it, share it ✨"),
		mutedText.Render("press q to exit"),
	)
}
