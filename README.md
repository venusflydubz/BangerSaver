# Banger Saver

Rescues Ableton Live projects that Live refuses to open with
*"The document … is corrupt"* (for example **"Non-unique list ids"**).

Banger Saver never changes the original `.als`. It checks the file step by step and, if it
finds a problem it can fix, saves a repaired copy next to it as `<song>_fixed.als`.

| Platform | Download | How to use |
|---|---|---|
| Windows 10/11 (64-bit) | `Banger Saver 1.2 Setup.exe` | [docs/HOW TO USE Banger Saver.txt](docs/HOW%20TO%20USE%20Banger%20Saver.txt) |
| macOS 12+ (Apple Silicon and Intel) | `Banger Saver 1.2 Mac Installer.pkg` | [docs/HOW TO USE Banger Saver Mac.txt](docs/HOW%20TO%20USE%20Banger%20Saver%20Mac.txt) |

## Serial keys

Banger Saver needs a serial key (`BSVR-XXXX-XXXX-XXXX-XXXX`) before it will check files.
Keys are checked offline: the app carries a list of key **fingerprints**
(`res/license/keys.bin`, a slow one-way hash of each key) - never the keys themselves.
Once accepted, the key is saved per user (`%AppData%\Banger Saver\license.key` /
`~/Library/Application Support/Banger Saver/license.key`).

* **Making keys:** `go run ./cmd/keygen -n 100000 -batch sale-002 -out ../private-keys`
  writes the plain keys to a private folder **outside this repo** and adds their
  fingerprints to `keys.bin` (logged in `res/license/batches.txt`). Commit `keys.bin`,
  then ship a new build so it accepts the new keys.
* **Checking keys:** `go run ./cmd/keygen -verify ../private-keys/sale-002.txt`
* **Never commit plain keys.** `.gitignore` blocks `private-keys/`.
* Command line: `--activate KEY`, `--license`, `--deactivate` (print JSON; used by the Mac app).
* Automated tests use test builds (`go build -tags citest`) that also accept
  `BSVR-TEST-0000-0000-0001`. Release builds refuse it, and CI checks that.

## Getting the latest builds

Every push to `main` runs **Actions › Build and test**, which:

1. runs the unit tests on Linux, Windows and macOS,
2. builds the Windows installer (`installer/windows/BangerSaver.nsi`, NSIS) and the Mac
   installer (`mac/build-mac-release.sh`, the same script used to build on a Mac by hand),
3. installs both for real on GitHub's Windows and Mac machines and tests them: serial key
   screens, drag-and-drop, double-click, file picker, right-click menu, uninstall - with screenshots,
4. publishes the installers, test logs and screenshots to the **`builds-windows`** and
   **`builds-mac`** branches.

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
| `license.go`, `internal/license`, `cmd/keygen` | Serial keys: checking, activation, making new keys |
| `gui_windows.go`, `gui_activate_windows.go` | The Windows app window (incl. the activation screens) |
| `mac/` | Mac app (SwiftUI, `mac/App`), `build-app.sh`, `build-mac-release.sh` (app + .pkg installer) |
| `installer/` | Windows NSIS script, Mac installer pages, artwork (`make_art.py`), license agreement |
| `res/` | Icon, Windows manifest and version info (`rsrc_windows_amd64.syso` is built from these) |
| `internal/fixtures`, `cmd/mkfixtures` | Fake Live Sets with each kind of fault, for tests |
| `scripts/` | Smoke tests and live GUI tests used by the workflow |
| `docs/` | The how-to guides installed with the app |

## Building by hand

```sh
go test ./...
# Windows app + installer (from any OS with NSIS)
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/Banger Saver/Banger Saver.exe" .
makensis -DVERSION=1.2 installer/windows/BangerSaver.nsi      # -> dist/Banger Saver 1.2 Setup.exe
# Mac app + installer (on a Mac with Xcode Command Line Tools and Go)
mac/build-mac-release.sh                                      # -> dist/Banger Saver 1.2 Mac Installer.pkg
```

To rebuild the Windows icon/version resource after editing `res/`:
`x86_64-w64-mingw32-windres -i res/app.rc -O coff -o rsrc_windows_amd64.syso` (run inside `res/`, output to the repo root).
