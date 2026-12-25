#!/bin/bash
# Waits until a workflow has finished with a commit (default: HEAD) and brings its report here (not part of the repository):
#   tools/ci.sh [commit]         the workflow "check", to .ci/
#   tools/ci.sh build [commit]   the workflow "build", to .build/
#   tools/ci.sh demo [commit]    the workflow "demo", to .demo/
#   tools/ci.sh look [commit]    the workflow "look", to .look/
#   tools/ci.sh movie [commit]   the workflow "movie", to .movie/ (what is to be known about the video, not the video)
# Uses git only: no login, no API.
main() { # as a function, so that this file may be edited while it waits
  cd "$(dirname "$0")/.." || exit 1
  local branch=ci-report to=.ci want s=
  case $1 in build | demo | look | movie) branch=$1-report to=.$1; shift ;; esac
  want=$(git rev-parse "${1:-HEAD}")
  for _ in $(seq 1 300); do
    git fetch -q origin "+$branch:refs/remotes/origin/$branch" 2>/dev/null
    s=$(git log -1 --format=%s "origin/$branch" 2>/dev/null)
    case $s in "$want"*) break ;; esac
    s=; sleep 6
  done
  [ -z "$s" ] && { echo "no report for $want"; exit 1; }
  # only the newest report matters: the older ones may go the next time git cleans up (at once: git gc --prune=now)
  git reflog expire --expire=now --expire-unreachable=now "refs/remotes/origin/$branch" 2>/dev/null
  rm -rf "$to" && mkdir "$to" && git archive "origin/$branch" | tar -x -C "$to"
  echo "$s"; cat "$to/summary.txt"
}
main "$@"; exit
