#!/usr/bin/env bash
# Live test of Banger Saver.app on a real Mac (GitHub Actions), using the app
# exactly as it comes out of "Banger Saver Mac.zip". Screenshots every screen:
#   mac-1-home.png      double-click: the home screen with the drop zone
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

echo "== 1. Double-click the app"
open "$APP"
for i in $(seq 1 40); do running && break; sleep 0.5; done
sleep 5
shot mac-1-home.png
running && pass "double-click opens Banger Saver" || bad "the app isn't running after a double-click"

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
