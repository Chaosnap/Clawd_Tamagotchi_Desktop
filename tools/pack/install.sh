#!/bin/sh
# Puts the game into ~/.local for this user: ./install.sh, and takes it out again: ./install.sh remove. Worlds are not touched.
cd "$(dirname "$0")" || exit 1
data=${XDG_DATA_HOME:-$HOME/.local/share}
bin=$HOME/.local/bin/clawd-tamagotchi
if [ "$1" = remove ]; then
  rm -f "$bin" "$data/applications/clawd-tamagotchi.desktop" "$data/icons/hicolor/256x256/apps/clawd-tamagotchi.png"
  echo "removed"
  exit
fi
mkdir -p "$HOME/.local/bin" "$data/applications" "$data/icons/hicolor/256x256/apps"
cp clawd "$bin" && chmod +x "$bin"
cp clawd-tamagotchi.png "$data/icons/hicolor/256x256/apps/"
sed "s|^Exec=.*|Exec=\"$bin\"|" clawd-tamagotchi.desktop > "$data/applications/clawd-tamagotchi.desktop"
echo "installed; look for Clawd Tamagotchi in the menu of programs"
