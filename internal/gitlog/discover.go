package gitlog

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Directories that never contain repositories worth wrapping.
var skipDirs = map[string]bool{
	"node_modules": true,
	"vendor":       true,
	"target":       true,
	"dist":         true,
	"venv":         true,
	"__pycache__":  true,
	"Library":      true,
}

// Discover finds git repositories in roots. A root may be a repository, a
// folder inside one, or a folder that contains repositories somewhere up to
// maxDepth levels below it.
func Discover(ctx context.Context, roots []string, maxDepth int) ([]Repo, error) {
	seen := map[string]bool{}
	var paths []string
	for _, root := range roots {
		found, err := discoverOne(ctx, root, maxDepth)
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			if !seen[p] {
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}
	return nameRepos(paths), nil
}

func discoverOne(ctx context.Context, root string, maxDepth int) ([]string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}
	if isRepo(abs) {
		return []string{abs}, nil
	}

	var repos []string
	err = filepath.WalkDir(abs, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == abs {
				return err
			}
			return nil // unreadable folder: skip it quietly
		}
		if !d.IsDir() {
			return nil
		}
		if path != abs {
			if name := d.Name(); strings.HasPrefix(name, ".") || skipDirs[name] {
				return fs.SkipDir
			}
			if isRepo(path) {
				repos = append(repos, path)
				return fs.SkipDir
			}
		}
		if rel, _ := filepath.Rel(abs, path); rel != "." && strings.Count(rel, string(filepath.Separator))+1 >= maxDepth {
			return fs.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(repos) > 0 {
		return repos, nil
	}

	// Nothing below us: maybe we are inside a repository's subfolder.
	out, err := exec.CommandContext(ctx, "git", "-C", abs, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, nil
	}
	return []string{filepath.Clean(strings.TrimSpace(string(out)))}, nil
}

func isRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// nameRepos gives each repository a short display name, adding the parent
// folder when two repositories share a base name.
func nameRepos(paths []string) []Repo {
	count := map[string]int{}
	for _, p := range paths {
		count[filepath.Base(p)]++
	}
	repos := make([]Repo, len(paths))
	for i, p := range paths {
		name := filepath.Base(p)
		if count[name] > 1 {
			name = filepath.Base(filepath.Dir(p)) + "/" + name
		}
		repos[i] = Repo{Path: p, Name: name}
	}
	return repos
}
