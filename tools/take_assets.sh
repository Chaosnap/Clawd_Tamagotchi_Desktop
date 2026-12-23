#!/bin/bash
# Copies the finished pictures, fonts and tunes of the last report (see ci.sh) into assets/, so that the repository holds them, too.
cd "$(dirname "$0")/.." || exit 1
[ -d .ci/assets ] || { echo "run tools/ci.sh first"; exit 1; }
cp -r .ci/assets/. assets/ && git status --short assets | head
