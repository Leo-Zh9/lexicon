#!/bin/bash
# Starts a virtual display with a window manager and a notification daemon.
set -e
Xvfb :99 -screen 0 1440x900x24 -nolisten tcp >/tmp/xvfb.log 2>&1 &
export DISPLAY=:99
for i in $(seq 50); do xdpyinfo >/dev/null 2>&1 && break; sleep 0.2; done
eval "$(dbus-launch --sh-syntax)"
echo "export DBUS_SESSION_BUS_ADDRESS=$DBUS_SESSION_BUS_ADDRESS DISPLAY=:99" > /tmp/env.sh
openbox >/tmp/openbox.log 2>&1 &
dunst >/tmp/dunst.log 2>&1 &
sleep 1
