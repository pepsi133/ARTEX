#!/bin/sh
# Check that this fork differs from an audited upstream commit only in
# security-audit/ and in lines added at the top of README.md.
#
# Usage: sh security-audit/verify-fork.sh <audited-upstream-commit> [<fork-commit>]
# Example: sh security-audit/verify-fork.sh 9c5069c6
#
# It uses only git and standard shell tools. It runs no repository code.
set -eu

audited=${1:?usage: sh security-audit/verify-fork.sh <audited-upstream-commit> [<fork-commit>]}
fork=${2:-HEAD}
fail=0

cd "$(git rev-parse --show-toplevel)"

if ! git rev-parse --verify --quiet "$audited^{commit}" >/dev/null; then
  echo "FAIL: commit $audited not found here. Run 'git fetch upstream' first."
  exit 2
fi
echo "Audited upstream commit: $(git rev-parse "$audited")"
echo "Fork commit:             $(git rev-parse "$fork")"

# 1. The fork must contain the audited commit.
if git merge-base --is-ancestor "$audited" "$fork"; then
  echo "OK:   the fork contains the audited commit"
else
  echo "FAIL: the fork does not contain the audited commit"
  fail=1
fi

# 2. Everything outside security-audit/ and README.md must be identical.
changed=$(git diff --name-only "$audited" "$fork" -- . ':!security-audit' ':!README.md')
if [ -z "$changed" ]; then
  echo "OK:   no difference outside security-audit/ and README.md"
else
  echo "FAIL: these files differ outside security-audit/ and README.md:"
  echo "$changed" | sed 's/^/      /'
  fail=1
fi

# 3. README.md must be the upstream README with lines added at the top only.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git show "$audited:README.md" >"$tmp/upstream"
git show "$fork:README.md" >"$tmp/fork"
up_lines=$(grep -c '' <"$tmp/upstream" || true)
fork_lines=$(grep -c '' <"$tmp/fork" || true)
added=$((fork_lines - up_lines))
if [ "$added" -ge 0 ] && tail -n "$up_lines" "$tmp/fork" | cmp -s - "$tmp/upstream"; then
  echo "OK:   README.md is the upstream README with $added lines added at the top:"
  head -n "$added" "$tmp/fork" | sed 's/^/      | /'
else
  echo "FAIL: README.md changes more than lines added at the top"
  fail=1
fi

# 4. Optional: the audited commit must be part of upstream.
if git rev-parse --verify --quiet upstream/main >/dev/null; then
  if git merge-base --is-ancestor "$audited" upstream/main; then
    echo "OK:   the audited commit is in upstream/main"
  else
    echo "WARN: the audited commit is not in your upstream/main"
  fi
else
  echo "NOTE: no upstream/main here. Check on GitHub that $audited exists in BaaRai/ARTEX."
fi

if [ "$fail" -eq 0 ]; then
  echo "RESULT: PASS"
else
  echo "RESULT: FAIL"
fi
exit "$fail"
