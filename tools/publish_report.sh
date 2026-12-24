#!/bin/bash
# Replaces a branch (default ci-report) by one commit that holds a folder (default report/). The first word of its message is the commit
# that was checked.
branch=${1:-ci-report}
cd "$(dirname "$0")/../${2:-report}" || exit 1
state=ok; grep -q FAIL summary.txt && state=FAIL
git init -q -b "$branch" .
git add -A
git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" commit -qm "$GITHUB_SHA $state"
git push -qf "https://x-access-token:$TOKEN@github.com/$GITHUB_REPOSITORY" "$branch"
