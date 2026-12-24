#!/bin/bash
# The show of the folder demo, for the workflow "demo":
#   tools/demo.sh watch    goes through all of it without a window, in both languages: pictures and words go to demo-report/
#   tools/demo.sh report   puts what all jobs have found (folder got/) together and writes it to the branch demo-report, see ci.sh
cd "$(dirname "$0")/.." || exit 1
rm -rf demo-report && mkdir -p demo-report/english
t0=$(date +%s)
row() { printf '%s %-12s %4d s  %s\n' "$1" "$2" $(($(date +%s) - t0)) "$3" >> demo-report/watch.sum; }
short() { grep -E '^length|ticks took|^MISSED|^panic' "$1" | head -6 | tr '\n' ' '; }

watch() {
  local first zh="ok  " en="ok  "
  [ -f go.sum ] || go mod tidy
  go build -o /tmp/studio ./cmd/studio > demo-report/build.txt 2>&1 || { row FAIL build; return; }
  /tmp/studio show demo-report > demo-report/show.txt 2>&1 &
  first=$!
  /tmp/studio show demo-report/english english > demo-report/english/show.txt 2>&1 || en=FAIL
  wait $first || zh=FAIL
  row "$zh" show "$(short demo-report/show.txt)"
  row "$en" english "$(short demo-report/english/show.txt)"
}

report() {
  cp -r got/. demo-report/
  cat demo-report/*.sum > demo-report/summary.txt; rm -f demo-report/*.sum
  bash tools/publish_report.sh demo-report demo-report
}

"$1"
cat demo-report/*.sum demo-report/summary.txt 2> /dev/null
! grep -qs FAIL demo-report/*.sum demo-report/summary.txt
