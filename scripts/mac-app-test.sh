#!/usr/bin/env bash
# Live test of Banger Saver.app on a real Mac (GitHub Actions). Needs a TEST
# copy of the app (engine built with -tags citest, which also accepts
# BSVR-TEST-0000-0000-0001). Screenshots every screen:
#   mac-0a-activate.png   first launch: "Activate Banger Saver"
#   mac-0b-wrong-key.png  a wrong key typed in: the error   (if this Mac allows typing by script)
#   mac-0c-activated.png  the test key: "You're activated!" (ditto)
#   mac-1-home.png      then: the home screen with the drop zone
#   mac-2-result.png    Song.als dropped on the app: the result screen
#   mac-3-running.png   a whole folder: the live checklist
#   mac-4-list.png      ...and the results list
# Usage: scripts/mac-app-test.sh <Banger Saver.app> <fixtures folder>
set -u
APP="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"   # "open -a" needs full paths
FIX="$(cd "$2" && pwd)"
fail=0
pass() { echo "PASS: $1"; }
bad()  { echo "FAIL: $1"; fail=1; }
shot() { screencapture -x "$1" 2>/dev/null && echo "screenshot: $1" || echo "screenshot failed: $1"; }
running() { pgrep -f "Banger Saver.app/Contents/MacOS/Banger Saver" >/dev/null; }

echo "== App details"
codesign --verify --deep --strict --verbose=2 "$APP" && pass "code signature is valid" || bad "code signature invalid"
lipo -info "$APP/Contents/MacOS/Banger Saver"
lipo -info "$APP/Contents/MacOS/banger-saver-engine"

LIC="$HOME/Library/Application Support/Banger Saver/license.key"
KEY="BSVR-TEST-0000-0000-0001"
quitapp() { osascript -e 'quit app "Banger Saver"' 2>/dev/null || true; sleep 1; pkill -f "Banger Saver.app/Contents/MacOS" 2>/dev/null || true; sleep 1; }
type_keys() { osascript -e "tell application \"System Events\" to keystroke \"$1\"" -e 'tell application "System Events" to key code 36' 2>&1; }

echo "== 0. First launch: activation"
rm -f "$LIC"
open "$APP"
for i in $(seq 1 40); do running && break; sleep 0.5; done
sleep 5
shot mac-0a-activate.png
running && pass "double-click opens Banger Saver" || bad "the app isn't running after a double-click"
[ ! -f "$LIC" ] && pass "a fresh Mac isn't activated" || bad "activated without a key"

open "$APP"; sleep 1
if out="$(type_keys "bsvr-zzzz-zzzz-zzzz-zzzz")"; then
  sleep 1.5
  shot mac-0b-wrong-key.png
  [ ! -f "$LIC" ] && pass "a wrong key is refused" || bad "a wrong key activated the app"
  if ui="$(osascript -e 'tell application "System Events" to tell process "Banger Saver" to get value of every static text of entire contents of window 1' 2>&1)"; then
    echo "$ui" | grep -q "isn't valid" && pass "shows the wrong-key message" || bad "no wrong-key message on screen"
  else
    echo "NOTE: couldn't read the window's text ($ui)"
  fi
  osascript -e 'tell application "System Events" to keystroke "a" using command down' 2>/dev/null
  type_keys "$KEY" >/dev/null
  for i in $(seq 1 20); do [ -f "$LIC" ] && break; sleep 0.25; done
  sleep 1
  shot mac-0c-activated.png
  [ -f "$LIC" ] && pass "typing the key and pressing Return activates Banger Saver" || bad "the key box didn't activate"
  osascript -e 'tell application "System Events" to key code 36' 2>/dev/null
else
  echo "NOTE: this Mac doesn't allow typing by script ($out) - activating with the engine instead"
  quitapp
  "$APP/Contents/MacOS/banger-saver-engine" --activate "$KEY" && pass "activated with the test key" || bad "test key refused"
  open "$APP"
fi

echo "== 1. Home screen"
sleep 3
shot mac-1-home.png
running && pass "Banger Saver is on the home screen" || bad "the app isn't running"

echo "== 2. Drop Song.als on the app"
FIXED="$FIX/Drop Test/Song_fixed.als"
rm -f "$FIXED"
open -a "$APP" "$FIX/Drop Test/Song.als"
for i in $(seq 1 120); do [ -f "$FIXED" ] && break; sleep 0.5; done
sleep 4
shot mac-2-result.png
[ -f "$FIXED" ] && pass "dropping Song.als on the app created Song_fixed.als" || bad "Song_fixed.als was not created"
running && pass "the app stays open on the result" || bad "the app quit by itself"

echo "== 3. Drop a whole folder on the app"
open -a "$APP" "$FIX/Broken"
sleep 1.7
shot mac-3-running.png
DUP="$FIX/Broken/Dup Track_fixed.als"
for i in $(seq 1 120); do [ -f "$DUP" ] && break; sleep 0.5; done
sleep 8
shot mac-4-list.png
[ -f "$DUP" ] && pass "checking a whole folder works (Dup Track_fixed.als created)" || bad "folder check didn't fix Dup Track.als"

osascript -e 'quit app "Banger Saver"' 2>/dev/null || true
sleep 1
pkill -f "Banger Saver.app/Contents/MacOS" 2>/dev/null || true

echo
[ $fail -eq 0 ] && echo "ALL MAC APP TESTS PASSED" || echo "SOME MAC APP TESTS FAILED"
exit $fail
