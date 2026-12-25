#!/bin/bash
# Everything the workflow "check" does. Meant for GitHub Actions; every step writes a log to report/, a failure does not stop the others.
# Steps that do not need each other run side by side; the measurements run alone at the end.
cd "$(dirname "$0")/.." || exit 1
rm -rf report && mkdir -p report/sheets report/shots report/music /tmp/steps
n=0
step() {
  local at name=$1 t0 r; shift; at=$(printf %02d $n); t0=$(date +%s%N)
  if "$@" > "report/$name.log" 2>&1; then r="ok  "; else r=FAIL; fi
  printf '%s %-8s %6d ms\n' "$r" "$name" $((($(date +%s%N) - t0) / 1000000)) > "/tmp/steps/$at"
  [ "$r" != FAIL ]
}
also() { n=$((n + 1)); step "$@" & }
then_() { n=$((n + 1)); step "$@"; }
mod() { go mod tidy && mkdir -p report/mod && cp go.mod go.sum report/mod/; }
# what passing tests have to tell goes into told.log; test.log has only what went wrong
tests() {
  local r=0
  go test -v ./internal/... > /tmp/tests 2>&1 || r=1
  awk '/^=== RUN/{b="";next} /^=== /{next} /^--- PASS/{printf "%s\n%s", $0, b > "report/told.log"; b="";next} /^--- /{print; printf "%s", b; b="";next} /^    /{b=b $0 "\n";next} {print} END{printf "%s", b}' /tmp/tests
  return $r
}
# every tune once round: a picture of its notes, and what can be measured
tunes() { go build -o /tmp/jukebox ./cmd/jukebox && /tmp/jukebox /tmp/tunes && cp /tmp/tunes/*.png report/music/ && /tmp/jukebox /tmp/tunes -sounds; }
art() { python3 art/build.py report/sheets && python3 art/icon.py; }

also font python3 art/font.py
also art art
also mod mod
wait
mkdir -p report/assets && cp -r assets/gfx assets/font assets/icon report/assets/
if then_ build go build -gcflags='github.com/Chaosnap/...=-e' -o /tmp/studio ./cmd/studio; then
  also window env GOOS=windows CGO_ENABLED=0 go vet ./cmd/clawd ./desk ./demo
  also vet go vet ./internal/... ./assets ./cmd/studio
  also test tests
  also sheets /tmp/studio sheets report/sheets
  for a in land title light places farm menus work shops moves lens alone water doors folk story chance feasts games; do also "$a" /tmp/studio shots report/shots "$a"; done
  # large things are only made when somebody asks for them in the message of the commit:
  # "film": the moving pictures of the read-me; "everything": all that can be done, and all that he thinks of when he is alone; "english": pages, shops and talk in English
  asked=$(git log -1 --format=%s)
  if [[ $asked == *film* ]]; then mkdir -p report/films; also films /tmp/studio films report/films; fi
  if [[ $asked == *english* ]]; then mkdir -p report/english; for a in menus shops story; do also "en_$a" /tmp/studio shots report/english "$a" english; done; fi
  if [[ $asked == *everything* ]]; then mkdir -p report/all; for a in uses ideas; do also "$a" /tmp/studio shots report/all "$a"; done; fi
  also play /tmp/studio play
  mkdir -p report/saves; also saves /tmp/studio saves report/saves
  also music tunes
  wait
  then_ bench go test -run XXX -bench . -benchtime 60x ./internal/game
  grep -E '^Benchmark' report/bench.log | awk '{printf "     %-22s %6.2f ms\n", $1, $3/1e6}' > /tmp/steps/98
  go test -run XXX -bench 'Living|Plaza|Lake' -benchtime 60x -cpuprofile /tmp/cpu.prof -o /tmp/game.test ./internal/game > /dev/null 2>&1 && go tool pprof -top -nodecount=40 /tmp/game.test /tmp/cpu.prof > report/profile.txt 2>&1
fi
cat /tmp/steps/* > report/summary.txt
cat report/summary.txt
