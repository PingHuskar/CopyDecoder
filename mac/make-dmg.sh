#!/bin/bash
# Builds the app, then packages it as build/CopyDecoder-<version>.dmg
set -euo pipefail
cd "$(dirname "$0")"
./build.sh
VERSION=$(/usr/libexec/PlistBuddy -c "Print CFBundleShortVersionString" build/CopyDecoder.app/Contents/Info.plist)
DMG="build/CopyDecoder-$VERSION.dmg"
STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT
ditto build/CopyDecoder.app "$STAGE/CopyDecoder.app"
ln -s /Applications "$STAGE/Applications"
hdiutil create -quiet -volname CopyDecoder -srcfolder "$STAGE" -format UDZO -ov "$DMG"
echo "Built $DMG"
