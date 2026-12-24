#!/bin/bash
# Builds one package into dist/ and opens the program once in a real window. Meant for GitHub Actions:
#   tools/package.sh mac|windows|linux-x64|linux-arm64
cd "$(dirname "$0")/.." || exit 1
what=$1 version=$(cat VERSION) name="Clawd Tamagotchi"
mkdir -p dist log build
[ -f go.sum ] || go mod tidy
flags="-s -w -X github.com/Chaosnap/Clawd_Tamagotchi_Desktop/internal/game.Version=$version"

# look: open the window, wait a little, keep a picture
look() {
  local out="$PWD/log/$what-$1.png"; shift # whole paths: a program inside an .app starts somewhere else
  "$@" -shot "$out" -ticks 300 -dir "$PWD/build/home" > log/look.txt 2>&1 &
  local pid=$!
  for _ in $(seq 1 60); do kill -0 $pid 2>/dev/null || break; sleep 1; done
  kill $pid 2>/dev/null && echo "the window did not close by itself"
  sort log/look.txt | sed 's/^[-0-9: .]* clawd\[[0-9:]*\] //' | uniq -c | sort -rn | head -20; rm -f log/look.txt
  [ -s "$out" ] && echo "window seen" || echo "no picture of the window"
}

# listen (Linux): a sound server without a loudspeaker, and what arrives there
listen() {
  pulseaudio --start --exit-idle-time=-1 || return
  for _ in 1 2 3 4 5 6 7 8; do pactl info > /dev/null 2>&1 && break; sleep .5; done
  pactl info | grep -E "Server Name|Default Sink"
  timeout 60 parec --raw --format=s16le --rate=48000 --channels=2 --latency-msec=50 -d @DEFAULT_MONITOR@ > build/heard.raw 2> /dev/null &
}

heard() {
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
    look window "build/mac/$name/$name.app/Contents/MacOS/clawd"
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
    look window "build/amd64/$name/$name.exe"
    ;;
  linux-*)
    d=build/clawd-tamagotchi; mkdir -p $d
    CGO_ENABLED=1 go build -trimpath -ldflags "$flags" -o $d/clawd ./cmd/clawd
    cp -r build/licenses NOTICE.md LICENSE-ASSETS.md tools/pack/clawd-tamagotchi.desktop tools/pack/install.sh $d/
    cp assets/icon/icon256.png $d/clawd-tamagotchi.png && cp tools/pack/README-linux.txt $d/README.txt
    tar -C build -czf "dist/Clawd_Tamagotchi_${what/-/_}.tar.gz" clawd-tamagotchi
    set +e; listen; look window xvfb-run -a -s "-screen 0 1600x1000x24" $d/clawd; heard
    ;;
  esac
  ls -la dist
}

t0=$(date +%s)
(pack) > "log/$what.txt" 2>&1 # not inside an "if": there "set -e" would do nothing
[ $? = 0 ] && r="ok  " || r=FAIL
ls dist/* > /dev/null 2>&1 || r=FAIL
printf '%s %-12s %4d s  %s\n' "$r" "$what" $(($(date +%s) - t0)) "$(grep -E 'window seen|no picture|did not close|ticks and|sound:' "log/$what.txt" | tr '\n' ' ')" > "log/$what.sum"
cat "log/$what.txt" "log/$what.sum"
[ "$r" != FAIL ]
