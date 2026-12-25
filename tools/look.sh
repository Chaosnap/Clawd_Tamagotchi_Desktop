#!/bin/bash
# A quick look: builds the core and takes some albums of pictures, nothing else. The workflow "look" runs it when the subject of a commit
# ends with "(look title)", "(look title games)"...; the names are those in cmd/studio/shots.go. "test:Name" runs tests by that name,
# "bench:Name" measures. Fetch the result with tools/ci.sh look. Meant for GitHub Actions.
cd "$(dirname "$0")/.." || exit 1
rm -rf look && mkdir look
asked=$(git log -1 --format=%s | sed -n 's/.*(look \(.*\))$/\1/p')
say() { echo "$*" >> look/summary.txt; }
say "asked for: $asked"
if go build -gcflags='github.com/Chaosnap/...=-e' -o /tmp/studio ./cmd/studio > look/build.log 2>&1; then say "ok   build"; else say "FAIL build"; cat look/build.log; exit; fi
if go vet ./internal/... ./cmd/studio > look/vet.log 2>&1; then say "ok   vet"; else say "FAIL vet"; fi
for a in $asked; do
  case $a in
    test:*) go test -v -run "${a#*:}" ./internal/... > look/one.log 2>&1; r=$?; { echo "==== $a"; grep '_test.go:' look/one.log | head -80; } >> look/told.log; [ $r = 0 ] || { echo "==== $a"; grep -v 'no tests to run' look/one.log | head -60; } >> look/test.log ;;
    bench:*) go test -run XXX -bench "${a#*:}" -benchtime 100x ./internal/game > look/one.log 2>&1; r=$?; grep '^Bench' look/one.log >> look/summary.txt; [ $r = 0 ] || head -40 look/one.log >> look/test.log ;;
    *) /tmp/studio shots look "$a" > "look/$a.log" 2>&1; r=$? ;;
  esac
  if [ $r = 0 ]; then say "ok   $a"; else say "FAIL $a"; fi
done
rm -f look/one.log
cat look/summary.txt
