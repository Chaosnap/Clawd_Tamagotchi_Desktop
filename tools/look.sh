#!/bin/bash
# A quick look: builds the core and takes some albums of pictures, nothing else. The workflow "look" runs it when the subject of a commit
# ends with "(look title)", "(look title games)"...; the names are those in cmd/studio/shots.go. "test:Name" runs tests by that name,
# "bench:Name" measures, "film:title" takes a moving picture of the read-me. Fetch the result with tools/ci.sh look. Meant for GitHub Actions.
cd "$(dirname "$0")/.." || exit 1
rm -rf look /tmp/look && mkdir look /tmp/look
asked=$(git log -1 --format=%s | sed -n 's/.*(look \(.*\))$/\1/p')
echo "asked for: $asked" > look/summary.txt
if go build -gcflags='github.com/Chaosnap/...=-e' -o /tmp/studio ./cmd/studio > look/build.log 2>&1; then echo "ok   build"; else echo "FAIL build"; fi >> look/summary.txt
grep -q "FAIL build" look/summary.txt && { cat look/build.log; exit; }

# one thing that is asked for: its line for the summary (.sum), what tests have to tell (.told) and what went wrong (.bad)
one() {
  local at=/tmp/look/$1 a=$2 r=0
  case $a in
    vet) go vet ./internal/... ./cmd/studio > look/vet.log 2>&1 || r=1 ;;
    test:*) go test -v -run "${a#*:}" ./internal/... > "$at.log" 2>&1 || r=1
      { echo "==== $a"; grep '_test.go:' "$at.log" | head -80; } > "$at.told"
      [ $r = 0 ] || { echo "==== $a"; grep -v 'no tests to run' "$at.log" | head -60; } > "$at.bad" ;;
    bench:*) go test -run XXX -bench "${a#*:}" -benchtime 100x ./internal/game > "$at.log" 2>&1 || r=1
      grep '^Bench' "$at.log" > "$at.sum"
      [ $r = 0 ] || head -40 "$at.log" > "$at.bad" ;;
    film:*) /tmp/studio films look "${a#*:}" > "$at.log" 2>&1 || r=1
      sed 's/^/     /' "$at.log" | head -20 > "$at.sum" ;;
    *) /tmp/studio shots look "$a" > "look/$a.log" 2>&1 || r=1 ;;
  esac
  if [ $r = 0 ]; then echo "ok   $a"; else echo "FAIL $a"; fi >> "$at.sum"
}
n=0
also() { n=$((n + 1)); one "$(printf %02d $n)" "$1" & }
also vet
for a in $asked; do case $a in bench:*) ;; *) also "$a" ;; esac; done
wait
for a in $asked; do case $a in bench:*) also "$a"; wait ;; esac; done # what is measured runs alone
cat /tmp/look/*.sum >> look/summary.txt
cat /tmp/look/*.told > look/told.log 2> /dev/null
cat /tmp/look/*.bad > look/test.log 2> /dev/null
cat look/summary.txt
