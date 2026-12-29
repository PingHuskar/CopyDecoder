#!/bin/bash
# Runs the tests, then builds build/CopyDecoder.app
set -euo pipefail
cd "$(dirname "$0")"
APP=build/CopyDecoder.app
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS"
# Compile the tests and the app at the same time; either failing stops the build.
(swiftc Sources/URLDecoder.swift Tests/main.swift -o build/tests && build/tests) &
TESTS=$!
swiftc -O -target x86_64-apple-macosx14.0 Sources/*.swift -o build/CopyDecoder-x86_64 &
INTEL=$!
swiftc -O -target arm64-apple-macosx14.0 Sources/*.swift -o build/CopyDecoder-arm64
wait "$INTEL"
wait "$TESTS"
lipo -create build/CopyDecoder-arm64 build/CopyDecoder-x86_64 -output "$APP/Contents/MacOS/CopyDecoder"
rm build/CopyDecoder-arm64 build/CopyDecoder-x86_64
cat > "$APP/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>local.copydecoder</string>
<key>CFBundleName</key><string>CopyDecoder</string>
<key>CFBundleExecutable</key><string>CopyDecoder</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>1.0</string>
<key>CFBundleVersion</key><string>1</string>
<key>LSMinimumSystemVersion</key><string>14.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$APP"
echo "Built $APP"
