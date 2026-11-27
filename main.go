// Command git-wrapped is a Spotify Wrapped–style year in review for your
// git history. Install it on your PATH and run `git wrapped`.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/pflag"

	"github.com/godzika/git-wrapped/internal/card"
	"github.com/godzika/git-wrapped/internal/demo"
	"github.com/godzika/git-wrapped/internal/gitlog"
	"github.com/godzika/git-wrapped/internal/stats"
	"github.com/godzika/git-wrapped/internal/ui"
)

// version is set at build time by GoReleaser.
var version = ""

var errNoIdentity = errors.New("no git user.name or user.email configured")

// config is everything the command line can ask for.
type config struct {
	paths    []string
	year     int
	authors  []string
	everyone bool
	depth    int
	json     bool
	svg      string
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	now := time.Now()
	defaultYear := now.Year()
	if now.Month() == time.January {
		defaultYear-- // in January you still want last year's wrap
	}

	var cfg config
	flags := pflag.NewFlagSet("git-wrapped", pflag.ContinueOnError)
	flags.SortFlags = false
	flags.IntVarP(&cfg.year, "year", "y", defaultYear, "year to wrap")
	flags.StringArrayVarP(&cfg.authors, "author", "a", nil, "count commits whose author name or email contains `TEXT` (repeatable)")
	flags.BoolVarP(&cfg.everyone, "everyone", "e", false, "count commits from every author, not just you")
	story := flags.BoolP("story", "s", false, "play your year as an interactive story")
	flags.StringVar(&cfg.svg, "svg", "", "save a shareable card as an SVG image to `FILE` (- for stdout)")
	flags.BoolVar(&cfg.json, "json", false, "print the raw stats as JSON")
	flags.IntVar(&cfg.depth, "depth", 3, "how many folder levels to search for repositories")
	demoMode := flags.Bool("demo", false, "show a made-up year instead of your own (try it out, record a demo)")
	showVersion := flags.BoolP("version", "v", false, "print the version and exit")
	flags.Usage = func() { usage(flags) }

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "git-wrapped: %v\n\nRun 'git wrapped --help' for usage.\n", err)
		return 2
	}
	if *showVersion {
		fmt.Println("git-wrapped", versionString())
		return 0
	}
	if outputs := btoi(*story) + btoi(cfg.json) + btoi(cfg.svg != ""); outputs > 1 {
		fmt.Fprintln(os.Stderr, "git-wrapped: pick one of --story, --svg or --json")
		return 2
	}
	cfg.paths = flags.Args()
	if len(cfg.paths) == 0 {
		cfg.paths = []string{"."}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var s *stats.Stats
	if *demoMode {
		s = stats.Compute(demo.Commits(cfg.year), cfg.year, false)
	} else {
		var code int
		if s, code = collect(ctx, cfg); s == nil {
			return code
		}
	}

	switch {
	case cfg.json:
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(s); err != nil {
			fmt.Fprintf(os.Stderr, "git-wrapped: %v\n", err)
			return 1
		}
	case cfg.svg == "-":
		fmt.Print(card.SVG(s))
	case cfg.svg != "":
		if err := os.WriteFile(cfg.svg, []byte(card.SVG(s)), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "git-wrapped: %v\n", err)
			return 1
		}
		fmt.Fprintf(os.Stderr, "✨ Saved your card to %s\n\nShow it off in your GitHub profile README:\n  ![My %d in git](%s)\n",
			cfg.svg, s.Year, filepath.ToSlash(filepath.Base(cfg.svg)))
	case *story:
		if !term.IsTerminal(os.Stdout.Fd()) || !term.IsTerminal(os.Stdin.Fd()) {
			fmt.Fprintln(os.Stderr, "git-wrapped: --story needs an interactive terminal")
			return 1
		}
		if err := ui.PlayStory(s); err != nil {
			fmt.Fprintf(os.Stderr, "git-wrapped: %v\n", err)
			return 1
		}
		fmt.Println(ui.SummaryCard(s))
	default:
		fmt.Println(ui.Report(s, terminalWidth()))
	}
	return 0
}

// collect finds the repositories, reads their history and computes the
// stats. On failure it prints why and returns a nil Stats and exit code.
func collect(ctx context.Context, cfg config) (*stats.Stats, int) {
	if _, err := exec.LookPath("git"); err != nil {
		fmt.Fprintln(os.Stderr, "git-wrapped: git is not installed or not on your PATH")
		return nil, 1
	}
	repos, err := gitlog.Discover(ctx, cfg.paths, cfg.depth)
	if err != nil {
		fmt.Fprintf(os.Stderr, "git-wrapped: %v\n", err)
		return nil, 1
	}
	if len(repos) == 0 {
		fmt.Fprintf(os.Stderr, "git-wrapped: no git repositories found in %s\n", strings.Join(cfg.paths, ", "))
		return nil, 1
	}

	// git filters --since/--until by committer date; leave some slack and
	// filter precisely by author date afterwards.
	opts := gitlog.Options{
		Since: time.Date(cfg.year-1, time.December, 30, 0, 0, 0, 0, time.Local),
		Until: time.Date(cfg.year+1, time.March, 1, 0, 0, 0, 0, time.Local),
	}
	optsFor := func(r gitlog.Repo) (gitlog.Options, error) {
		o := opts
		switch {
		case cfg.everyone:
		case len(cfg.authors) > 0:
			o.Authors = cfg.authors
		default:
			name, email := gitlog.Identity(ctx, r.Path)
			for _, v := range []string{email, name} {
				if v != "" {
					o.Authors = append(o.Authors, v)
				}
			}
			if len(o.Authors) == 0 {
				return o, errNoIdentity
			}
		}
		return o, nil
	}

	spin := startSpinner(len(repos), !cfg.json && term.IsTerminal(os.Stderr.Fd()))
	results := gitlog.LogAll(ctx, repos, runtime.NumCPU(), optsFor, spin.tick)
	spin.stop()
	if ctx.Err() != nil {
		return nil, 130
	}

	var commits []gitlog.Commit
	noIdentity := 0
	for _, r := range results {
		switch {
		case errors.Is(r.Err, errNoIdentity):
			noIdentity++
		case r.Err != nil:
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", r.Repo.Name, r.Err)
		default:
			commits = append(commits, r.Commits...)
		}
	}
	if noIdentity == len(repos) {
		fmt.Fprint(os.Stderr, `git-wrapped: can't tell which commits are yours, because git has no user.name or user.email set.

Set it once with:
  git config --global user.email "you@example.com"

or pick commits explicitly with --author "Your Name", or use --everyone.
`)
		fmt.Fprint(os.Stderr, authorHint(ctx, repos, opts, cfg.year))
		return nil, 1
	}
	if noIdentity > 0 {
		fmt.Fprintf(os.Stderr, "warning: skipped %d repositories with no git user.email set (use --author to include them)\n", noIdentity)
	}

	s := stats.Compute(commits, cfg.year, cfg.everyone)
	if s.Commits == 0 {
		who := "from you"
		if cfg.everyone {
			who = "at all"
		}
		fmt.Fprintf(os.Stderr, "No commits %s in %d across %s.\n\n", who, cfg.year, plural(len(repos), "repository", "repositories"))
		fmt.Fprintf(os.Stderr, "Try another year with --year %d", cfg.year-1)
		if !cfg.everyone {
			fmt.Fprint(os.Stderr, `, someone else with --author "name", or the whole team with --everyone`)
		}
		fmt.Fprintln(os.Stderr, ".")
		return nil, 1
	}
	return s, 0
}

func usage(flags *pflag.FlagSet) {
	fmt.Fprintf(os.Stderr, `git-wrapped: your year in git, wrapped.

Usage:
  git wrapped [flags] [path ...]

Each path can be a repository or a folder of repositories (searched up to
--depth levels deep). Defaults to the current directory.

Examples:
  git wrapped                     this repository, this year
  git wrapped ~/code              every repository under ~/code
  git wrapped --story             play it like a story
  git wrapped --svg wrapped.svg   a card for your GitHub profile
  git wrapped -y 2025 --everyone  the whole team's 2025

Flags:
%s`, flags.FlagUsages())
}

func versionString() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

func terminalWidth() int {
	if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
		return w
	}
	if w, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && w > 0 {
		return w
	}
	return 100
}

// authorHint lists who did commit in year, so a user without a configured
// git identity can pick themselves with --author.
func authorHint(ctx context.Context, repos []gitlog.Repo, opts gitlog.Options, year int) string {
	results := gitlog.LogAll(ctx, repos, runtime.NumCPU(), func(gitlog.Repo) (gitlog.Options, error) { return opts, nil }, nil)
	var commits []gitlog.Commit
	for _, r := range results {
		commits = append(commits, r.Commits...)
	}
	authors := stats.Compute(commits, year, true).Authors
	if len(authors) == 0 {
		return ""
	}
	var names []string
	for _, a := range authors[:min(5, len(authors))] {
		names = append(names, fmt.Sprintf("%s (%d)", a.Name, a.Count))
	}
	return fmt.Sprintf("\nAuthors with commits in %d: %s\nFor example:  git wrapped --author %q\n", year, strings.Join(names, ", "), authors[0].Name)
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// spinner shows progress on stderr while repositories are being read.
type spinner struct {
	enabled bool
	total   int
	done    atomic.Int64
	quit    chan struct{}
	wg      sync.WaitGroup
}

func startSpinner(total int, enabled bool) *spinner {
	s := &spinner{enabled: enabled, total: total, quit: make(chan struct{})}
	if !enabled {
		return s
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		t := time.NewTicker(80 * time.Millisecond)
		defer t.Stop()
		for i := 0; ; i++ {
			select {
			case <-s.quit:
				fmt.Fprint(os.Stderr, "\r\033[K")
				return
			case <-t.C:
				fmt.Fprintf(os.Stderr, "\r%s Unwrapping %d/%d repositories…", frames[i%len(frames)], s.done.Load(), s.total)
			}
		}
	}()
	return s
}

func (s *spinner) tick() { s.done.Add(1) }

func (s *spinner) stop() {
	if s.enabled {
		close(s.quit)
		s.wg.Wait()
	}
}
