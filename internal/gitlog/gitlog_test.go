package gitlog

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	input := "\x1eabc123\x1fLuka\x1fluka@example.com\x1f2026-03-01T23:30:00+04:00\x1ffeat: add parser\n" +
		"\n" +
		"10\t2\tmain.go\n" +
		"-\t-\tlogo.png\n" +
		"3\t3\tinternal/{old => new}/file.go\n" +
		"1\t0\t\"weird\\tname.txt\"\n" +
		"\x1edef456\x1fAna\x1fana@example.com\x1f2026-03-02T09:00:00Z\x1ffix: typo \x1f in subject\n" +
		"\n" +
		"1\t1\tREADME.md\n"

	commits, err := Parse(strings.NewReader(input), "demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 2 {
		t.Fatalf("got %d commits, want 2", len(commits))
	}

	c := commits[0]
	if c.Hash != "abc123" || c.Author != "Luka" || c.Repo != "demo" || c.Subject != "feat: add parser" {
		t.Errorf("unexpected header: %+v", c)
	}
	if c.When.Hour() != 23 {
		t.Errorf("hour should stay in the author's time zone, got %d", c.When.Hour())
	}
	want := []FileChange{
		{Path: "main.go", Added: 10, Deleted: 2},
		{Path: "logo.png", Binary: true},
		{Path: "internal/new/file.go", Added: 3, Deleted: 3},
		{Path: "weird\tname.txt", Added: 1},
	}
	if !slices.Equal(c.Files, want) {
		t.Errorf("files:\n got %+v\nwant %+v", c.Files, want)
	}
	if got := commits[1].Subject; got != "fix: typo \x1f in subject" {
		t.Errorf("subject with separator was mangled: %q", got)
	}
}

func TestResolveRename(t *testing.T) {
	tests := map[string]string{
		"main.go":                     "main.go",
		"old.go => new.go":            "new.go",
		"src/{old => new}/main.go":    "src/new/main.go",
		"src/{ => pkg}/main.go":       "src/pkg/main.go",
		"src/{pkg => }/main.go":       "src/main.go",
		"{a => b}.go":                 "b.go",
		"docs/{guide.md => intro.md}": "docs/intro.md",
	}
	for in, want := range tests {
		if got := resolveRename(in); got != want {
			t.Errorf("resolveRename(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLogReadsRealRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	git := func(env []string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		cmd.Env = append(cmd.Env, env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(author, email, date, file, content, msg string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		git(nil, "add", file)
		git([]string{
			"GIT_AUTHOR_NAME=" + author, "GIT_AUTHOR_EMAIL=" + email, "GIT_AUTHOR_DATE=" + date,
			"GIT_COMMITTER_NAME=" + author, "GIT_COMMITTER_EMAIL=" + email, "GIT_COMMITTER_DATE=" + date,
		}, "commit", "-q", "-m", msg)
	}

	git(nil, "init", "-q", "-b", "main")
	commit("Luka", "luka@example.com", "2026-03-01T23:30:00+04:00", "a.go", "package a\n\nfunc A() {}\n", "feat: add a")
	commit("Ana", "ana@example.com", "2026-03-02T10:00:00+04:00", "b.go", "package b\n", "add b")
	commit("Luka", "LUKA@example.com", "2026-03-03T01:15:00+04:00", "a.go", "package a\n", "fix: shrink a")

	ctx := context.Background()
	repo := Repo{Path: dir, Name: "demo"}

	all, err := Log(ctx, repo, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("got %d commits, want 3", len(all))
	}

	mine, err := Log(ctx, repo, Options{Authors: []string{"luka@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(mine) != 2 {
		t.Fatalf("author filter should be case-insensitive: got %d commits, want 2", len(mine))
	}
	latest := mine[0]
	if latest.Subject != "fix: shrink a" || latest.When.Hour() != 1 {
		t.Errorf("unexpected latest commit: %+v", latest)
	}
	if want := []FileChange{{Path: "a.go", Deleted: 2}}; !slices.Equal(latest.Files, want) {
		t.Errorf("numstat: got %+v, want %+v", latest.Files, want)
	}

	recent, err := Log(ctx, repo, Options{Since: time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 2 {
		t.Errorf("since filter: got %d commits, want 2", len(recent))
	}
}

func TestLogReportsGitErrors(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	_, err := Log(context.Background(), Repo{Path: t.TempDir(), Name: "nope"}, Options{})
	if err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("want a readable 'not a git repository' error, got %v", err)
	}
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{
		"alpha/.git",
		"work/beta/.git",
		"work/beta/nested/.git", // inside another repo: not separate
		"node_modules/pkg/.git", // skipped folder
		".hidden/gamma/.git",    // hidden folder
		"a/b/c/too-deep/.git",   // deeper than maxDepth
		"x/app/.git",
		"y/app/.git",
	} {
		if err := os.MkdirAll(filepath.Join(root, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	repos, err := Discover(context.Background(), []string{root}, 3)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range repos {
		names = append(names, r.Name)
	}
	slices.Sort(names)
	want := []string{"alpha", "beta", "x/app", "y/app"}
	if !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}

	// Pointing straight at a repository returns just that repository.
	single, err := Discover(context.Background(), []string{filepath.Join(root, "alpha")}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(single) != 1 || single[0].Name != "alpha" {
		t.Errorf("got %+v, want just alpha", single)
	}
}
