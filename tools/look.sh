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
    test:*) go test -v -run "${a#*:}" ./internal/... > look/test.log 2>&1; r=$? ;;
    bench:*) go test -run XXX -bench "${a#*:}" -benchtime 100x ./internal/game > look/bench.log 2>&1; r=$?; grep '^Bench' look/bench.log >> look/summary.txt ;;
    *) /tmp/studio shots look "$a" > "look/$a.log" 2>&1; r=$? ;;
  esac
  if [ $r = 0 ]; then say "ok   $a"; else say "FAIL $a"; fi
done
cat look/summary.txt
