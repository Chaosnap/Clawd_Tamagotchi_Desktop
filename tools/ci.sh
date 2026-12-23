#!/bin/bash
# Waits until the workflow "check" has finished with a commit (default: HEAD) and brings its report to .ci/ (not part of the repository).
# Uses git only: no login, no API.
cd "$(dirname "$0")/.." || exit 1
want=$(git rev-parse "${1:-HEAD}") s=
for _ in $(seq 1 100); do
  git fetch -q origin +ci-report:refs/remotes/origin/ci-report 2>/dev/null
  s=$(git log -1 --format=%s origin/ci-report 2>/dev/null)
  case $s in "$want"*) break ;; esac
  s=; sleep 6
done
[ -z "$s" ] && { echo "no report for $want"; exit 1; }
rm -rf .ci && mkdir .ci && git archive origin/ci-report | tar -x -C .ci
echo "$s"; cat .ci/summary.txt
