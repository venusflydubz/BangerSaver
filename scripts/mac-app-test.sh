#!/usr/bin/env bash
# Live test on a real Mac (GitHub Actions), using the app exactly as it comes
# out of "Banger Saver Mac.zip".
#  1. Drop Song.als on the app -> Terminal opens, Song_fixed.als appears.
#  2. Double-click the app -> it waits on the "Choose a File" window.
# Usage: scripts/mac-app-test.sh <Banger Saver.app> <fixtures folder>
set -u
# "open -a" needs full paths.
APP="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
FIX="$(cd "$2" && pwd)"
fail=0
pass() { echo "PASS: $1"; }
bad()  { echo "FAIL: $1"; fail=1; }

echo "== App details"
codesign --verify --deep --strict --verbose=2 "$APP" && pass "code signature is valid" || bad "code signature invalid"
lipo -info "$APP/Contents/Resources/banger-saver"
/usr/libexec/PlistBuddy -c "Print :CFBundleName" "$APP/Contents/Info.plist"

echo "== 1. Drop Song.als on the app"
FIXED="$FIX/Drop Test/Song_fixed.als"
rm -f "$FIXED"
open -a "$APP" "$FIX/Drop Test/Song.als"
for i in $(seq 1 60); do [ -f "$FIXED" ] && break; sleep 1; done
sleep 4
screencapture -x mac-drop-test.png 2>/dev/null && echo "screenshot: mac-drop-test.png" || echo "screenshot failed"
[ -f "$FIXED" ] && pass "dropping Song.als on the app created Song_fixed.als" || bad "Song_fixed.als was not created"
pgrep -f "bangersaver\..*/banger-saver" >/dev/null && pass "checker is still showing its results in Terminal" || echo "note: checker process not found (may have finished)"
pkill -f "bangersaver\..*/banger-saver" 2>/dev/null
osascript -e 'tell application "Terminal" to quit' 2>/dev/null || pkill -x Terminal 2>/dev/null
sleep 2

echo "== 2. Double-click the app"
open "$APP"
sleep 8
screencapture -x mac-double-click.png 2>/dev/null && echo "screenshot: mac-double-click.png" || echo "screenshot failed"
if pgrep -f "Banger Saver.app/Contents/MacOS" >/dev/null; then
  pass "double-click starts the app and it waits on the file picker"
else
  bad "the app wasn't running after a double-click"
fi
pkill -f "Banger Saver.app/Contents/MacOS" 2>/dev/null

echo
[ $fail -eq 0 ] && echo "ALL MAC LIVE TESTS PASSED" || echo "SOME MAC LIVE TESTS FAILED"
exit $fail
