#!/bin/bash
# Builds Banger Saver for Mac and its installer, from this source folder.
#
#   mac/build-mac-release.sh             builds dist/Banger Saver <version> Mac Installer.pkg
#                                        and dist/Banger Saver <version> Mac.zip (the app on its own)
#   mac/build-mac-release.sh --install   ...and installs the .pkg on this Mac (asks for your password)
#
# Needs: Xcode Command Line Tools  (xcode-select --install)
#        Go 1.22 or newer          (brew install go   - or the installer from https://go.dev/dl/)
#
# The version number comes from mac/Info.plist. The serial key list the app
# checks against is res/license/keys.bin (fingerprints only - no keys in it).
set -euo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
cd "$ROOT"
INSTALL=0
[ "${1:-}" = "--install" ] && INSTALL=1

step() { echo; echo "== $*"; }
die()  { echo; echo "STOPPED: $*" >&2; exit 1; }

VERSION="$(plutil -extract CFBundleShortVersionString raw mac/Info.plist)"
BUILD="$(plutil -extract CFBundleVersion raw mac/Info.plist)"
OUT="$ROOT/dist"
WORK="$(mktemp -d)"
PKG="$OUT/Banger Saver $VERSION Mac Installer.pkg"
ZIP="$OUT/Banger Saver $VERSION Mac.zip"
mkdir -p "$OUT"
echo "Banger Saver $VERSION (build $BUILD) for Mac"

step "1/7 Checking tools"
xcrun --find swiftc >/dev/null 2>&1 || die "Xcode Command Line Tools are missing. Run:  xcode-select --install"
command -v go >/dev/null 2>&1 || die "Go is missing. Install it with  brew install go  (or from https://go.dev/dl/), then run this again."
go version
xcrun swiftc --version 2>&1 | head -1
[ -s res/license/keys.bin ] || die "res/license/keys.bin (the serial key list) is missing."
echo "macOS $(sw_vers -productVersion) on $(uname -m)"

step "2/7 Testing the checker engine"
go vet ./...
go test ./...

step "3/7 Building the checker engine (Apple Silicon + Intel)"
for arch in arm64 amd64; do
  CGO_ENABLED=0 GOOS=darwin GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "$WORK/engine-$arch" .
done
lipo -create -output "$WORK/banger-saver-engine" "$WORK/engine-arm64" "$WORK/engine-amd64"
lipo -info "$WORK/banger-saver-engine"
codesign --force --sign - "$WORK/banger-saver-engine"

step "4/7 Checking the serial key lock"
ENGINE="$WORK/banger-saver-engine"
export BANGERSAVER_LICENSE_DIR="$WORK/license-test"
"$ENGINE" --license | grep -q '"activated":false' || die "a fresh install should not be activated"
if "$ENGINE" --activate BSVR-ZZZZ-ZZZZ-ZZZZ-ZZZZ >/dev/null; then die "a made-up key was accepted"; fi
if "$ENGINE" --activate BSVR-TEST-0000-0000-0001 >/dev/null; then die "the automated-test key works in this build - it must only work in test builds"; fi
set +e
"$ENGINE" --json "$WORK/none.als" > "$WORK/locked.txt"; code=$?
set -e
grep -q '"ev":"locked"' "$WORK/locked.txt" && [ $code -eq 3 ] || die "the checker runs without a key"
unset BANGERSAVER_LICENSE_DIR
echo "OK: made-up keys and the test-only key are refused; nothing runs until activated"

step "5/7 Building Banger Saver.app"
mkdir -p "$WORK/root"
"$HERE/build-app.sh" "$ENGINE" "$WORK/root/Banger Saver.app"

step "6/7 Building the installer"
pkgbuild --analyze --root "$WORK/root" "$WORK/components.plist"
# Always install into /Applications (don't "update" some other copy lying around in Downloads).
plutil -replace 0.BundleIsRelocatable -bool NO "$WORK/components.plist"
pkgbuild --root "$WORK/root" --component-plist "$WORK/components.plist" \
  --identifier com.venusflydubz.bangersaver --version "$VERSION" \
  --install-location /Applications "$WORK/BangerSaver-app.pkg"
RES="$WORK/resources"
mkdir -p "$RES"
sed "s/@VERSION@/$VERSION/g" installer/mac/welcome.html > "$RES/welcome.html"
cp installer/mac/conclusion.html "$RES/conclusion.html"
cp installer/EULA.txt "$RES/License.txt"
BG=background.png
if tiffutil -cathidpicheck installer/mac/background.png installer/mac/background@2x.png -out "$RES/background.tiff" >/dev/null 2>&1; then
  BG=background.tiff   # sharp on Retina screens
else
  cp installer/mac/background.png "$RES/background.png"
fi
sed -e "s/@VERSION@/$VERSION/g" -e "s/@BACKGROUND@/$BG/g" installer/mac/Distribution.xml > "$WORK/Distribution.xml"
rm -f "$PKG"
productbuild --distribution "$WORK/Distribution.xml" --resources "$RES" --package-path "$WORK" "$PKG"
echo "Installer contents:"
pkgutil --payload-files "$WORK/BangerSaver-app.pkg" | grep -E "\.app$|MacOS/" || true

step "7/7 Zipping the app on its own"
rm -f "$ZIP"
ditto -c -k --keepParent "$WORK/root/Banger Saver.app" "$ZIP"

if [ $INSTALL -eq 1 ]; then
  step "Installing on this Mac"
  sudo installer -pkg "$PKG" -target /
  codesign --verify --deep --strict "/Applications/Banger Saver.app" && echo "Installed: /Applications/Banger Saver.app"
fi

echo
echo "DONE"
ls -lh "$PKG" "$ZIP"
