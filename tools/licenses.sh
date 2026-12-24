#!/bin/bash
# Collects the licence texts of everything that is inside the program: tools/licenses.sh folder
cd "$(dirname "$0")/.." || exit 1
mkdir -p "$1"
cp "$(go env GOROOT)/LICENSE" "$1/Go.txt"
cp assets/font/OFL.txt "$1/Fusion-Pixel-Font.txt"
go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' ./cmd/clawd | sort -u | while read -r path dir; do
  [ -n "$dir" ] || continue
  for f in "$dir"/LICENSE* "$dir"/NOTICE*; do
    [ -f "$f" ] && { echo "== $path: $(basename "$f")"; echo; cat "$f"; echo; } >> "$1/$(echo "$path" | tr / _).txt"
  done
done
ls "$1"
