#!/bin/bash
# Builds the game and the editor for Windows and macOS (Intel + Apple Silicon) into ./dist
# Requires Go. Run from the project folder: ./scripts/build.sh. Icons: dev/icon/ (regenerate with: go run ./tools/mkicon).
set -e
cd "$(dirname "$0")/.."
export CGO_ENABLED=0
OUT=dist
# the version of the game: the only source is the constant of game/version.go (CHANGELOG.md must start with the same one)
VERSION=$(sed -n 's/^const gameVersion = "\(.*\)"$/\1/p' game/version.go)
[ -n "$VERSION" ] || { echo "no gameVersion in game/version.go" >&2; exit 1; }
CLVER=$(sed -n 's/^## \[v\([^]]*\)\].*/\1/p' CHANGELOG.md 2>/dev/null | head -1)
[ "$CLVER" = "$VERSION" ] || { echo "game/version.go says $VERSION but the first CHANGELOG.md entry says '$CLVER'" >&2; exit 1; }
rm -f PartyRock-Mac.zip PartyRock-Windows.zip PartyHardy-Mac.zip PartyHardy-Windows.zip # (the last two: names before v1.8.0)
rm -rf $OUT && mkdir -p $OUT/mac $OUT/win $OUT/tmp

mkapp() { # name binary dest
  local name="$1" bin="$2" dest="$3" id="$4"
  rm -rf "$dest/$name.app" && mkdir -p "$dest/$name.app/Contents/MacOS"
  cp "$bin" "$dest/$name.app/Contents/MacOS/$name" && chmod +x "$dest/$name.app/Contents/MacOS/$name"
  mkdir -p "$dest/$name.app/Contents/Resources" && cp dev/icon/AppIcon.icns "$dest/$name.app/Contents/Resources/AppIcon.icns"
  cat > "$dest/$name.app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PLIST-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>$name</string>
<key>CFBundleDisplayName</key><string>$name</string>
<key>CFBundleIdentifier</key><string>$id</string>
<key>CFBundleExecutable</key><string>$name</string>
<key>CFBundleIconFile</key><string>AppIcon</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleVersion</key><string>$VERSION</string>
<key>CFBundleShortVersionString</key><string>$VERSION</string>
<key>LSMinimumSystemVersion</key><string>11.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
  codesign --force --deep -s - "$dest/$name.app" 2>/dev/null || true
}

for tags in "" "editor"; do
  suffix=""; [ -n "$tags" ] && suffix="Editor"
  GOOS=windows GOARCH=amd64 go build -trimpath -tags "$tags" -ldflags "-H=windowsgui -s -w" -o "$OUT/win/PartyRock$suffix.exe" .
  GOOS=darwin GOARCH=amd64 go build -trimpath -tags "$tags" -ldflags "-s -w" -o "$OUT/tmp/ph$suffix-amd64" .
  GOOS=darwin GOARCH=arm64 go build -trimpath -tags "$tags" -ldflags "-s -w" -o "$OUT/tmp/ph$suffix-arm64" .
  lipo -create "$OUT/tmp/ph$suffix-amd64" "$OUT/tmp/ph$suffix-arm64" -output "$OUT/tmp/ph$suffix"
  mkapp "PartyRock$suffix" "$OUT/tmp/ph$suffix" "$OUT/mac" "local.partyrock.clone$suffix"
done
rm -rf $OUT/tmp

# package: executables + assets + docs, zipped per platform (assets are the ones in ./assets)
if [ -d assets ]; then
  for d in mac win; do
    cp -R assets $OUT/$d/assets
    # personal data stays out of the packages: your own save and editor preferences
    rm -f $OUT/$d/assets/progress.json* $OUT/$d/assets/editor_prefs.json* $OUT/$d/assets/settings.json* $OUT/$d/assets/last_title.json* $OUT/$d/assets/.held_objects_fixed $OUT/$d/crash.txt $OUT/$d/assets/crash.txt $OUT/$d/debug.flag $OUT/$d/assets/debug.flag
    # the zips ship the default language (Spanish), never the one chosen on this computer
    printf '{\n  "game": "es",\n  "editor": "es"\n}' > $OUT/$d/assets/language.json
    cp LEEME.txt ASSETS.md CHANGELOG.md LICENSE NOTICE $OUT/$d/
    printf 'Party Rock! v%s\n' "$VERSION" > $OUT/$d/VERSION.txt
    # music of music/, more/ and DJ/ is shipped; intros/*.mp3 is not (only .bpm and README)
    mkdir -p $OUT/$d/music $OUT/$d/more $OUT/$d/DJ $OUT/$d/intros
    [ -d music ] && cp music/*.mp3 $OUT/$d/music/ 2>/dev/null || true
    [ -d more ] && cp more/*.mp3 $OUT/$d/more/ 2>/dev/null || true
    [ -d DJ ] && cp DJ/*.mp3 $OUT/$d/DJ/ 2>/dev/null || true
    [ -d intros ] && cp intros/*.bpm $OUT/$d/intros/ 2>/dev/null || true
    [ -f intros/README.md ] && cp intros/README.md $OUT/$d/intros/ || true
    # safety net: no personal data, imports, backups or intros mp3 in the package
    find $OUT/$d \( -name 'progress.json*' -o -name 'settings.json*' -o -name 'last_title.json*' -o -name 'editor_prefs.json*' -o -name 'crash.txt' -o -name '.DS_Store' -o -name 'debug.flag' \) -type f -delete
    rm -f $OUT/$d/intros/*.mp3
    find $OUT/$d \( -name imports -o -name AI_with_Claude -o -name 'assets_backup_*' \) -type d -prune -exec rm -rf {} +
    # what is installed (sha256 + path): the updater only replaces a file of assets / music that is still this one
    (cd $OUT/$d && find . -type f ! -name FILES.sha256 | sed 's|^\./||' | LC_ALL=C sort | tr '\n' '\0' | xargs -0 shasum -a 256 > ../FILES.$d && mv ../FILES.$d FILES.sha256)
  done
  (cd $OUT/mac && ditto -c -k --keepParent . ../../PartyRock-Mac.zip 2>/dev/null || zip -qr ../../PartyRock-Mac.zip .)
  (cd $OUT/win && zip -qr ../../PartyRock-Windows.zip .)
  # checksums to upload to the GitHub release WITH the two zips: without them the game does not update itself
  shasum -a 256 PartyRock-Mac.zip PartyRock-Windows.zip > SHA256SUMS.txt
  # manifest of this version (path + sha256 + size of every file of each zip): dev/releases/manifest-<ver>-<mac|win>.json,
  # the base of the update patch (./scripts/mkpatch.sh: always from 1.0.0 to this version, never between versions). A different manifest of the same version is never
  # overwritten (that version was already handed out): raise the version, or PH_MANIFEST_FORCE=1 if it never was.
  go -C tools/mkpatch run . manifest -mac "$PWD/PartyRock-Mac.zip" -win "$PWD/PartyRock-Windows.zip" \
    -dir "$PWD/dev/releases" ${PH_MANIFEST_FORCE:+-force}
fi
echo "built v$VERSION into $OUT"
