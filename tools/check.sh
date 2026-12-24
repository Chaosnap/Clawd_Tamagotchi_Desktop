#!/bin/bash
# Everything the workflow "check" does. Meant for GitHub Actions; every step writes a log to report/, a failure does not stop the others.
cd "$(dirname "$0")/.." || exit 1
rm -rf report && mkdir -p report/sheets report/shots report/music
: > report/summary.txt
step() {
  local name=$1 t0 r; shift; t0=$(date +%s%N)
  if "$@" > "report/$name.log" 2>&1; then r="ok  "; else r=FAIL; fi
  printf '%s %-8s %6d ms\n' "$r" "$name" $((($(date +%s%N) - t0) / 1000000)) >> report/summary.txt
  [ "$r" != FAIL ]
}
step font python3 art/font.py
step art python3 art/build.py report/sheets
mkdir -p report/assets && cp -r assets/gfx assets/font report/assets/
if [ -d cmd/studio ]; then
  if step build go build -gcflags='github.com/Chaosnap/...=-e' -o /tmp/studio ./cmd/studio; then
    step vet go vet ./internal/... ./assets ./cmd/studio
    step test go test ./internal/...
    step bench go test -run XXX -bench . -benchtime 60x ./internal/game && grep -E '^Benchmark' report/bench.log | awk '{printf "     %-22s %6.2f ms\n", $1, $3/1e6}' >> report/summary.txt
    go test -run XXX -bench 'Living|Plaza|Lake' -benchtime 100x -cpuprofile /tmp/cpu.prof -o /tmp/game.test ./internal/game > /dev/null 2>&1 && go tool pprof -top -nodecount=40 /tmp/game.test /tmp/cpu.prof > report/profile.txt 2>&1
    step sheets /tmp/studio sheets report/sheets
    step shots /tmp/studio shots report/shots
    step play /tmp/studio play
    step music /tmp/studio music report/music
  fi
fi
cat report/summary.txt
