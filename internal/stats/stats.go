// Package stats turns a pile of commits into a year in review.
package stats

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/godzika/git-wrapped/internal/gitlog"
)

// Stats is everything git-wrapped knows about one year.
type Stats struct {
	Year     int    `json:"year"`
	Who      string `json:"who"`
	Everyone bool   `json:"everyone"`

	Commits      int `json:"commits"`
	Added        int `json:"linesAdded"`
	Deleted      int `json:"linesDeleted"`
	FilesTouched int `json:"filesTouched"`
	ActiveDays   int `json:"activeDays"`

	Daily     []int      `json:"daily"`     // commits per day, index 0 is Jan 1
	Months    [12]int    `json:"months"`    // January first
	Weekdays  [7]int     `json:"weekdays"`  // Monday first
	Hours     [24]int    `json:"hours"`     // author's local time
	Punchcard [7][24]int `json:"punchcard"` // weekday × hour
	Streak    Streak     `json:"longestStreak"`
	Busiest   Day        `json:"busiestDay"`
	Repos     []Count    `json:"repositories"`
	Languages []Share    `json:"languages"`
	TopFiles  []Count    `json:"topFiles"`
	Authors   []Count    `json:"authors,omitempty"`
	Biggest   *CommitRef `json:"biggestCommit,omitempty"`
	First     *CommitRef `json:"firstCommit,omitempty"`
	Last      *CommitRef `json:"lastCommit,omitempty"`
	Messages  Messages   `json:"messages"`
	Persona   Badge      `json:"persona"`
	Badges    []Badge    `json:"badges"`
}

// Streak is a run of consecutive days with at least one commit.
type Streak struct {
	Days  int       `json:"days"`
	Start time.Time `json:"start,omitzero"`
	End   time.Time `json:"end,omitzero"`
}

// Day is a calendar day and its commit count.
type Day struct {
	Date    time.Time `json:"date,omitzero"`
	Commits int       `json:"commits"`
}

// Count is a named tally, e.g. commits per repository.
type Count struct {
	Name  string `json:"name"`
	Repo  string `json:"repo,omitempty"`
	Count int    `json:"count"`
}

// Share is a language's slice of the lines written.
type Share struct {
	Name    string  `json:"name"`
	Lines   int     `json:"lines"`
	Percent float64 `json:"percent"`
}

// CommitRef points at one memorable commit.
type CommitRef struct {
	Hash    string    `json:"hash"`
	Repo    string    `json:"repo"`
	Subject string    `json:"subject"`
	When    time.Time `json:"when"`
	Lines   int       `json:"lines"`
}

// Messages describes how someone writes commit messages.
type Messages struct {
	FavoriteWord  string  `json:"favoriteFirstWord,omitempty"`
	FavoriteCount int     `json:"favoriteFirstWordCount"`
	Fixes         int     `json:"fixes"`
	AvgLength     float64 `json:"averageLength"`
	Shortest      string  `json:"shortest,omitempty"`
}

var fixRe = regexp.MustCompile(`(?i)\b(hot|bug)?fix(e[sd]|ing)?\b`)

type fileKey struct{ repo, path string }

// Compute builds the stats for year from commits. Commits from other years
// and duplicates (the same hash seen in two clones) are ignored. everyone
// means the commits come from all authors rather than one person.
func Compute(commits []gitlog.Commit, year int, everyone bool) *Stats {
	s := &Stats{
		Year:      year,
		Everyone:  everyone,
		Daily:     make([]int, daysIn(year)),
		Repos:     []Count{},
		Languages: []Share{},
		TopFiles:  []Count{},
		Badges:    []Badge{},
	}
	var (
		seen     = map[string]bool{}
		repos    = map[string]int{}
		files    = map[fileKey]int{}
		langs    = map[string]int{}
		authors  = map[string]int{}
		openers  = map[string]int{}
		msgRunes int
		msgCount int
	)

	for _, c := range commits {
		if c.When.Year() != year || seen[c.Hash] {
			continue
		}
		seen[c.Hash] = true

		s.Commits++
		wd := weekdayIndex(c.When)
		s.Daily[c.When.YearDay()-1]++
		s.Months[c.When.Month()-1]++
		s.Weekdays[wd]++
		s.Hours[c.When.Hour()]++
		s.Punchcard[wd][c.When.Hour()]++
		repos[c.Repo]++
		authors[c.Author]++

		lines := 0
		for _, f := range c.Files {
			if IsNoise(f.Path) {
				continue
			}
			files[fileKey{c.Repo, f.Path}]++
			s.Added += f.Added
			s.Deleted += f.Deleted
			lines += f.Added + f.Deleted
			if lang := Language(f.Path); lang != "" {
				langs[lang] += f.Added
			}
		}

		ref := &CommitRef{Hash: c.Hash, Repo: c.Repo, Subject: c.Subject, When: c.When, Lines: lines}
		if s.Biggest == nil || lines > s.Biggest.Lines {
			s.Biggest = ref
		}
		if s.First == nil || c.When.Before(s.First.When) {
			s.First = ref
		}
		if s.Last == nil || c.When.After(s.Last.When) {
			s.Last = ref
		}

		if subj := strings.TrimSpace(c.Subject); subj != "" {
			n := utf8.RuneCountInString(subj)
			msgRunes += n
			msgCount++
			if w := openingWord(subj); w != "" {
				openers[w]++
			}
			if fixRe.MatchString(subj) {
				s.Messages.Fixes++
			}
			if s.Messages.Shortest == "" || n < utf8.RuneCountInString(s.Messages.Shortest) {
				s.Messages.Shortest = subj
			}
		}
	}
	if s.Commits == 0 {
		return s
	}

	for _, n := range s.Daily {
		if n > 0 {
			s.ActiveDays++
		}
	}
	s.Streak = longestStreak(s.Daily, year)
	s.Busiest = busiestDay(s.Daily, year)
	s.FilesTouched = len(files)
	s.Repos = topCounts(repos, 0)
	s.TopFiles = topFiles(files, 10)
	s.Languages = shares(langs)
	if everyone {
		s.Who = "Everyone"
		s.Authors = topCounts(authors, 10)
	} else {
		s.Who = topCounts(authors, 1)[0].Name
	}
	if msgCount > 0 {
		s.Messages.AvgLength = float64(msgRunes) / float64(msgCount)
	}
	if top := topCounts(openers, 1); len(top) > 0 {
		s.Messages.FavoriteWord, s.Messages.FavoriteCount = top[0].Name, top[0].Count
	}

	s.Persona = defaultPersona
	if all := badges(s); len(all) > 0 {
		s.Persona, s.Badges = all[0], all[1:]
	}
	return s
}

// Date returns the calendar date of Daily[i].
func (s *Stats) Date(i int) time.Time {
	return time.Date(s.Year, time.January, 1+i, 0, 0, 0, 0, time.UTC)
}

// PeakHour is the hour of day with the most commits.
func (s *Stats) PeakHour() int { return argmax(s.Hours[:]) }

// PeakWeekday is the weekday with the most commits (0 = Monday).
func (s *Stats) PeakWeekday() int { return argmax(s.Weekdays[:]) }

// PeakMonth is the month with the most commits.
func (s *Stats) PeakMonth() time.Month { return time.Month(argmax(s.Months[:]) + 1) }

func longestStreak(daily []int, year int) Streak {
	run, best, bestEnd := 0, 0, -1
	for i, n := range daily {
		if n == 0 {
			run = 0
			continue
		}
		run++
		if run > best {
			best, bestEnd = run, i
		}
	}
	if best == 0 {
		return Streak{}
	}
	day := func(i int) time.Time { return time.Date(year, time.January, 1+i, 0, 0, 0, 0, time.UTC) }
	return Streak{Days: best, Start: day(bestEnd - best + 1), End: day(bestEnd)}
}

func busiestDay(daily []int, year int) Day {
	i := argmax(daily)
	return Day{Date: time.Date(year, time.January, 1+i, 0, 0, 0, 0, time.UTC), Commits: daily[i]}
}

func topCounts(m map[string]int, n int) []Count {
	out := make([]Count, 0, len(m))
	for k, v := range m {
		out = append(out, Count{Name: k, Count: v})
	}
	sortCounts(out)
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

func topFiles(m map[fileKey]int, n int) []Count {
	out := make([]Count, 0, len(m))
	for k, v := range m {
		out = append(out, Count{Name: k.path, Repo: k.repo, Count: v})
	}
	sortCounts(out)
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func sortCounts(c []Count) {
	slices.SortFunc(c, func(a, b Count) int {
		if d := cmp.Compare(b.Count, a.Count); d != 0 {
			return d
		}
		if d := cmp.Compare(a.Name, b.Name); d != 0 {
			return d
		}
		return cmp.Compare(a.Repo, b.Repo)
	})
}

func shares(m map[string]int) []Share {
	total := 0
	for _, v := range m {
		total += v
	}
	out := []Share{}
	if total == 0 {
		return out
	}
	for k, v := range m {
		if v > 0 {
			out = append(out, Share{Name: k, Lines: v, Percent: float64(v) * 100 / float64(total)})
		}
	}
	slices.SortFunc(out, func(a, b Share) int {
		if d := cmp.Compare(b.Lines, a.Lines); d != 0 {
			return d
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}

// openingWord returns the first word of a commit message, lowercased:
// "feat(api): add x" → "feat", "[WIP] stuff" → "wip", "F2: tune" → "f2".
func openingWord(s string) string {
	s = strings.ToLower(s)
	start := strings.IndexFunc(s, unicode.IsLetter)
	if start < 0 {
		return ""
	}
	s = s[start:]
	inWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' }
	if end := strings.IndexFunc(s, func(r rune) bool { return !inWord(r) }); end >= 0 {
		s = s[:end]
	}
	return strings.TrimRight(s, "-")
}

func argmax(v []int) int {
	best := 0
	for i, n := range v {
		if n > v[best] {
			best = i
		}
	}
	return best
}

func sum(v []int) int {
	t := 0
	for _, n := range v {
		t += n
	}
	return t
}

func weekdayIndex(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }

func daysIn(year int) int { return time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC).YearDay() }

func formatNum(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
