#!/usr/bin/env bash
# The Mac version, the way a buyer gets it (run on GitHub's Macs by .github/workflows/mac-test.yml).
#
#  1. Build from a clean copy of the source with the kit's script (what the Mac kit's Claude runs)
#  2. What a downloaded installer shows (Gatekeeper)                       mt-1-gatekeeper.png
#  3. The installer's pages                                               mt-2..mt-5
#  4. Install it; first launch of the real app: activation, wrong key     mt-6, mt-7
#  5. Test copy (test-only key): paste the key with Cmd+V, activate       mt-8, mt-9
#  6. Fix a project, check a folder, quit and reopen (no key asked again) mt-10..mt-12
#
# Usage: scripts/mac-buyer-test.sh   (from the repo root, on a Mac with Go + Xcode tools)
set -u
ROOT="$(pwd)"
OUT="$ROOT/mac-test"
mkdir -p "$OUT"
fail=0
pass() { echo "PASS: $1"; }
bad()  { echo "FAIL: $1"; fail=1; }
note() { echo "NOTE: $1"; }
# osascript with a time limit: a macOS permission prompt must never stall the test
osa() { perl -e 'alarm shift; exec @ARGV' 20 osascript "$@"; }
shot() { screencapture -x "$OUT/$1" 2>/dev/null && echo "screenshot: $1" || echo "screenshot failed: $1"; }
keys() { osa -e "tell application \"System Events\" to keystroke \"$1\"" 2>&1; }
key()  { osa -e "tell application \"System Events\" to key code $1" 2>&1; }
front() { osa -e "tell application \"$1\" to activate" >/dev/null 2>&1; }
LIC="$HOME/Library/Application Support/Banger Saver/license.key"
APP="/Applications/Banger Saver.app"
TESTKEY="BSVR-TEST-0000-0000-0001"

echo "== Machine"
sw_vers; uname -m; sysctl -n machdep.cpu.brand_string 2>/dev/null
xcrun swiftc --version 2>&1 | head -1; go version

echo
echo "== 1. Build from a clean copy of the source, with the Mac kit's script"
rm -rf "$OUT/kit" && mkdir -p "$OUT/kit/source"
git archive HEAD | tar -x -C "$OUT/kit/source"
( cd "$OUT/kit/source" && mac/build-mac-release.sh ) > "$OUT/build.log" 2>&1
code=$?
tail -5 "$OUT/build.log"
[ $code -eq 0 ] && pass "the kit's build script finished" || { bad "the kit's build script failed (exit $code)"; tail -40 "$OUT/build.log"; exit 1; }
PKG="$(ls "$OUT"/kit/source/dist/*Installer.pkg)"
ls -lh "$PKG" "$OUT"/kit/source/dist/*Mac.zip

echo
echo "== 2. What a downloaded installer shows (Gatekeeper)"
cp "$PKG" "$OUT/Downloaded.pkg"
xattr -w com.apple.quarantine "0083;$(printf '%x' "$(date +%s)");Safari;" "$OUT/Downloaded.pkg"
spctl --assess --type install -vv "$OUT/Downloaded.pkg" 2>&1 | sed 's/^/  /'
# "open" waits until someone answers macOS's warning, so it runs in the background here.
open "$OUT/Downloaded.pkg" & opener=$!
sleep 8
shot mt-1-gatekeeper.png
kill $opener 2>/dev/null
killall -9 CoreServicesUIAgent Installer 2>/dev/null; sleep 2

echo
echo "== 3. The installer's pages"
open -a Installer "$PKG"; sleep 6
front Installer; sleep 1
shot mt-2-installer-welcome.png
pgrep -x Installer >/dev/null && pass "the installer opens" || bad "the installer didn't open"
key 36; sleep 2; shot mt-3-installer-license.png          # Continue -> License
key 36; sleep 2; shot mt-4-installer-agree.png            # Continue -> "Agree?" sheet
key 36; sleep 2; shot mt-5-installer-install.png          # Agree -> Installation type
killall Installer 2>/dev/null; sleep 1; killall -9 Installer 2>/dev/null

echo
echo "== 4. Install, then first launch of the real (release) app"
rm -rf "$APP"; rm -f "$LIC"
sudo installer -pkg "$PKG" -target / | sed 's/^/  /'
[ -d "$APP" ] && pass "installed to /Applications/Banger Saver.app" || bad "not installed"
xattr -l "$APP" | grep -q quarantine && bad "installed app is quarantined (would ask again)" || pass "installed app isn't quarantined (no second warning)"
lipo -archs "$APP/Contents/MacOS/Banger Saver" | grep -q "x86_64 arm64\|arm64 x86_64" && pass "app runs on Apple silicon and Intel" || bad "app isn't universal"
"$APP/Contents/MacOS/banger-saver-engine" --activate "$TESTKEY" >/dev/null 2>&1 && bad "the release app accepts the test-only key" || pass "the release app refuses the test-only key"
open "$APP"; sleep 7
shot mt-6-first-launch.png
pgrep -f "/Applications/Banger Saver.app/Contents/MacOS/Banger Saver" >/dev/null && pass "the installed app opens" || bad "the installed app didn't open"
open "$APP"; sleep 1
if out="$(keys "bsvr-1234-5678-9abc-defg")" && [ -z "$out" ]; then
  key 36; sleep 1.5; shot mt-7-wrong-key.png
  [ ! -f "$LIC" ] && pass "a wrong key is refused" || bad "a wrong key activated the app"
else
  note "this Mac doesn't allow typing by script: $out"
fi
osa -e 'quit app "Banger Saver"' >/dev/null 2>&1; sleep 1; pkill -f "Banger Saver.app/Contents/MacOS" 2>/dev/null; sleep 1

echo
echo "== 5. Test copy (test-only key): paste with Cmd+V"
T="$OUT/testapp/Banger Saver.app"
rm -rf "$OUT/testapp"; mkdir -p "$OUT/testapp"
ditto "$APP" "$T"
( cd "$ROOT" && for a in arm64 amd64; do CGO_ENABLED=0 GOOS=darwin GOARCH=$a go build -tags citest -trimpath -ldflags "-s -w" -o "$OUT/t-$a" .; done )
lipo -create -output "$T/Contents/MacOS/banger-saver-engine" "$OUT/t-arm64" "$OUT/t-amd64"
codesign --force --sign - "$T/Contents/MacOS/banger-saver-engine" && codesign --force --sign - "$T"
rm -f "$LIC"
printf '%s' "$TESTKEY" | pbcopy
open "$T"; sleep 6
osa -e 'tell application "System Events" to keystroke "v" using command down' >/dev/null 2>&1; sleep 1
shot mt-8-pasted.png
key 36
for i in $(seq 1 20); do [ -f "$LIC" ] && break; sleep 0.25; done
sleep 1; shot mt-9-activated.png
[ -f "$LIC" ] && pass "pasting the key (Cmd+V) and pressing Return activates" || bad "paste + Return didn't activate"
key 36; sleep 2

echo
echo "== 6. Fix a project, check a folder, reopen"
( cd "$ROOT" && go run ./cmd/mkfixtures "$OUT/projects" >/dev/null )
open -a "$T" "$OUT/projects/Drop Test/Song.als"
for i in $(seq 1 120); do [ -f "$OUT/projects/Drop Test/Song_fixed.als" ] && break; sleep 0.5; done
sleep 4; shot mt-10-fixed.png
[ -f "$OUT/projects/Drop Test/Song_fixed.als" ] && pass "Song.als fixed (Song_fixed.als made)" || bad "Song_fixed.als not made"
open -a "$T" "$OUT/projects/Broken"
for i in $(seq 1 120); do [ -f "$OUT/projects/Broken/Dup Track_fixed.als" ] && break; sleep 0.5; done
sleep 8; shot mt-11-folder.png
[ -f "$OUT/projects/Broken/Dup Track_fixed.als" ] && pass "a whole folder checked" || bad "folder check failed"
osa -e 'quit app "Banger Saver"' >/dev/null 2>&1; sleep 2; pkill -f "testapp/Banger Saver.app" 2>/dev/null; sleep 1
open "$T"; sleep 6; shot mt-12-reopened.png
[ -f "$LIC" ] && pass "reopening keeps the activation" || bad "activation lost after reopening"
osa -e 'quit app "Banger Saver"' >/dev/null 2>&1; sleep 1; pkill -f "Banger Saver.app/Contents/MacOS" 2>/dev/null

echo
[ $fail -eq 0 ] && echo "ALL MAC BUYER TESTS PASSED" || echo "SOME MAC BUYER TESTS FAILED"
exit $fail
