#!/bin/bash
# shot.sh <window name pattern> <out.png>: captures that one window, nothing else.
. /tmp/env.sh
id=$(xdotool search --onlyvisible --name "$1" | tail -1)
[ -n "$id" ] || { echo "no window matching $1" >&2; exit 1; }
xwd -silent -id "$id" -frame | convert xwd:- "$2"
echo "$2 <- window $id ($(xdotool getwindowname "$id"))"
