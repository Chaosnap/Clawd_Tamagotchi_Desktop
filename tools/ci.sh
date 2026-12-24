#!/bin/bash
# Waits until a workflow has finished with a commit (default: HEAD) and brings its report here (not part of the repository):
#   tools/ci.sh [commit]         the workflow "check", to .ci/
#   tools/ci.sh build [commit]   the workflow "build", to .build/
# Uses git only: no login, no API.
cd "$(dirname "$0")/.." || exit 1
branch=ci-report to=.ci
[ "$1" = build ] && { branch=build-report to=.build; shift; }
want=$(git rev-parse "${1:-HEAD}") s=
for _ in $(seq 1 150); do
  git fetch -q origin "+$branch:refs/remotes/origin/$branch" 2>/dev/null
  s=$(git log -1 --format=%s "origin/$branch" 2>/dev/null)
  case $s in "$want"*) break ;; esac
  s=; sleep 6
done
[ -z "$s" ] && { echo "no report for $want"; exit 1; }
rm -rf "$to" && mkdir "$to" && git archive "origin/$branch" | tar -x -C "$to"
echo "$s"; cat "$to/summary.txt"
