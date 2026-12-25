#!/bin/bash
# The finished video of the show of the folder demo, for the workflow "movie": 1920 x 1080, 60 pictures a second, with sound and words.
#   tools/movie.sh [english] [sound]
# It is played without a window, every picture goes straight into the video, three times as large and without a blur. The video goes to
# movie/, what is to be known about it to movie-report/ (see ci.sh). With "sound" nothing is painted: the newest finished video keeps its
# pictures and only its sound is mixed anew, which takes one minute instead of twelve.
set -o pipefail
cd "$(dirname "$0")/.." || exit 1
rep=$PWD/movie-report; reel=$(mktemp -d)
rm -rf movie "$rep"; mkdir -p movie "$rep"
english='' only=''
for a in "$@"; do case $a in english) english=$a ;; sound) only=$a ;; esac; done
name=Clawd_Tamagotchi_$(cat VERSION)_demo_1080p60${english:+_en}.mp4 video=$reel/video.mp4
t0=$(date +%s)
row() { printf '%s %-10s %4d s  %s\n' "$1" "$2" $(($(date +%s) - t0)) "$3" >> "$rep/summary.txt"; [ "$1" != FAIL ]; }
ff() { ffmpeg -hide_banner -nostdin -nostats "$@"; }
sound=(-f f32le -ar 48000 -ac 2 -i "$reel/sound.f32")

paint() {
  [ -f go.sum ] || go mod tidy
  go build -o /tmp/studio ./cmd/studio > "$rep/build.txt" 2>&1 && row "ok  " build || { row FAIL build; exit 1; }

  # the picture: enlarged by whole pixels, then to the colours of television, with all care for the edges
  /tmp/studio movie "$reel" $english 2> "$rep/studio.txt" |
    ffmpeg -hide_banner -nostats -loglevel warning -f rawvideo -pixel_format rgb0 -video_size 640x360 -framerate 60 -i - \
      -vf "scale=1920:1080:flags=neighbor,format=gbrp,scale=out_color_matrix=bt709:out_range=tv:flags=bicubic+accurate_rnd+full_chroma_inp,format=yuv420p" \
      -c:v libx264 -profile:v high -preset medium -crf 17 -x264-params "deblock=-1,-1:aq-mode=3:keyint=120" \
      -colorspace bt709 -color_primaries bt709 -color_trc bt709 -color_range tv "$video" 2> "$rep/video.txt" &&
    row "ok  " picture "$(grep -v MISSED "$rep/studio.txt" | tr '\n' ' ')" || { row FAIL picture "$(cat "$rep/studio.txt" "$rep/video.txt" | tail -n 6 | tr '\n' ' ')"; exit 1; }
  cp "$reel"/*.txt "$rep/"
  ! grep MISSED "$rep/studio.txt" >> "$rep/summary.txt" || row FAIL show "something did not happen that should have"
}

# picture and sound of the newest video that was painted, and what the last report knows about it. If the last one had only its sound done anew,
# its report names the painted one: the sound is always made from that, never from one that was squeezed before
again() {
  local id old=$reel/old
  git fetch -q --depth 1 origin movie-report && git archive FETCH_HEAD | tar -x -C "$rep" || { rm -f "$rep/summary.txt"; row FAIL old "no report"; exit 1; }
  id=$(sed -n 's/.*the pictures of the video //p' "$rep/summary.txt"); rm "$rep/summary.txt"
  [ -n "$id" ] || id=$(gh api "repos/$GITHUB_REPOSITORY/actions/artifacts?name=$name&per_page=50" --jq '[.artifacts[] | select(.expired | not)] | max_by(.created_at) | .id')
  gh api "repos/$GITHUB_REPOSITORY/actions/artifacts/$id/zip" > "$old" || { row FAIL old "no finished video $name"; exit 1; }
  if unzip -tq "$old" > /dev/null 2>&1; then unzip -p "$old" > "$video"; else mv "$old" "$video"; fi
  ff -loglevel error -i "$video" -map 0:a -f f32le -ar 48000 -ac 2 "$reel/sound.f32" 2> "$rep/video.txt" &&
    row "ok  " old "the pictures of the video $id" || { row FAIL old "$(tail -n 3 "$rep/video.txt" | tr '\n' ' ')"; exit 1; }
}

if [ -n "$only" ]; then again; else paint; fi

# the sound: as loud as other videos are, -16 LUFS. The blows of a few effects (a door, the pickaxe, thunder), six seconds in all, stand far above
# the music and would keep the whole of it down. A limiter that hears them coming lowers those and nothing else; it works on four times as many
# samples, so that no peak hides between two of them, and stops at -2.5 dB, because AAC adds up to one more
measured() { awk '/ I:/ {i = $2} / Peak:/ {p = $2} END {print i, p}' "$1"; }
mix() { echo "volume=${gain}dB,aresample=192000,alimiter=limit=0.75:attack=5:release=80:asc=1:level=0:latency=1,aresample=48000"; }
ff "${sound[@]}" -af ebur128=peak=true:framelog=quiet -f null - 2> "$rep/loud.txt"
read -r loud peak < <(measured "$rep/loud.txt")
gain=0 now=$loud
for _ in 1 2; do
  gain=$(awk -v g="$gain" -v i="$now" 'BEGIN {printf "%.1f", g - 16 - i}')
  ff "${sound[@]}" -af "$(mix),ebur128=peak=true:framelog=quiet" -f null - 2> "$rep/louder.txt"
  read -r now top < <(measured "$rep/louder.txt")
done
row "ok  " sound "$loud LUFS, loudest $peak dB; made louder by $gain dB: $now LUFS, loudest $top dB"

ff -loglevel warning -i "$video" "${sound[@]}" -map 0:v -map 1:a -c:v copy -af "$(mix)" -c:a aac -b:a 320k -movflags +faststart \
  -metadata title="Clawd Tamagotchi" "movie/$name" 2> "$rep/together.txt" && row "ok  " together "$name, $(du -m "movie/$name" | cut -f1) MB" || { row FAIL together; exit 1; }

# is it what it should be? It is read again from the beginning to the end
v=movie/$name
ffprobe -v error -count_packets -show_entries stream=codec_name,profile,width,height,pix_fmt,color_space,r_frame_rate,nb_read_packets,duration,sample_rate,channels,bit_rate -of compact "$v" > "$rep/probe.txt" 2>&1
ticks=$(sed -n 's/^ticks //p' "$rep/studio.txt")
grep -q "nb_read_packets=$ticks" "$rep/probe.txt" && row "ok  " length "$ticks pictures" || row FAIL length "$ticks pictures were painted: $(tr '\n' ' ' < "$rep/probe.txt")"
listen="ebur128=peak=true:framelog=quiet,silencedetect=n=-55dB:d=1.5" odd="black_start.*|freeze_(start|duration): .*"
if [ -z "$only" ]; then
  # read three times at once: for what is black, frozen or silent, for the pictures to compare, for the sheets to look at
  ff -i "$v" -vf "blackdetect=d=0.4:pix_th=0.06,freezedetect=n=-70dB:d=1.5" -af "$listen" -f null - 2> "$rep/watched.txt" &
  mkdir "$reel/a" "$reel/b"
  n=0; for f in "$reel"/still_*.png; do cp "$f" "$reel/a/$(printf %03d $n).png"; n=$((n + 1)); done
  ff -loglevel error -i "$v" -vf "select='eq(mod(n,1501),750)',scale=640:360:flags=neighbor" -fps_mode passthrough -frames:v $n -start_number 0 "$reel/b/%03d.png" &
  ff -loglevel error -i "$v" -vf "fps=1/6,scale=320:180:flags=area,tile=5x6:padding=2" -fps_mode passthrough "$rep/sheet_%02d.png" &
  # two pictures as large as they are
  for t in 5 150; do ff -loglevel error -ss $t -i "$v" -frames:v 1 "$rep/whole_$t.png"; done
  wait
  grep -oE "$odd" "$rep/watched.txt" > "$rep/still.txt"
  # the same picture as in the game?
  ff -start_number 0 -i "$reel/a/%03d.png" -start_number 0 -i "$reel/b/%03d.png" -lavfi "[0:v]format=gbrp[x];[1:v]format=gbrp[y];[x][y]psnr=stats_file=$rep/psnr.txt" -f null - 2>&1 | grep -o "PSNR.*" > "$rep/alike.txt"
  row "ok  " alike "$n pictures, $(cat "$rep/alike.txt")"
else
  # its pictures were looked at when they were painted; has a bit of them changed?
  ff -i "$v" -vn -af "$listen" -f null - 2> "$rep/watched.txt"
  grep -oE "$odd" "$rep/still.txt" > "$reel/odd"; cp "$reel/odd" "$rep/still.txt"
  same() { ff -loglevel error -i "$1" -map 0:v -c copy -f md5 -; }
  [ "$(same "$video")" = "$(same "$v")" ] && row "ok  " alike "the pictures are those of the old video, bit by bit" || row FAIL alike "other pictures than in the old video"
fi
grep -oE "silence_(start|end): .*" "$rep/watched.txt" >> "$rep/still.txt"
row "ok  " watched "$(measured "$rep/watched.txt" | awk '{print $1 " LUFS, loudest " $2 " dB"}'), black, frozen or silent: $(grep -c "start" "$rep/still.txt") times"

# the sound as a line
ff -loglevel error -i "$v" -filter_complex "[0:a]showwavespic=s=1280x200:split_channels=0:colors=0xd97857" -frames:v 1 -y "$rep/sound.png"
cat "$rep/summary.txt"
! grep -q FAIL "$rep/summary.txt"
