#!/bin/sh
# Take upstream changes into this fork in a controlled way.
#
#   sh security-audit/sync-upstream.sh check           fetch upstream, run the safety checks, list new commits
#   sh security-audit/sync-upstream.sh branch          create the audit branch audit/<date>_<upstream-head> from main
#   sh security-audit/sync-upstream.sh merge <commit>  merge an audited upstream commit into main, then verify
#
# It uses only git and standard shell tools. It runs no repository code and never pushes.
set -eu

UPSTREAM_URL=https://github.com/BaaRai/ARTEX.git
g() { git -c core.hooksPath=/dev/null "$@"; }
die() { echo "FAIL: $*"; exit 1; }

cd "$(git rev-parse --show-toplevel)"

checks() {
  url=$(git remote get-url upstream 2>/dev/null) || die "no remote 'upstream'. Run: git remote add upstream $UPSTREAM_URL"
  [ "$url" = "$UPSTREAM_URL" ] || echo "WARN: upstream is $url, expected $UPSTREAM_URL"
  hooks=$(find .git/hooks -type f ! -name '*.sample' 2>/dev/null || true)
  [ -z "$hooks" ] || die "active git hooks: $hooks"
  cfg=$(git config --show-origin --get-regexp '^(core\.(hookspath|fsmonitor)|include)' || true)
  [ -z "$cfg" ] || die "git configuration can run programs: $cfg"
  echo "OK:   no git hooks, no hooksPath, fsmonitor or include in the git configuration"
  extra=$(git config --show-origin --get-regexp '^(filter\.|diff\..*\.textconv|core\.(sshcommand|pager)|merge\..*\.driver)' || true)
  [ -z "$extra" ] || { echo "INFO: other git configuration that runs programs (check it):"; echo "$extra" | sed 's/^/      /'; }
  g fetch --no-tags upstream
  head=$(git rev-parse --short upstream/main)
  touched=$(git ls-tree --name-only upstream/main -- security-audit; git log --oneline main..upstream/main -- security-audit)
  [ -z "$touched" ] || die "upstream touches security-audit/: $touched"
  echo "OK:   upstream does not touch security-audit/"
  own=$(git log --format='%h %an %s' main -- security-audit/verify-fork.sh security-audit/sync-upstream.sh security-audit/skill)
  echo "INFO: commits that changed the audit scripts and the skill (must all be yours):"
  echo "$own" | sed 's/^/      /'
}

case "${1:-}" in
check)
  checks
  base=$(git merge-base main upstream/main)
  n=$(git rev-list --count main..upstream/main)
  echo "INFO: upstream/main is $(git rev-parse --short upstream/main). main lacks $n upstream commits."
  echo "INFO: range to audit: $(git rev-parse --short "$base")..$(git rev-parse --short upstream/main)"
  git log --oneline main..upstream/main | head -50
  ;;
branch)
  checks
  name="audit/$(date +%Y-%m-%d)_$(git rev-parse --short=8 upstream/main)"
  g branch "$name" main
  echo "OK:   created $name from main. Audit folder: security-audit/${name#audit/}/"
  ;;
merge)
  commit=${2:?usage: sh security-audit/sync-upstream.sh merge <audited-upstream-commit>}
  checks
  git merge-base --is-ancestor "$commit" upstream/main || die "$commit is not in upstream/main"
  [ -z "$(git status --porcelain --untracked-files=no)" ] || die "the working tree has changes. Commit or stash them first."
  g switch main
  if git merge-base --is-ancestor "$commit" main; then
    echo "OK:   main already contains $commit. Nothing to merge."
  else
    short=$(git rev-parse --short=8 "$commit")
    g merge --no-ff --no-edit -m "Merge upstream $short into main

Take the upstream commits up to $short, which the audit in
security-audit/ reviewed." "$commit"
  fi
  sh security-audit/verify-fork.sh "$commit"
  echo "NEXT: review the result, then push with:"
  echo "      git -c core.hooksPath=/dev/null push origin main"
  echo "      optional tag: git -c core.hooksPath=/dev/null tag -a audited/<folder> -m '<message>' HEAD"
  ;;
*)
  sed -n 2,8p "$0"
  exit 2
  ;;
esac
