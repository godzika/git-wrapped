package stats

import (
	"fmt"
	"testing"
	"time"

	"github.com/godzika/git-wrapped/internal/gitlog"
)

func commit(hash, when, subject string, files ...gitlog.FileChange) gitlog.Commit {
	t, err := time.Parse(time.RFC3339, when)
	if err != nil {
		panic(err)
	}
	return gitlog.Commit{Hash: hash, Repo: "demo", Author: "Luka", When: t, Subject: subject, Files: files}
}

func file(path string, added, deleted int) gitlog.FileChange {
	return gitlog.FileChange{Path: path, Added: added, Deleted: deleted}
}

func TestCompute(t *testing.T) {
	commits := []gitlog.Commit{
		commit("1", "2026-01-05T23:10:00+04:00", "feat: start", file("main.go", 100, 0)),
		commit("2", "2026-01-06T23:40:00+04:00", "fix: bug", file("main.go", 5, 3), file("go.sum", 500, 0)),
		commit("3", "2026-01-07T01:00:00+04:00", "Fix another thing", file("README.md", 10, 0)),
		commit("3", "2026-01-07T01:00:00+04:00", "Fix another thing", file("README.md", 10, 0)), // same commit in a second clone
		commit("4", "2025-12-31T12:00:00Z", "last year", file("old.go", 1000, 0)),
		commit("5", "2026-02-01T14:00:00Z", "Add docs", file("docs/guide.md", 20, 5)),
	}
	s := Compute(commits, 2026, false)

	check := func(name string, got, want any) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	check("commits", s.Commits, 4)
	check("active days", s.ActiveDays, 4)
	check("streak", s.Streak.Days, 3)
	check("streak start", s.Streak.Start.Format(time.DateOnly), "2026-01-05")
	check("added (go.sum ignored)", s.Added, 135)
	check("deleted", s.Deleted, 8)
	check("files", s.FilesTouched, 3)
	check("hour 23", s.Hours[23], 2)
	check("hour 1", s.Hours[1], 1)
	check("monday", s.Weekdays[0], 1) // 2026-01-05 is a Monday
	check("busiest day", s.Busiest.Date.Format(time.DateOnly), "2026-01-05")
	check("favorite word", s.Messages.FavoriteWord, "fix")
	check("fixes", s.Messages.Fixes, 2)
	check("top language", s.Languages[0].Name, "Go")
	check("top file", s.TopFiles[0].Name, "main.go")
	check("top file count", s.TopFiles[0].Count, 2)
	check("biggest", s.Biggest.Hash, "1")
	check("first", s.First.Hash, "1")
	check("last", s.Last.Hash, "5")
	check("who", s.Who, "Luka")
	check("shortest", s.Messages.Shortest, "fix: bug")
}

func TestComputeEmpty(t *testing.T) {
	s := Compute(nil, 2026, false)
	if s.Commits != 0 || len(s.Daily) != 365 {
		t.Errorf("unexpected empty stats: commits=%d days=%d", s.Commits, len(s.Daily))
	}
}

func TestNightOwlPersona(t *testing.T) {
	var commits []gitlog.Commit
	for i := range 12 {
		when := fmt.Sprintf("2026-04-%02dT23:%02d:00+04:00", i+1, i)
		commits = append(commits, commit(fmt.Sprint(i), when, "tweak things", file("main.go", 3, 1)))
	}
	s := Compute(commits, 2026, false)
	if s.Persona.Title != "Night Owl" {
		t.Errorf("persona = %q, want Night Owl (badges: %+v)", s.Persona.Title, s.Badges)
	}
}

func TestDefaultPersona(t *testing.T) {
	s := Compute([]gitlog.Commit{commit("1", "2026-06-01T11:00:00Z", "hello", file("a.go", 1, 0))}, 2026, false)
	if s.Persona.Title != defaultPersona.Title {
		t.Errorf("persona = %q, want %q", s.Persona.Title, defaultPersona.Title)
	}
}

func TestOpeningWord(t *testing.T) {
	tests := map[string]string{
		"feat(api): add x": "feat",
		"[WIP] stuff":      "wip",
		"🎉 init":           "init",
		"Fix: thing":       "fix",
		"F2: tune":         "f2",
		"F-motion Task 7":  "f-motion",
		"fix- typo":        "fix",
		"123":              "",
		"დავამატე ტესტები": "დავამატე",
	}
	for in, want := range tests {
		if got := openingWord(in); got != want {
			t.Errorf("openingWord(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsNoise(t *testing.T) {
	for _, p := range []string{"go.sum", "web/package-lock.json", "vendor/x/y.go", "app/node_modules/a.js", "static/app.min.js", "api/v1/user.pb.go"} {
		if !IsNoise(p) {
			t.Errorf("IsNoise(%q) = false, want true", p)
		}
	}
	for _, p := range []string{"main.go", "src/vendors.go", "docs/README.md", "distance.go"} {
		if IsNoise(p) {
			t.Errorf("IsNoise(%q) = true, want false", p)
		}
	}
}

func TestHeatLevels(t *testing.T) {
	got := HeatLevels([]int{0, 1, 2, 3, 4})
	want := []int{0, 1, 2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("small counts map straight to levels: got %v, want %v", got, want)
		}
	}
	got = HeatLevels([]int{0, 1, 1, 1, 50})
	if got[4] != 4 || got[1] != 1 {
		t.Errorf("one huge day shouldn't wash out the rest: got %v", got)
	}
}

func TestFormatNum(t *testing.T) {
	tests := map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -1234: "-1,234"}
	for in, want := range tests {
		if got := formatNum(in); got != want {
			t.Errorf("formatNum(%d) = %q, want %q", in, got, want)
		}
	}
}
