package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/godzika/git-wrapped/internal/gitlog"
	"github.com/godzika/git-wrapped/internal/stats"
)

func sampleStats(t *testing.T) *stats.Stats {
	t.Helper()
	var commits []gitlog.Commit
	for i := range 40 {
		when := fmt.Sprintf("2026-%02d-%02dT%02d:15:00+04:00", i%12+1, i%27+1, (i*5)%24)
		commits = append(commits, gitlog.Commit{
			Hash: fmt.Sprint(i), Repo: []string{"api", "web"}[i%2], Author: "Luka", Subject: "fix: thing number " + fmt.Sprint(i),
			When:  mustTime(t, when),
			Files: []gitlog.FileChange{{Path: "internal/server/handler.go", Added: 10 + i, Deleted: i}, {Path: "web/app.ts", Added: 5}},
		})
	}
	return stats.Compute(commits, 2026, false)
}

func TestNum(t *testing.T) {
	tests := map[int]string{0: "0", 7: "7", 999: "999", 1000: "1,000", 1234567: "1,234,567", -1234: "-1,234"}
	for in, want := range tests {
		if got := Num(in); got != want {
			t.Errorf("Num(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestBigTextRowsLineUp(t *testing.T) {
	rows := bigText("1,234")
	if len(rows) != 5 {
		t.Fatalf("got %d rows, want 5", len(rows))
	}
	for _, r := range rows[1:] {
		if lipgloss.Width(r) != lipgloss.Width(rows[0]) {
			t.Fatalf("rows have different widths:\n%s", strings.Join(rows, "\n"))
		}
	}
}

func TestCalendarShape(t *testing.T) {
	daily := make([]int, 365)
	daily[0], daily[100], daily[364] = 1, 9, 3
	for _, wide := range []bool{false, true} {
		cal := Calendar(daily, 2026, wide, -1)
		lines := strings.Split(cal, "\n")
		if len(lines) != 8 {
			t.Fatalf("wide=%v: got %d lines, want 8 (months + 7 days)", wide, len(lines))
		}
		if w := lipgloss.Width(lines[1]); w > calendarWidth(2026, wide) {
			t.Errorf("wide=%v: row is %d cells, more than calendarWidth %d", wide, w, calendarWidth(2026, wide))
		}
		if !strings.HasPrefix(lines[0], "    Jan") {
			t.Errorf("wide=%v: month labels should start with Jan: %q", wide, lines[0])
		}
	}
}

func TestHeatLevels(t *testing.T) {
	got := heatLevels([]int{0, 1, 2, 3, 4})
	want := []int{0, 1, 2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("small counts map straight to levels: got %v, want %v", got, want)
		}
	}
	got = heatLevels([]int{0, 1, 1, 1, 50})
	if got[4] != 4 || got[1] != 1 {
		t.Errorf("one huge day shouldn't wash out the rest: got %v", got)
	}
}

func TestReportFitsWidth(t *testing.T) {
	s := sampleStats(t)
	for _, width := range []int{80, 100, 140} {
		out := Report(s, width)
		for _, want := range []string{"YOUR YEAR IN COMMITS", "WHEN YOU CODE", "LANGUAGES", s.Persona.Title} {
			if !strings.Contains(strings.ToUpper(out), strings.ToUpper(want)) {
				t.Errorf("width %d: report is missing %q", width, want)
			}
		}
		for _, line := range strings.Split(out, "\n") {
			if w := lipgloss.Width(line); w > max(width, 80) {
				t.Errorf("width %d: line is %d cells wide: %q", width, w, line)
				break
			}
		}
	}
}

func TestRepoPath(t *testing.T) {
	if got := repoPath("api", "main.go", 40); got != "api/main.go" {
		t.Errorf("short path should be untouched, got %q", got)
	}
	got := repoPath("CrewPort", "web/src/lib/api/generated.ts", 24)
	if !strings.HasPrefix(got, "CrewPort/") || !strings.HasSuffix(got, "generated.ts") || lipgloss.Width(got) > 24 {
		t.Errorf("repoPath kept the wrong parts: %q", got)
	}
}

func TestStoryNavigation(t *testing.T) {
	s := sampleStats(t)
	var m tea.Model = newStory(s)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	n := len(m.(storyModel).slides)

	right := tea.KeyMsg{Type: tea.KeyRight}
	for i := 1; i < n; i++ {
		m, _ = m.Update(right)
		if got := m.(storyModel).idx; got != i {
			t.Fatalf("after %d presses idx = %d", i, got)
		}
		for f := 0; f <= animFrames; f++ { // every frame of every slide must render
			m, _ = m.Update(tickMsg{gen: m.(storyModel).gen})
			if m.View() == "" {
				t.Fatalf("slide %d rendered nothing", i)
			}
		}
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if got := m.(storyModel).idx; got != n-2 {
		t.Errorf("left should go back: idx = %d, want %d", got, n-2)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("q should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("q should send tea.QuitMsg")
	}
}

func TestStoryIgnoresStaleTicks(t *testing.T) {
	var m tea.Model = newStory(sampleStats(t))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // gen is now 1
	m, cmd := m.Update(tickMsg{gen: 0})
	if cmd != nil || m.(storyModel).frame != 0 {
		t.Error("a tick from a previous slide should be ignored")
	}
}
