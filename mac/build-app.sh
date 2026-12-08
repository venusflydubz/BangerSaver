#!/bin/bash
# Builds "Banger Saver.app" on a Mac.
#   mac/build-app.sh <universal banger-saver binary> <output .app path>
set -euo pipefail

CLI="$1"
APP="$2"
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
PB=/usr/libexec/PlistBuddy

rm -rf "$APP"
mkdir -p "$(dirname "$APP")"

# 1. The launcher app (double-click + drag-and-drop) from AppleScript.
osacompile -o "$APP" "$HERE/launcher.applescript"

# 2. The checker itself, plus the icon.
cp "$CLI" "$APP/Contents/Resources/banger-saver"
chmod 755 "$APP/Contents/Resources/banger-saver"
# Icon: build every size with Apple's iconutil; fall back to the prebuilt .icns.
ICONSET="$(mktemp -d)/banger.iconset"
mkdir -p "$ICONSET"
if for s in 16 32 128 256 512; do
     sips -z $s $s "$ROOT/res/banger_1024.png" --out "$ICONSET/icon_${s}x${s}.png" >/dev/null &&
     sips -z $((s*2)) $((s*2)) "$ROOT/res/banger_1024.png" --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null || exit 1
   done && iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/applet.icns"; then
  echo "Icon built with iconutil"
else
  cp "$ROOT/res/banger.icns" "$APP/Contents/Resources/applet.icns"
fi
rm -f "$APP/Contents/Resources/Assets.car"   # newer macOS: would override the icon

# 3. App details.
P="$APP/Contents/Info.plist"
setkey() { # key type value
  $PB -c "Delete :$1" "$P" >/dev/null 2>&1 || true
  $PB -c "Add :$1 $2 $3" "$P"
}
setkey CFBundleName string "Banger Saver"
setkey CFBundleDisplayName string "Banger Saver"
setkey CFBundleIdentifier string "com.venusflydubz.bangersaver"
setkey CFBundleShortVersionString string "1.0"
setkey CFBundleVersion string "1.0"
setkey CFBundleIconFile string "applet"
setkey NSHumanReadableCopyright string "Banger Saver - Ableton Live project rescue"
setkey LSMinimumSystemVersion string "11.0"
setkey LSFileQuarantineEnabled bool false
$PB -c "Delete :CFBundleIconName" "$P" >/dev/null 2>&1 || true

# Accept .als files and folders dropped on the icon.
$PB -c "Delete :CFBundleDocumentTypes" "$P" >/dev/null 2>&1 || true
$PB -c "Add :CFBundleDocumentTypes array" "$P"
$PB -c "Add :CFBundleDocumentTypes:0 dict" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:CFBundleTypeName string 'Ableton Live Set or project folder'" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:CFBundleTypeRole string Viewer" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:LSHandlerRank string Alternate" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:LSItemContentTypes array" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:LSItemContentTypes:0 string public.item" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:LSItemContentTypes:1 string public.folder" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:CFBundleTypeExtensions array" "$P"
$PB -c "Add :CFBundleDocumentTypes:0:CFBundleTypeExtensions:0 string als" "$P"
plutil -lint "$P"

# 4. Sign (ad-hoc; required for Apple Silicon) and check.
codesign --force --deep --sign - "$APP"
codesign --verify --deep --strict --verbose=2 "$APP"
touch "$APP"
echo "Built $APP"
