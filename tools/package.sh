#!/bin/bash
# Builds one package into dist/ and goes through the program in a real window. Meant for GitHub Actions:
#   tools/package.sh mac|windows|linux-x64|linux-arm64
#   tools/package.sh wine     no package: the program for Windows on Linux, to hear it (the Windows of the cloud has no sound card)
cd "$(dirname "$0")/.." || exit 1
what=$1 version=$(cat VERSION) name="Clawd Tamagotchi"
mkdir -p dist log build
[ -f go.sum ] || go mod tidy
flags="-s -w -X github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game.Version=$version"

# home: from now on the programs find an empty home, with a space and Chinese letters in its name as many have
home() {
  export HOME="$PWD/build/小克 home"; mkdir -p "$HOME"; unset XDG_CONFIG_HOME
  [ "$what" = windows ] && APPDATA=$(cygpath -w "$HOME") && export APPDATA
}

# tour: the program goes through itself like somebody who has just got it, and once more to find the world again (cmd/clawd/tour.go)
tour() {
  local n pid left found
  for n in 1 2; do
    "$@" -tour "$PWD/log/$what" > log/tour.txt 2>&1 & # whole paths: a program inside an .app starts somewhere else
    pid=$!
    for _ in $(seq 1 120); do kill -0 $pid 2>/dev/null || break; sleep 1; done
    kill $pid 2>/dev/null && echo "PROBLEM the window did not close by itself"
    sed -E 's/^[-0-9: .]+ clawd\[[0-9:]*\] //' log/tour.txt | awk '{ if (!n[$0]++) l[++k] = $0 } END { for (i = 1; i <= k; i++) print l[i] (n[l[i]] > 1 ? "   (" n[l[i]] " times)" : "") }' | head -40
    grep -q '^sound:' log/tour.txt || echo "PROBLEM tour $n did not come to its end"
    [ $n = 1 ] && left=$(sed -n 's/^left  *//p' log/tour.txt) || found=$(sed -n 's/^found  *//p' log/tour.txt)
  done
  [ -n "$left" ] && [ "$left" = "$found" ] || echo "PROBLEM another world came back"
  rm -f log/tour.txt
}

# listen (Linux): a sound server without a loudspeaker, and what arrives there
listen() {
  pulseaudio --start --exit-idle-time=-1 || return
  for _ in 1 2 3 4 5 6 7 8; do pactl info > /dev/null 2>&1 && break; sleep .5; done
  pactl info | grep -E "Server Name|Default Sink"
  parec --raw --format=s16le --rate=48000 --channels=2 --latency-msec=50 -d @DEFAULT_MONITOR@ > build/heard.raw 2> /dev/null &
  listener=$!
}

heard() {
  kill "$listener"
  python3 -c "
import array
b = open('build/heard.raw', 'rb').read(); a = array.array('h', b[:len(b) // 4 * 4])
p = [max(map(abs, a[i:i + 9600])) for i in range(0, len(a), 9600)]
print('sound: %.1f s arrived at the system, loudest %.2f' % (sum(v > 30 for v in p) / 10, max(p, default=0) / 32768))"
}

pack() {
  set -e
  bash tools/licenses.sh build/licenses
  case $what in
  mac)
    export MACOSX_DEPLOYMENT_TARGET=11.0 CGO_ENABLED=1
    GOARCH=arm64 go build -trimpath -ldflags "$flags" -o build/clawd-arm64 ./cmd/clawd &
    a=$!
    GOARCH=amd64 go build -trimpath -ldflags "$flags" -o build/clawd-amd64 ./cmd/clawd
    wait $a
    app="build/$name.app"
    mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" build/icon.iconset
    lipo -create -output "$app/Contents/MacOS/clawd" build/clawd-arm64 build/clawd-amd64
    for s in 16 32 128 256 512; do
      cp "assets/icon/mac$s.png" "build/icon.iconset/icon_${s}x$s.png"
      cp "assets/icon/mac$((s * 2)).png" "build/icon.iconset/icon_${s}x$s@2x.png"
    done
    iconutil -c icns -o "$app/Contents/Resources/icon.icns" build/icon.iconset
    sed "s/VERSION/$version/g" tools/pack/Info.plist > "$app/Contents/Info.plist"
    cp -r build/licenses "$app/Contents/Resources/licenses"
    cp NOTICE.md LICENSE-ASSETS.md "$app/Contents/Resources/"
    codesign --force --deep -s - "$app"
    codesign --verify --verbose "$app"
    lipo -info "$app/Contents/MacOS/clawd"
    mkdir -p "build/mac/$name"
    mv "$app" "build/mac/$name/" && cp tools/pack/README-mac.txt "build/mac/$name/先看我 READ ME.txt"
    ditto -c -k --keepParent "build/mac/$name" dist/Clawd_Tamagotchi_mac.zip
    set +e; system_profiler SPAudioDataType | grep -v '^$' | head -20
    home; tour "build/mac/$name/$name.app/Contents/MacOS/clawd"
    ;;
  windows)
    (cd cmd/clawd && go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64,arm64 --icon ../../assets/icon/icon.ico --manifest gui --file-version "$version.0" --product-version "$version.0" --product-name "$name" --file-description "$name" --original-filename "$name.exe" --copyright "Unofficial fan work. Clawd belongs to Anthropic. Art and sound (c) 2026 Chaosnap")
    for a in amd64 arm64; do
      d=build/$a/$name; mkdir -p "$d"
      GOOS=windows GOARCH=$a CGO_ENABLED=0 go build -trimpath -ldflags "$flags -H=windowsgui" -o "$d/$name.exe" ./cmd/clawd
      cp -r build/licenses NOTICE.md LICENSE-ASSETS.md "$d/" && cp tools/pack/README-windows.txt "$d/先看我 READ ME.txt"
      (cd build/$a && 7z a -bso0 -tzip "../../dist/Clawd_Tamagotchi_windows_$([ $a = amd64 ] && echo x64 || echo arm64).zip" "$name")
    done
    set +e; powershell -NoProfile -Command "Get-Service Audiosrv | Format-List Name,Status; Get-CimInstance Win32_SoundDevice | Format-List Name,Status" | grep -v '^\s*$'
    home; tour "build/amd64/$name/$name.exe"
    ;;
  linux-*)
    d=build/clawd-tamagotchi; mkdir -p $d
    CGO_ENABLED=1 go build -trimpath -ldflags "$flags" -o $d/clawd ./cmd/clawd
    cp -r build/licenses NOTICE.md LICENSE-ASSETS.md tools/pack/clawd-tamagotchi.desktop tools/pack/install.sh $d/
    cp assets/icon/icon256.png $d/clawd-tamagotchi.png && cp tools/pack/README-linux.txt $d/README.txt
    tar -C build -czf "dist/Clawd_Tamagotchi_${what/-/_}.tar.gz" clawd-tamagotchi
    set +e; home; listen
    tour xvfb-run -a -s "-screen 0 1600x1000x24" bash -c 'openbox > /dev/null 2>&1 & sleep 1; "$0" "$@"' $d/clawd
    heard
    bin="$HOME/.local/bin/clawd-tamagotchi"
    bash $d/install.sh && [ -x "$bin" ] && grep ^Exec "$HOME/.local/share/applications/clawd-tamagotchi.desktop" && bash $d/install.sh remove && [ ! -e "$bin" ] || echo "PROBLEM install.sh"
    ;;
  wine)
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$flags -H=windowsgui" -o dist/clawd.exe ./cmd/clawd
    set +e; home; listen
    export WINEDEBUG=-all WINEDLLOVERRIDES="mscoree,mshtml=" EBITENGINE_GRAPHICS_LIBRARY=opengl
    wine --version; xvfb-run -a wineboot -i > /dev/null 2>&1
    tour xvfb-run -a -s "-screen 0 1600x1000x24" bash -c 'openbox > /dev/null 2>&1 & sleep 1; wine "$0" "$@"' dist/clawd.exe
    heard
    ;;
  esac
  ls -la dist
}

t0=$(date +%s)
(pack) > "log/$what.txt" 2>&1 # not inside an "if": there "set -e" would do nothing
[ $? = 0 ] && r="ok  " || r=FAIL
ls dist/* > /dev/null 2>&1 || r=FAIL
grep -q '^PROBLEM' "log/$what.txt" && r=FAIL
printf '%s %-12s %4d s  %s\n' "$r" "$what" $(($(date +%s) - t0)) "$(grep -E '^PROBLEM|sound:' "log/$what.txt" | tr '\n' ' ')" > "log/$what.sum"
cat "log/$what.txt" "log/$what.sum"
[ "$r" != FAIL ]
