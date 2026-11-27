// Package demo invents a believable year of commits, so people can try
// git-wrapped (and record screenshots) without showing real repositories.
package demo

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/godzika/git-wrapped/internal/gitlog"
)

// Author is the name shown for demo commits.
const Author = "you"

type repo struct {
	name   string
	weight int
	files  []string
}

var repos = []repo{
	{"orbit-api", 6, []string{
		"internal/server/handler.go", "internal/server/routes.go", "internal/store/postgres.go",
		"internal/auth/session.go", "cmd/orbit/main.go", "internal/server/handler_test.go", "README.md",
	}},
	{"orbit-web", 4, []string{
		"src/app/page.tsx", "src/components/Chart.tsx", "src/components/Sidebar.tsx",
		"src/lib/api.ts", "src/styles/globals.css",
	}},
	{"tiny-cli", 2, []string{"main.go", "cmd/root.go", "cmd/export.go", "README.md"}},
	{"dotfiles", 1, []string{"nvim/init.lua", ".zshrc", "install.sh"}},
}

var subjects = []string{
	"fix: handle empty responses", "feat: add rate limiting", "refactor: split the handler",
	"fix: race in the cache", "docs: update README", "feat(web): dark mode", "chore: bump deps",
	"fix: off-by-one in pagination", "test: cover auth edge cases", "feat: streaming CSV export",
	"fix typo", "wip", "perf: cache query plans", "feat(cli): add --json flag", "fix: flaky test",
	"fix: timezone bug in reports", "feat: keyboard shortcuts", "refactor: extract store interface",
}

// hourWeights shapes a day: late morning, an afternoon plateau and a long
// night shift.
var hourWeights = [24]int{6, 4, 2, 1, 0, 0, 0, 1, 2, 4, 6, 7, 3, 5, 6, 6, 5, 4, 3, 4, 6, 8, 9, 8}

// Commits returns a made-up year of commits. The same year always produces
// the same commits.
func Commits(year int) []gitlog.Commit {
	r := rand.New(rand.NewPCG(uint64(year), 7))
	loc := time.FixedZone("demo", 4*60*60)
	days := time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC).YearDay()

	var out []gitlog.Commit
	streak := 0
	for d := range days {
		date := time.Date(year, time.January, 1+d, 0, 0, 0, 0, loc)
		active := 0.45
		if wd := date.Weekday(); wd == time.Saturday || wd == time.Sunday {
			active = 0.3
		}
		switch {
		case streak > 0:
			active = 0.97
			streak--
		case r.Float64() < 0.02:
			streak = 10 + r.IntN(12)
		}
		if date.Month() == time.August {
			active *= 0.4 // vacation
		}
		if r.Float64() > active {
			continue
		}

		n := 1 + r.IntN(3)
		if r.Float64() < 0.15 {
			n += r.IntN(8)
		}
		for range n {
			rp := pickRepo(r)
			when := date.Add(time.Duration(pickHour(r))*time.Hour + time.Duration(r.IntN(60))*time.Minute)
			out = append(out, gitlog.Commit{
				Hash:    hash(r),
				Repo:    rp.name,
				Author:  Author,
				Email:   "you@example.com",
				When:    when,
				Subject: subjects[r.IntN(len(subjects))],
				Files:   changes(r, rp),
			})
		}
	}

	// Everybody has that one commit.
	out = append(out, gitlog.Commit{
		Hash: hash(r), Repo: "orbit-api", Author: Author, Email: "you@example.com",
		When:    time.Date(year, time.March, 14, 23, 47, 0, 0, loc),
		Subject: "feat: v2 query engine",
		Files: []gitlog.FileChange{
			{Path: "internal/engine/planner.go", Added: 1480, Deleted: 12},
			{Path: "internal/engine/executor.go", Added: 960, Deleted: 4},
			{Path: "internal/engine/planner_test.go", Added: 610},
		},
	})
	return out
}

func pickRepo(r *rand.Rand) repo {
	total := 0
	for _, rp := range repos {
		total += rp.weight
	}
	n := r.IntN(total)
	for _, rp := range repos {
		if n < rp.weight {
			return rp
		}
		n -= rp.weight
	}
	return repos[0]
}

func pickHour(r *rand.Rand) int {
	total := 0
	for _, w := range hourWeights {
		total += w
	}
	n := r.IntN(total)
	for h, w := range hourWeights {
		if n < w {
			return h
		}
		n -= w
	}
	return 12
}

func changes(r *rand.Rand, rp repo) []gitlog.FileChange {
	k := 1 + r.IntN(min(3, len(rp.files)))
	picked := r.Perm(len(rp.files))[:k]
	out := make([]gitlog.FileChange, k)
	for i, idx := range picked {
		added, deleted := 1+r.IntN(60), r.IntN(30)
		if r.Float64() < 0.05 {
			added += 200 + r.IntN(300)
		}
		out[i] = gitlog.FileChange{Path: rp.files[idx], Added: added, Deleted: deleted}
	}
	return out
}

func hash(r *rand.Rand) string {
	return fmt.Sprintf("%016x%016x%08x", r.Uint64(), r.Uint64(), r.Uint32())
}
