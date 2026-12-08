# Banger Saver

Rescues Ableton Live projects that Live refuses to open with
*"The document … is corrupt"* (for example **"Non-unique list ids"**).

Banger Saver never changes the original `.als`. It checks the file step by step and, if it
finds a problem it can fix, saves a repaired copy next to it as `<song>_fixed.als`.

| Platform | Download | How to use |
|---|---|---|
| Windows 10/11 | `Banger Saver Windows.zip` | [docs/HOW TO USE Banger Saver.txt](docs/HOW%20TO%20USE%20Banger%20Saver.txt) |
| macOS 11+ (Apple Silicon and Intel) | `Banger Saver Mac.zip` | [docs/HOW TO USE Banger Saver Mac.txt](docs/HOW%20TO%20USE%20Banger%20Saver%20Mac.txt) |

## Getting the latest builds

Every push to `main` runs **Actions › Build and test**, which:

1. runs the unit tests on Linux, Windows and macOS,
2. builds `Banger Saver Windows.zip` and `Banger Saver Mac.zip`,
3. runs both for real on GitHub's Windows and Mac machines (drag-and-drop, double-click
   and file picker, with screenshots),
4. publishes the zips, test logs and screenshots to the **`builds`** branch
   (also downloadable as artifacts on the run's page).

## The 9 checks

1. Protect the original (read-only)
2. Unpack test (cut-off, empty or zeroed files)
3. Duplicate track / list IDs ("Non-unique list ids")
4. Duplicate note IDs inside MIDI clips (and each clip's next-note-ID counter)
5. Automation & modulation IDs (duplicates, and Live's `NextPointeeId` counter)
6. Track layout (clip slots vs scenes, sends vs return tracks; report only)
7. Backup folder scan: which backups are clean, when the problem started
8. Repair: each duplicate gets a fresh unused ID; only those characters change
9. Double-check: re-read from disk, re-run every check, confirm everything else is byte-for-byte identical

Fixable: duplicate list/track IDs, duplicate note IDs, counters that fell behind.
Reported but not touched: duplicate automation IDs, damaged/cut-off files, layout mismatches.

## Layout

| Path | What |
|---|---|
| `*.go` | The checker (Go, standard library only) |
| `ui_windows.go` / `ui_darwin.go` | Windows file picker + console, Mac file picker + Terminal |
| `mac/` | Mac app wrapper (`launcher.applescript`) and `build-app.sh` |
| `res/` | Icon, Windows manifest and version info (`rsrc_windows_amd64.syso` is built from these) |
| `internal/fixtures`, `cmd/mkfixtures` | Fake Live Sets with each kind of fault, for tests |
| `scripts/` | Smoke tests and live GUI tests used by the workflow |
| `docs/` | The how-to guides shipped inside each zip |

## Building by hand

```sh
go test ./...
# Windows (from any OS)
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "Banger Saver.exe" .
# Mac (on a Mac)
GOOS=darwin GOARCH=arm64 go build -o bs-arm64 . && GOOS=darwin GOARCH=amd64 go build -o bs-amd64 .
lipo -create -output banger-saver bs-arm64 bs-amd64 && codesign -f -s - banger-saver
mac/build-app.sh banger-saver "Banger Saver.app"
```

To rebuild the Windows icon/version resource after editing `res/`:
`x86_64-w64-mingw32-windres -i res/app.rc -O coff -o rsrc_windows_amd64.syso` (run inside `res/`, output to the repo root).
