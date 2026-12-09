#!/usr/bin/env bash
# Runs a built Banger Saver (Windows .exe or Mac binary) on the fake test projects
# and checks every result. Usage: scripts/smoke.sh <binary> <fixtures folder>
set -u
BIN="$1"
FIX="$2"
fail=0
pass() { echo "PASS: $1"; }
bad()  { echo "FAIL: $1"; fail=1; }
# Long report lines wrap, so search the log with all line breaks flattened.
has()  { tr -s ' \r\n' '   ' < "$1" | grep -qE -- "$2" && pass "$3" || bad "$3   (expected: $2)"; }

# Needs a TEST build (go build -tags citest), which also accepts BSVR-TEST-0000-0000-0001.
echo "== 0. Serial key lock"
export BANGERSAVER_LICENSE_DIR="$(pwd -W 2>/dev/null || pwd)/license-smoke"
rm -rf license-smoke
before="$(ls -R "$FIX" | wc -l)"
"$BIN" --no-pause "$FIX/Song Project/Song.als" > smoke-locked.log 2>&1; code=$?
[ $code -eq 3 ] && pass "won't check files before it's activated (exit 3)" || bad "ran without a key (exit $code)"
has smoke-locked.log "isn't activated yet" "tells you to activate first"
[ "$(ls -R "$FIX" | wc -l)" = "$before" ] && pass "nothing written while locked" || bad "wrote a file while locked"
"$BIN" --json "$FIX/Song Project/Song.als" > smoke-locked.json 2>&1; code=$?
[ $code -eq 3 ] && pass "Mac app engine mode is locked too (exit 3)" || bad "--json ran without a key (exit $code)"
has smoke-locked.json '"ev":"locked"' "Mac app is told to show the activation screen"
"$BIN" --activate BSVR-ZZZZ-ZZZZ-ZZZZ-ZZZZ > smoke-key.log 2>&1 && bad "accepted a made-up key" || pass "refuses a made-up key"
has smoke-key.log "That key isn't valid" "explains a wrong key"
"$BIN" --activate "BSVR-12" > smoke-key.log 2>&1 && bad "accepted a half key" || pass "refuses a half key"
has smoke-key.log "Keys look like BSVR-XXXX-XXXX-XXXX-XXXX" "explains the key format"
"$BIN" --activate "bsvr test 0000 0000 0001" > smoke-key.log 2>&1 && pass "activates with a valid key typed any old way" || bad "valid key refused"
"$BIN" --license > smoke-key.log 2>&1
has smoke-key.log '"activated":true' "remembers the activation"
has smoke-key.log 'BSVR-\*\*\*\*-\*\*\*\*-\*\*\*\*-0001' "shows the key masked"

echo "== 1. Song.als (duplicate note IDs, like VIBRATE.als) with a Backup folder"
"$BIN" --no-pause "$FIX/Song Project/Song.als" > smoke-song.log 2>&1 || bad "exit code $?"
has smoke-song.log "notes C#1 and A1 share note ID 15" "finds the VIBRATE-style duplicate notes"
has smoke-song.log "the A1 note now has note ID 18" "renumbers the A1 note to 18"
has smoke-song.log "counter from 18 to 19" "moves the note-ID counter to 19"
has smoke-song.log "Only 2 lines changed" "changes only 2 lines"
has smoke-song.log "newest clean backup: Backup.Song \[2026-01-05 100000\]\.als" "finds the newest clean backup"
has smoke-song.log "RESULT: FIXED" "result is FIXED"
[ -f "$FIX/Song Project/Song_fixed.als" ] && pass "Song_fixed.als was written" || bad "Song_fixed.als missing"
[ -f "$FIX/Song Project/Banger Saver report - Song.txt" ] && pass "report was written" || bad "report missing"

echo "== 2. The fixed file checks out clean"
"$BIN" --no-pause "$FIX/Song Project/Song_fixed.als" > smoke-fixed.log 2>&1 || bad "exit code $?"
has smoke-fixed.log "RESULT: NO PROBLEMS FOUND" "Song_fixed.als has no problems"

echo "== 3. A whole folder of broken files"
"$BIN" --no-pause "$FIX/Broken" > smoke-broken.log 2>&1 || bad "exit code $?"
has smoke-broken.log "Counter Low\.als +FIXED" "automation counter fixed"
has smoke-broken.log "Cut Off\.als +file is damaged" "cut-off file reported"
has smoke-broken.log "Dup Automation\.als +can't be repaired automatically" "duplicate automation IDs reported, not touched"
has smoke-broken.log "Dup Track\.als +FIXED" "duplicate track IDs fixed"
has smoke-broken.log "both use ID 430" "names both tracks that share ID 430"
has smoke-broken.log "Empty\.als +file is damaged" "empty file reported"
has smoke-broken.log "Healthy\.als +no problems found" "healthy file left alone"
has smoke-broken.log "Not Ableton\.als +not an Ableton Live Set" "non-Ableton file reported"
has smoke-broken.log "Zeros\.als +file is damaged" "zeroed file reported"

echo
if [ $fail -eq 0 ]; then echo "ALL SMOKE TESTS PASSED"; else echo "SOME SMOKE TESTS FAILED"; fi
exit $fail
