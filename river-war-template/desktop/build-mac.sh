#!/bin/sh
set -eu
cd "$(dirname "$0")"
app=build/RiverWar.app
mkdir -p "$app/Contents/MacOS"
go build -o "$app/Contents/MacOS/RiverWar" .
cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleName</key><string>River War</string>
<key>CFBundleIdentifier</key><string>local.riverwar.desktop</string>
<key>CFBundleExecutable</key><string>RiverWar</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>1</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$app"
codesign --verify "$app"
ditto -c -k --keepParent "$app" build/RiverWar.zip
