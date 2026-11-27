package stats

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Badge is a fun title earned from the year's habits.
type Badge struct {
	Emoji string `json:"emoji"`
	Title string `json:"title"`
	Desc  string `json:"description"`
	score float64
}

var defaultPersona = Badge{
	Emoji: "🌱",
	Title: "Steady Shipper",
	Desc:  "No drama, no all-nighters. Just a steady stream of good commits.",
}

// Data and prose formats don't count towards the Polyglot badge.
var notProgramming = map[string]bool{
	"Markdown": true, "JSON": true, "YAML": true, "TOML": true, "XML": true,
	"Text": true, "reStructuredText": true, "CSV": true,
}

// badges returns every badge s has earned, strongest first. Each rule
// produces a score where 1 means "just made it"; the top one becomes the
// persona.
func badges(s *Stats) []Badge {
	var out []Badge
	add := func(score float64, emoji, title, desc string) {
		if score >= 1 {
			out = append(out, Badge{Emoji: emoji, Title: title, Desc: desc, score: min(score, 3)})
		}
	}
	n := float64(s.Commits)
	share := func(v int) float64 { return float64(v) / n }
	pct := func(v int) int { return int(math.Round(share(v) * 100)) }

	// Habit badges need enough commits to mean anything.
	if s.Commits >= 10 {
		night := sum(s.Hours[22:]) + sum(s.Hours[:4])
		add(share(night)/0.25, "🦉", "Night Owl",
			fmt.Sprintf("%d%% of your commits landed between 10pm and 4am.", pct(night)))

		early := sum(s.Hours[5:9])
		add(share(early)/0.25, "🌅", "Early Bird",
			fmt.Sprintf("%d%% of your commits happened before 9am.", pct(early)))

		weekend := s.Weekdays[5] + s.Weekdays[6]
		add(share(weekend)/0.30, "🎮", "Weekend Warrior",
			fmt.Sprintf("%d%% of your commits were made on weekends.", pct(weekend)))

		office := 0
		for d := range 5 {
			office += sum(s.Punchcard[d][9:18])
		}
		add(share(office)/0.75, "💼", "Nine-to-Fiver",
			fmt.Sprintf("%d%% of your commits happened during office hours. Work-life balance unlocked.", pct(office)))

		add(share(s.Messages.Fixes)/0.25, "🐛", "Bug Squasher",
			fmt.Sprintf("%d%% of your commits were fixes.", pct(s.Messages.Fixes)))

		if avg := s.Messages.AvgLength; avg >= 50 {
			add(avg/50, "📚", "Novelist",
				fmt.Sprintf("Your commit messages average %.0f characters. Reviewers love you.", avg))
		} else if avg > 0 && avg <= 15 {
			add(15/avg, "🤏", "Minimalist",
				fmt.Sprintf("Your commit messages average just %.0f characters.", avg))
		}
	}

	add(float64(s.Streak.Days)/14, "🔥", "Streak Machine",
		fmt.Sprintf("You committed %d days in a row.", s.Streak.Days))
	add(float64(s.ActiveDays)/200, "📅", "Daily Driver",
		fmt.Sprintf("You showed up on %d different days.", s.ActiveDays))
	add(n/1000, "🚀", "Commit Machine",
		fmt.Sprintf("%s commits in one year. Do you ever sleep?", formatNum(s.Commits)))

	if s.Deleted >= 500 && s.Deleted > s.Added {
		add(float64(s.Deleted)/float64(max(s.Added, 1)), "🧹", "The Janitor",
			"You deleted more code than you wrote. The best code is no code.")
	}
	if s.Added >= 2000 && s.Added >= 3*s.Deleted {
		add(float64(s.Added)/float64(3*max(s.Deleted, 1)), "🧱", "Builder",
			fmt.Sprintf("You wrote %s lines and deleted only %s. Something big is coming.",
				formatNum(s.Added), formatNum(s.Deleted)))
	}

	langs := 0
	for _, l := range s.Languages {
		if l.Percent >= 2 && !notProgramming[l.Name] {
			langs++
		}
	}
	add(float64(langs)/5, "🌍", "Polyglot",
		fmt.Sprintf("You wrote code in %d different languages.", langs))

	if s.Biggest != nil {
		add(float64(s.Biggest.Lines)/2000, "💥", "Big Bang",
			fmt.Sprintf("One commit changed %s lines at once.", formatNum(s.Biggest.Lines)))
	}

	slices.SortStableFunc(out, func(a, b Badge) int { return cmp.Compare(b.score, a.score) })
	return out
}
