#!/bin/sh
set -eu
: "${HOME:?HOME is not set}"
dest="$HOME/.local/bin"
mkdir -p "$dest"
tmp=$(mktemp "$dest/.meta7-tui.XXXXXX")
trap 'rm -f "$tmp"' EXIT
install -m 0755 bin/meta7-tui "$tmp"
mv -f "$tmp" "$dest/meta7-tui"
trap - EXIT
echo "installed $dest/meta7-tui"
