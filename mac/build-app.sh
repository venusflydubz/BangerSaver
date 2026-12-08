#!/bin/bash
# Builds "Banger Saver.app" on a Mac:
#   - the app window (SwiftUI, mac/App/*.swift), Apple Silicon + Intel
#   - the checker engine (the Go program, already built as a universal binary)
#   - logos, icon, Info.plist, ad-hoc signature
# Usage: mac/build-app.sh <universal banger-saver engine> <output .app path>
set -euo pipefail

ENGINE="$1"
APP="$2"
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
WORK="$(mktemp -d)"
SDK="$(xcrun --show-sdk-path --sdk macosx)"

echo "== Compiling the app window"
for arch in arm64 x86_64; do
  xcrun swiftc -O -sdk "$SDK" -target "$arch-apple-macos12.0" \
    -o "$WORK/gui-$arch" "$HERE"/App/*.swift
done
lipo -create -output "$WORK/Banger Saver" "$WORK/gui-arm64" "$WORK/gui-x86_64"
lipo -info "$WORK/Banger Saver"

echo "== Assembling the app"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$WORK/Banger Saver" "$APP/Contents/MacOS/Banger Saver"
cp "$ENGINE" "$APP/Contents/MacOS/banger-saver-engine"
chmod 755 "$APP/Contents/MacOS/Banger Saver" "$APP/Contents/MacOS/banger-saver-engine"
cp "$ROOT/res/ui/logo_stacked.png" "$ROOT/res/ui/logo_wide.png" "$APP/Contents/Resources/"
cp "$HERE/Info.plist" "$APP/Contents/Info.plist"
printf 'APPL????' > "$APP/Contents/PkgInfo"
plutil -lint "$APP/Contents/Info.plist"

# Icon: every size, built with Apple's iconutil from the 1024px master.
ICONSET="$WORK/AppIcon.iconset"
mkdir -p "$ICONSET"
for s in 16 32 128 256 512; do
  sips -z $s $s "$ROOT/res/icon_1024.png" --out "$ICONSET/icon_${s}x${s}.png" >/dev/null
  sips -z $((s*2)) $((s*2)) "$ROOT/res/icon_1024.png" --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/AppIcon.icns"

echo "== Signing (ad-hoc)"
codesign --force --sign - "$APP/Contents/MacOS/banger-saver-engine"
codesign --force --sign - "$APP"
codesign --verify --deep --strict --verbose=2 "$APP"
touch "$APP"
echo "Built $APP"
