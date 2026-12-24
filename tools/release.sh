#!/bin/bash
# After all packages were built: writes the report (branch build-report, see ci.sh) and renews the releases. Meant for GitHub Actions.
cd "$(dirname "$0")/.." || exit 1
mkdir -p got/log got/dist build-report
cat got/log/*.sum > build-report/summary.txt 2>/dev/null
cp got/log/*.txt got/log/*.png build-report/ 2>/dev/null
ls -la got/dist | awk 'NR>1 && /Clawd/ {printf "     %-44s %6.1f MB\n", $NF, $5/1048576}' >> build-report/summary.txt
version=$(cat VERSION)
complete() { [ "$(gh release view "$1" --json assets --jq '.assets | length')" = 6 ] && echo "release $1 $2" || echo "FAIL: release $1 is not complete"; }
files=$(ls got/dist/* 2>/dev/null | wc -l)
if [ "$files" -eq 5 ]; then
  (cd got/dist && sha256sum -- * > SHA256.txt)
  notes=$(mktemp) final=$(mktemp)
  sed -e "s/VERSION/$version/g" -e "s/COMMIT/${GITHUB_SHA:0:7}/g" tools/pack/nightly.md > "$notes"
  sed -e "s/VERSION/$version/g" -e "s/COMMIT/$GITHUB_SHA/g" tools/pack/release.md > "$final"
  {
    git tag -f nightly "$GITHUB_SHA" && git push -qf "https://x-access-token:$TOKEN@github.com/$GITHUB_REPOSITORY" refs/tags/nightly
    if gh release view nightly > /dev/null 2>&1; then
      gh release edit nightly --prerelease --title "预览版 Preview $version (${GITHUB_SHA:0:7})" --notes-file "$notes"
      gh release upload nightly got/dist/* --clobber
    else
      gh release create nightly got/dist/* --prerelease --verify-tag --title "预览版 Preview $version (${GITHUB_SHA:0:7})" --notes-file "$notes"
    fi && complete nightly renewed || echo "FAIL: release nightly"
    case $version in 0.*) ;; *) # a real release: once, if nothing is wrong with any package, and after the tests of the same commit
      if grep -q FAIL build-report/summary.txt || gh release view "v$version" > /dev/null 2>&1; then :
      elif ! bash tools/ci.sh "$GITHUB_SHA" | head -1 | grep ' ok$'; then echo "FAIL: release v$version is not made, the check of this commit is not green"
      else gh release create "v$version" got/dist/* --latest --target "$GITHUB_SHA" --title "Clawd Tamagotchi $version" --notes-file "$final" && complete "v$version" made || echo "FAIL: release v$version"; fi ;;
    esac
  } > build-report/release.txt 2>&1
  grep -E '^(release|FAIL)' build-report/release.txt | sed 's/^release/ok   release/' >> build-report/summary.txt
else
  echo "FAIL release: $files of 5 packages" >> build-report/summary.txt
fi
cat build-report/summary.txt
bash tools/publish_report.sh build-report build-report
! grep -q FAIL build-report/summary.txt
