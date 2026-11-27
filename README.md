<div align="center">

# git wrapped 🎁

**Your year in git, wrapped.**

A Spotify Wrapped–style recap of your commits, right in your terminal.
Heatmaps, streaks, your coding clock, your favorite languages, and a coding persona.

[![CI](https://github.com/godzika/git-wrapped/actions/workflows/ci.yml/badge.svg)](https://github.com/godzika/git-wrapped/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/godzika/git-wrapped)](https://goreportcard.com/report/github.com/godzika/git-wrapped)
[![Latest release](https://img.shields.io/github/v/release/godzika/git-wrapped?color=ff5faf)](https://github.com/godzika/git-wrapped/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-af87ff)](LICENSE)

<img src="assets/card.svg" alt="A git wrapped card: 423 commits, 177 active days, a 22-day streak and a contribution heatmap" width="820">

<sub>Made with <code>git wrapped --svg</code> using demo data. Yours will look like this.</sub>

<!-- Record with `vhs demo.tape` (see "Recording the demo" below), then uncomment:
<img src="assets/demo.gif" alt="git wrapped --story" width="820">
-->

</div>

```bash
go install github.com/godzika/git-wrapped@latest
git wrapped --story
```

## What you get

- 📅 **A contribution heatmap** for the whole year, plus your longest streak and busiest day
- ⏰ **Your coding clock**: which hours and weekdays you actually ship
- 🌍 **Top languages, repositories and files**, with lock files and vendored code filtered out
- 💬 **How you write commits**: your favorite opening word, how often you fix things, your shortest message
- 💥 **Your biggest commit** of the year
- 🦉 **A coding persona**: Night Owl, Streak Machine, Janitor, Polyglot and more
- 🎬 **Story mode**: one stat per slide, animated, Wrapped-style
- 🖼️ **A shareable card**: an SVG image for your GitHub profile or social media
- 📁 **All your repos at once**: point it at `~/code` and it finds every repository
- 🔒 **100% local**: it only reads your git history. Nothing is uploaded, ever

## Install

**With Go** (1.24+):

```bash
go install github.com/godzika/git-wrapped@latest
```

**Prebuilt binaries** for Linux, macOS and Windows are on the [releases page](https://github.com/godzika/git-wrapped/releases).

The binary is called `git-wrapped`, so git picks it up as a subcommand. `git wrapped` and `git-wrapped` both work.

## Usage

```bash
git wrapped                       # this repository, this year
git wrapped ~/code                # every repository under ~/code
git wrapped --story               # play it as an animated story
git wrapped --svg wrapped.svg     # save a card to share
git wrapped --year 2025           # a different year
git wrapped --everyone            # the whole team, not just you
git wrapped --author "Ada"        # someone else (or another email of yours)
git wrapped --json > wrapped.json # raw numbers for your own charts
git wrapped --demo --story        # a made-up year, to try it out
```

| Flag | Description |
| --- | --- |
| `-y, --year` | Year to wrap. Defaults to the current year (last year during January). |
| `-s, --story` | Interactive full-screen story. Use `→`/`space` for next, `←` for back, `q` to quit. |
| `-a, --author TEXT` | Count commits whose author name or email contains `TEXT`. Repeat it to match several identities. |
| `-e, --everyone` | Count commits from every author. |
| `--svg FILE` | Save a shareable card as an SVG image (`-` writes it to stdout). |
| `--json` | Print the stats as JSON. |
| `--depth N` | How deep to look for repositories inside a folder (default 3). |
| `--demo` | Show a believable, made-up year instead of your own. |

### Whose commits count?

By default git-wrapped counts commits that match the `user.name` or `user.email` git is configured with in each repository. If you've committed under several emails (work, personal, GitHub's noreply address), pass each one:

```bash
git wrapped ~/code -a you@work.com -a you@personal.dev -a 12345+you@users.noreply.github.com
```

Commits are read from all local branches, remote-tracking branches and tags. Merge commits are skipped, and a commit that shows up in two clones is only counted once.

## Share your card

`--svg` turns your year into a 1200×630 image with your numbers, heatmap, top languages and persona:

```bash
git wrapped ~/code --svg wrapped.svg
```

To show it on your GitHub profile, put `wrapped.svg` in your [profile repository](https://docs.github.com/en/account-and-profile/setting-up-and-managing-your-github-profile/customizing-your-profile/managing-your-profile-readme) (the one named after your username) and add this to its README:

```markdown
![My year in git](wrapped.svg)
```

The size also suits link previews, so the card looks good when you post it online.

### Keep it fresh with GitHub Actions

Let a workflow rebuild the card every day, so your profile always shows your year so far. Add this file to your profile repository as `.github/workflows/git-wrapped.yml`:

```yaml
name: git wrapped

on:
  schedule:
    - cron: "0 6 * * *" # every day at 06:00 UTC
  workflow_dispatch:     # plus a "Run workflow" button

permissions:
  contents: write

jobs:
  card:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: godzika/git-wrapped@v1
```

It finds your repositories, clones just this year's history, writes `wrapped.svg` and commits it only when something changed. Your GitHub login and profile name (and so your `…@users.noreply.github.com` address) count as you automatically.

**Private repositories.** The default token can only see public repositories. To count private work too, create a [fine-grained token](https://github.com/settings/personal-access-tokens/new) with read-only *Contents* access to all your repositories, save it as a secret named `WRAPPED_TOKEN`, and pass `token: ${{ secrets.WRAPPED_TOKEN }}`. The card only shows totals, never repository names, files or commit messages.

| Input | Default | Description |
| --- | --- | --- |
| `user` | repository owner | Whose repositories to wrap. |
| `authors` | | Extra names or emails that count as you, one per line. |
| `repos` | | Extra repositories (`owner/name`, one per line), e.g. in organizations. |
| `visibility` | `all` | `all`, `public` or `private`. |
| `include-forks` | `false` | Also include forks. |
| `year` | current year | Year to wrap. |
| `output` | `wrapped.svg` | Where to write the card. |
| `commit` | `true` | Commit and push the card when it changes. |
| `commit-message` | `chore: update git wrapped card` | Message for that commit. |
| `token` | `github.token` | Token used to list and clone repositories. |

## Personas

Your persona is the badge you earned most convincingly. The rest show up as *also unlocked*.

| Badge | How to earn it |
| --- | --- |
| 🦉 Night Owl | 25%+ of commits between 10pm and 4am |
| 🌅 Early Bird | 25%+ of commits before 9am |
| 🎮 Weekend Warrior | 30%+ of commits on Saturdays and Sundays |
| 💼 Nine-to-Fiver | 75%+ of commits on weekdays, 9am to 6pm |
| 🔥 Streak Machine | 14+ days in a row |
| 📅 Daily Driver | Commits on 200+ different days |
| 🚀 Commit Machine | 1,000+ commits |
| 🐛 Bug Squasher | 25%+ of commits are fixes |
| 🧹 The Janitor | Deleted more lines than you wrote |
| 🧱 Builder | Wrote 3× more than you deleted (2,000+ lines) |
| 🌍 Polyglot | 5+ programming languages |
| 📚 Novelist | Commit messages average 50+ characters |
| 🤏 Minimalist | Commit messages average 15 characters or fewer |
| 💥 Big Bang | A single commit that changed 2,000+ lines |
| 🌱 Steady Shipper | None of the above. Calm, consistent, shipping |

Got an idea for a new badge? [Open an issue](https://github.com/godzika/git-wrapped/issues). They're easy to add in [`internal/stats/persona.go`](internal/stats/persona.go).

## How it works

git-wrapped runs `git log --numstat` in each repository, several repositories in parallel, and crunches the output in Go. Hours and days use the time zone each commit was made in, so a late-night commit still counts as late-night after you travel.

To keep the numbers honest, line counts skip lock files (`go.sum`, `package-lock.json`, …), minified bundles, generated protobuf code and vendored folders (`vendor/`, `node_modules/`, `dist/`).

## Recording the demo

The GIF above is recorded with [VHS](https://github.com/charmbracelet/vhs) from [`demo.tape`](demo.tape), using `--demo` data so no real repositories are shown:

```bash
go install .
vhs demo.tape
```

## Contributing

Issues and pull requests are welcome. To hack on it:

```bash
git clone https://github.com/godzika/git-wrapped
cd git-wrapped
go test ./...
go run . --demo --story
```

## License

[MIT](LICENSE)
