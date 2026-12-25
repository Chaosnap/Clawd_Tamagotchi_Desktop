#!/bin/bash
# Everything the workflow "check" does. Meant for GitHub Actions, where the parts run at the same time, each on a machine of its own:
#   tools/check.sh tests | pictures | games | sound   writes its logs, pictures and times to report/
#   tools/check.sh report                             puts together what the parts have found (they lie in got/)
# Every step writes a log, a failure does not stop the others. Steps that do not need each other run side by side; what is measured runs alone.
cd "$(dirname "$0")/.." || exit 1
part=$1 n=0 began=$(date +%s)
rm -rf report /tmp/steps && mkdir -p report /tmp/steps

if [ "$part" = report ]; then
  for p in tests pictures games sound; do
    cp -r "got/check-$p/." report/ 2> /dev/null
    if [ -s "report/$p.sum" ]; then cat "report/$p.sum"; else echo "FAIL $p has not come to its end"; fi >> report/summary.txt
  done
  rm -f report/*.sum; cat report/summary.txt; exit
fi

step() {
  local at name=$1 t0 r; shift; at=$(printf %02d $n); t0=$(date +%s%N)
  if "$@" > "report/$name.log" 2>&1; then r="ok  "; else r=FAIL; fi
  printf '%s %-8s %6d ms\n' "$r" "$name" $((($(date +%s%N) - t0) / 1000000)) > "/tmp/steps/$at"
  [ "$r" != FAIL ]
}
also() { n=$((n + 1)); step "$@" & }
then_() { n=$((n + 1)); step "$@"; }
mod() { go mod tidy && mkdir -p report/mod && cp go.mod go.sum report/mod/; }
art() { python3 art/font.py && python3 art/build.py "$@" && python3 art/icon.py; }
# What every part needs: the art, drawn anew from its sources, and the core of the game
ground() {
  also art art "$@"
  also mod mod
  wait
  then_ build go build -gcflags='github.com/Chaosnap/...=-e' -o /tmp/studio ./cmd/studio
}

# The tests of the game share its colours and its language, so one program can only run them one after the other. Four programs run at the
# same time: the long tests have one each, the others go twelve by twelve. What passing tests have to tell goes into told.log; test.log has
# only what went wrong.
long="Show Alone Ideas Title Revels ChanceComes LensReach Chances"
tests() {
  local r=0 t
  rm -rf /tmp/tests && mkdir /tmp/tests
  go test -v $(go list ./internal/... | grep -v '/internal/game$') > /tmp/tests/others 2>&1 &
  go test -c -o /tmp/game.test ./internal/game && (cd internal/game && /tmp/game.test -test.list '^Test') > /tmp/names || return 1
  for t in $long; do grep -x "Test$t" /tmp/names; done > /tmp/turns
  grep -vxE "Test(${long// /|})" /tmp/names | paste -d'|' - - - - - - - - - - - - | sed 's/|*$//' >> /tmp/turns
  xargs -P 4 -I{} sh -c 'cd internal/game && /tmp/game.test -test.v -test.timeout 10m -test.run "^({})\$" > /tmp/tests/game.$$ 2>&1' < /tmp/turns || r=1
  wait $! || r=1
  awk '/^=== RUN/{b="";next} /^=== /{next} /^PASS$/{next} /^--- PASS/{printf "%s\n%s", $0, b > "report/told.log"; b="";next} /^--- /{print; printf "%s", b; b="";next} /^    /{b=b $0 "\n";next} {print} END{printf "%s", b}' /tmp/tests/*
  t=$(cat /tmp/tests/game.* | grep -c '^=== RUN  *[A-Za-z0-9_]*$')
  [ "$t" = "$(wc -l < /tmp/names)" ] || { echo "$t tests of the game were run, there are $(wc -l < /tmp/names)"; r=1; }
  return $r
}

# every tune once round: a picture of its notes, and what can be measured
tunes() { mkdir -p report/music && go build -o /tmp/jukebox ./cmd/jukebox && /tmp/jukebox /tmp/tunes && cp /tmp/tunes/*.png report/music/ && /tmp/jukebox /tmp/tunes -sounds; }
albums() { local a; mkdir -p report/shots; for a in "$@"; do also "$a" /tmp/studio shots report/shots "$a"; done; }
asked=$(git log -1 --format=%s)

case $part in
tests)
  if ground; then
    also vet go vet ./internal/... ./assets ./cmd/studio
    also test tests
  fi ;;
pictures)
  mkdir -p report/sheets report/assets
  if ground report/sheets; then
    cp -r assets/gfx assets/font assets/icon report/assets/
    also window env GOOS=windows CGO_ENABLED=0 go vet ./cmd/clawd ./desk ./demo
    also sheets /tmp/studio sheets report/sheets
    albums land title light places farm work moves lens alone water doors
  fi ;;
games)
  if ground; then
    albums menus shops folk story chance feasts games
    # large things are only made when somebody asks for them in the message of the commit:
    # "film": the moving pictures of the read-me; "everything": all that can be done, and all that he thinks of when he is alone; "english": pages, shops and talk in English
    if [[ $asked == *film* ]]; then mkdir -p report/films; also films /tmp/studio films report/films; fi
    if [[ $asked == *english* ]]; then mkdir -p report/english; for a in menus shops story; do also "en_$a" /tmp/studio shots report/english "$a" english; done; fi
    if [[ $asked == *everything* ]]; then mkdir -p report/all; for a in uses ideas; do also "$a" /tmp/studio shots report/all "$a"; done; fi
  fi ;;
sound)
  if ground; then
    also play /tmp/studio play
    mkdir -p report/saves; also saves /tmp/studio saves report/saves
    also music tunes
    wait
    then_ bench go test -run XXX -bench . -benchtime 60x ./internal/game
    grep -E '^Benchmark' report/bench.log | awk '{printf "     %-22s %6.2f ms\n", $1, $3/1e6}' > /tmp/steps/98
    go test -run XXX -bench 'Living|Plaza|Lake' -benchtime 60x -cpuprofile /tmp/cpu.prof -o /tmp/game.test ./internal/game > /dev/null 2>&1 && go tool pprof -top -nodecount=40 /tmp/game.test /tmp/cpu.prof > report/profile.txt 2>&1
  fi ;;
*) echo "tools/check.sh tests | pictures | games | sound | report"; exit 1 ;;
esac
wait
{ echo "---- $part, $(($(date +%s) - began)) s"; cat /tmp/steps/*; } > "report/$part.sum"
cat "report/$part.sum"
