package demo

import (
	"slices"
	"testing"

	"github.com/godzika/git-wrapped/internal/stats"
)

func TestDemoIsDeterministic(t *testing.T) {
	a, b := Commits(2026), Commits(2026)
	if len(a) != len(b) || a[0].Hash != b[0].Hash || a[len(a)-1].Hash != b[len(b)-1].Hash {
		t.Error("the same year should always produce the same commits")
	}
}

func TestDemoLooksLikeARealYear(t *testing.T) {
	s := stats.Compute(Commits(2026), 2026, false)
	if s.Commits < 200 || s.ActiveDays < 100 {
		t.Errorf("demo year is too quiet: %d commits on %d days", s.Commits, s.ActiveDays)
	}
	if len(s.Repos) != len(repos) || len(s.Languages) < 3 {
		t.Errorf("demo should span all repos and several languages: %d repos, %d languages", len(s.Repos), len(s.Languages))
	}
	if s.Biggest == nil || s.Biggest.Subject != "feat: v2 query engine" {
		t.Errorf("biggest commit = %+v, want the v2 engine", s.Biggest)
	}
	if !slices.ContainsFunc(append(s.Badges, s.Persona), func(b stats.Badge) bool { return b.Title == "Night Owl" }) {
		t.Errorf("demo should earn Night Owl, got persona %q and badges %+v", s.Persona.Title, s.Badges)
	}
}
