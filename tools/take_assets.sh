#!/bin/bash
# Copies the finished pictures, fonts and tunes of the last report (see ci.sh) into assets/, so that the repository holds them, too,
# and the list of Go modules, which only GitHub Actions can make.
cd "$(dirname "$0")/.." || exit 1
[ -d .ci/assets ] || { echo "run tools/ci.sh first"; exit 1; }
cp -r .ci/assets/. assets/
[ -f .ci/mod/go.sum ] && cp .ci/mod/go.mod .ci/mod/go.sum .
git status --short assets go.mod go.sum | head
