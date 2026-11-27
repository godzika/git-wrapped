#!/usr/bin/env bash
# Generates a git wrapped card for a GitHub user. action.yml runs this in
# GitHub Actions; every input arrives as a WRAPPED_* environment variable,
# so nothing from the workflow is ever pasted into the script itself.
#
# Needs: git, gh (authenticated through GH_TOKEN or `gh auth login`) and
# git-wrapped on PATH.
set -euo pipefail

user="${WRAPPED_USER:?WRAPPED_USER is required}"
output="${WRAPPED_OUTPUT:-wrapped.svg}"
year="${WRAPPED_YEAR:-}"
work="${RUNNER_TEMP:-$(mktemp -d)}/git-wrapped-repos"

notice() { echo "::notice::$*"; }
fail() { echo "::error::$*"; exit 1; }

# Same default as the CLI: the current year, or last year during January.
wrap_year="$year"
if [[ -z "$wrap_year" ]]; then
  wrap_year="$(date -u +%Y)"
  [[ "$(date -u +%m)" == "01" ]] && wrap_year=$((wrap_year - 1))
fi
[[ "$wrap_year" =~ ^[0-9]{4}$ ]] || fail "year must look like 2026, got '$wrap_year'"

# --- Which repositories? -------------------------------------------------
list_args=(--limit 1000 --json nameWithOwner --jq '.[].nameWithOwner')
[[ "${WRAPPED_INCLUDE_FORKS:-false}" == "true" ]] || list_args+=(--source)
case "${WRAPPED_VISIBILITY:-all}" in
  all) ;;
  public | private) list_args+=(--visibility "$WRAPPED_VISIBILITY") ;;
  *) fail "visibility must be all, public or private, got '$WRAPPED_VISIBILITY'" ;;
esac

repos=()
while IFS= read -r repo; do
  [[ -n "$repo" ]] && repos+=("$repo")
done < <(gh repo list "$user" "${list_args[@]}")
while IFS= read -r repo; do
  repo="$(echo "$repo" | tr -d '[:space:]')"
  [[ -n "$repo" ]] && repos+=("$repo")
done <<< "${WRAPPED_REPOS:-}"
[[ ${#repos[@]} -gt 0 ]] || fail "no repositories found for $user"

# --- Clone just enough history -------------------------------------------
# A shallow clone makes its oldest commit look like it added every file.
# Starting two months before the year and deepening by one more commit keeps
# that inflated boundary commit outside the year being wrapped.
since="$((wrap_year - 1))-11-01"
rm -rf "$work"
mkdir -p "$work"
echo "Cloning ${#repos[@]} repositories (history since $since)…"

clone_one() {
  local repo="$1" dest="$work/${1//\//__}"
  if gh repo clone "$repo" "$dest" -- --quiet --no-checkout --no-single-branch --shallow-since="$since" 2>/dev/null; then
    git -C "$dest" fetch --quiet --deepen=1 2>/dev/null || true
  else
    rm -rf "$dest"
    echo "  skipped $repo (no commits since $since, or no access)"
  fi
}
export -f clone_one
export work since
printf '%s\n' "${repos[@]}" | sort -u | xargs -P 6 -I {} bash -c 'clone_one "$1"' _ {}

# --- Who counts as "you"? -------------------------------------------------
# The login also matches GitHub's noreply address (12345+login@users.noreply.github.com).
authors=("$user")
name="$(gh api "users/$user" --jq '.name // empty' 2>/dev/null || true)"
[[ -n "$name" ]] && authors+=("$name")
while IFS= read -r author; do
  author="$(echo "$author" | sed -E 's/^[[:space:]]+|[[:space:]]+$//g')"
  [[ -n "$author" ]] && authors+=("$author")
done <<< "${WRAPPED_AUTHORS:-}"

args=("$work" --depth 1 --year "$wrap_year" --svg "$output")
for author in "${authors[@]}"; do
  args+=(--author "$author")
done

mkdir -p "$(dirname "$output")"
git-wrapped "${args[@]}"
[[ -n "${GITHUB_OUTPUT:-}" ]] && echo "path=$output" >> "$GITHUB_OUTPUT"

# --- Commit the card ------------------------------------------------------
if [[ "${WRAPPED_COMMIT:-true}" != "true" ]]; then
  exit 0
fi
git rev-parse --is-inside-work-tree > /dev/null 2>&1 ||
  fail "run actions/checkout before this action so the card can be committed, or set commit: false"

git add -- "$output"
if git diff --cached --quiet -- "$output"; then
  notice "the card is already up to date"
  exit 0
fi
git -c user.name="github-actions[bot]" \
  -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
  commit --quiet -m "${WRAPPED_COMMIT_MESSAGE:-chore: update git wrapped card}" -- "$output"
git push --quiet
notice "updated $output"
