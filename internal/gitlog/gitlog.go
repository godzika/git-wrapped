// Package gitlog reads commit history out of git repositories.
//
// It shells out to the git binary instead of using a pure-Go implementation:
// git is much faster on large histories and automatically respects the
// user's config and .mailmap.
package gitlog

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Repo is a git repository on disk.
type Repo struct {
	Path string // absolute path to the work tree
	Name string // short, unique display name
}

// FileChange is one line of `git log --numstat`.
type FileChange struct {
	Path    string
	Added   int
	Deleted int
	Binary  bool
}

// Commit is a single non-merge commit.
type Commit struct {
	Hash    string
	Repo    string
	Author  string
	Email   string
	When    time.Time // author date, in the author's own time zone
	Subject string
	Files   []FileChange
}

// Options limits which commits Log returns.
type Options struct {
	Since time.Time
	Until time.Time
	// Authors are case-insensitive substrings matched against the author
	// name and email. A commit matching any of them is kept. Empty means
	// every author.
	Authors []string
}

const (
	recordSep = '\x1e'
	fieldSep  = "\x1f"
	logFormat = "%x1e%H%x1f%aN%x1f%aE%x1f%aI%x1f%s"
)

// Log returns the non-merge commits reachable from any local branch,
// remote-tracking branch or tag of repo.
func Log(ctx context.Context, repo Repo, opts Options) ([]Commit, error) {
	args := []string{
		"-C", repo.Path,
		"-c", "core.quotePath=false",
		"-c", "log.showSignature=false",
		"log", "--branches", "--remotes", "--tags",
		"--no-merges", "--numstat", "--no-color",
		"--format=" + logFormat,
	}
	if !opts.Since.IsZero() {
		args = append(args, "--since="+opts.Since.Format(time.RFC3339))
	}
	if !opts.Until.IsZero() {
		args = append(args, "--until="+opts.Until.Format(time.RFC3339))
	}
	if len(opts.Authors) > 0 {
		args = append(args, "--fixed-strings", "--regexp-ignore-case")
		for _, a := range opts.Authors {
			args = append(args, "--author="+a)
		}
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	commits, parseErr := Parse(stdout, repo.Name)
	if parseErr != nil {
		_, _ = io.Copy(io.Discard, stdout) // let git exit cleanly
	}
	if err := cmd.Wait(); err != nil {
		return nil, gitError(err, stderr.String())
	}
	return commits, parseErr
}

// Parse reads the output of `git log --numstat --format=<logFormat>`.
func Parse(r io.Reader, repo string) ([]Commit, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16<<20)
	var commits []Commit
	for sc.Scan() {
		line := sc.Text()
		if len(line) > 0 && line[0] == recordSep {
			c, err := parseHeader(line[1:], repo)
			if err != nil {
				return nil, err
			}
			commits = append(commits, c)
			continue
		}
		if line == "" || len(commits) == 0 {
			continue
		}
		if fc, ok := parseNumstat(line); ok {
			last := &commits[len(commits)-1]
			last.Files = append(last.Files, fc)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return commits, nil
}

func parseHeader(s, repo string) (Commit, error) {
	f := strings.SplitN(s, fieldSep, 5)
	if len(f) != 5 {
		return Commit{}, fmt.Errorf("gitlog: malformed commit header %q", s)
	}
	when, err := time.Parse(time.RFC3339, f[3])
	if err != nil {
		return Commit{}, fmt.Errorf("gitlog: bad author date %q: %w", f[3], err)
	}
	return Commit{Hash: f[0], Repo: repo, Author: f[1], Email: f[2], When: when, Subject: f[4]}, nil
}

func parseNumstat(line string) (FileChange, bool) {
	parts := strings.SplitN(line, "\t", 3)
	if len(parts) != 3 {
		return FileChange{}, false
	}
	fc := FileChange{Path: cleanPath(parts[2])}
	if parts[0] == "-" && parts[1] == "-" {
		fc.Binary = true
		return fc, true
	}
	added, err1 := strconv.Atoi(parts[0])
	deleted, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return FileChange{}, false
	}
	fc.Added, fc.Deleted = added, deleted
	return fc, true
}

func cleanPath(p string) string {
	p = resolveRename(p)
	if len(p) >= 2 && p[0] == '"' && p[len(p)-1] == '"' {
		if u, err := strconv.Unquote(p); err == nil {
			return u
		}
	}
	return p
}

// resolveRename turns git's rename notation into the new path:
//
//	old.go => new.go          -> new.go
//	src/{old => new}/main.go  -> src/new/main.go
//	src/{ => pkg}/main.go     -> src/pkg/main.go
func resolveRename(p string) string {
	if i := strings.IndexByte(p, '{'); i >= 0 {
		if j := strings.IndexByte(p[i:], '}'); j >= 0 {
			j += i
			inner := p[i+1 : j]
			if k := strings.Index(inner, " => "); k >= 0 {
				out := p[:i] + inner[k+4:] + p[j+1:]
				return strings.ReplaceAll(out, "//", "/")
			}
		}
	}
	if k := strings.Index(p, " => "); k >= 0 {
		return p[k+4:]
	}
	return p
}

func gitError(err error, stderr string) error {
	msg := strings.TrimSpace(stderr)
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	msg = strings.TrimPrefix(msg, "fatal: ")
	if msg == "" {
		return err
	}
	return errors.New(msg)
}

// Identity returns the user.name and user.email git would use in dir.
func Identity(ctx context.Context, dir string) (name, email string) {
	return configValue(ctx, dir, "user.name"), configValue(ctx, dir, "user.email")
}

func configValue(ctx context.Context, dir, key string) string {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "config", "--get", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Result is the outcome of reading one repository.
type Result struct {
	Repo    Repo
	Commits []Commit
	Err     error
}

// LogAll reads many repositories concurrently. optsFor decides the options
// for each repo (returning an error skips it), and done, if non-nil, is
// called once per finished repository.
func LogAll(ctx context.Context, repos []Repo, workers int, optsFor func(Repo) (Options, error), done func()) []Result {
	results := make([]Result, len(repos))
	sem := make(chan struct{}, max(workers, 1))
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			res := Result{Repo: repo}
			opts, err := optsFor(repo)
			if err == nil {
				res.Commits, err = Log(ctx, repo, opts)
			}
			res.Err = err
			results[i] = res
			if done != nil {
				done()
			}
		}()
	}
	wg.Wait()
	return results
}
