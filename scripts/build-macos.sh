#!/bin/sh
# Build a universal, ad-hoc signed macOS .app, ZIP and DMG.
# Usage: ./scripts/build-macos.sh
#        VERSION=1.0.0-rc.3-macos.3 ./scripts/build-macos.sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
VERSION=${VERSION:-1.0.0-rc.3-macos.3}
SHORT_VERSION=${SHORT_VERSION:-1.0.0}
BUILD_NUMBER=${BUILD_NUMBER:-1}
APP_NAME="AYN Thor Wi-Fi Fix"
BUNDLE_EXEC="ayn-thor-wifi-fix"
APP_VERSION_LABEL="AYN Thor Wi-Fi Fix v$VERSION - pilote prive"
DIST="$ROOT/dist"
BUILD="$ROOT/build"
APP="$DIST/$APP_NAME.app"

HOST_ARCH=$(uname -m)
if [ "$HOST_ARCH" = "arm64" ]; then
    ARM_CC="clang"
    AMD_CC="clang -arch x86_64"
else
    ARM_CC="clang -arch arm64"
    AMD_CC="clang"
fi

for tool in go lipo codesign ditto hdiutil /usr/libexec/PlistBuddy; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        echo "missing required tool: $tool" >&2
        exit 1
    fi
done

rm -rf "$DIST" "$BUILD"
mkdir -p "$BUILD/arm64" "$BUILD/amd64" "$BUILD/universal" "$DIST"

echo "==> tests"
(cd "$ROOT/desktop" && go test ./...)
if command -v node >/dev/null 2>&1; then
    (cd "$ROOT/desktop" && node ui-test.js)
else
    echo "node not found; skipping ui-test.js" >&2
fi

echo "==> build arm64 (host $HOST_ARCH)"
(cd "$ROOT/desktop" && CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 CC="$ARM_CC" \
    go build -trimpath -buildvcs=false -ldflags "-s -w -X 'main.version=$APP_VERSION_LABEL'" -o "$BUILD/arm64/$BUNDLE_EXEC" .)

echo "==> build amd64"
(cd "$ROOT/desktop" && CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 CC="$AMD_CC" \
    go build -trimpath -buildvcs=false -ldflags "-s -w -X 'main.version=$APP_VERSION_LABEL'" -o "$BUILD/amd64/$BUNDLE_EXEC" .)

echo "==> lipo"
lipo -create "$BUILD/arm64/$BUNDLE_EXEC" "$BUILD/amd64/$BUNDLE_EXEC" -output "$BUILD/universal/$BUNDLE_EXEC"
lipo -info "$BUILD/universal/$BUNDLE_EXEC"

echo "==> bundle"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$BUILD/universal/$BUNDLE_EXEC" "$APP/Contents/MacOS/$BUNDLE_EXEC"
cp "$ROOT/packaging/macos/Info.plist" "$APP/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $SHORT_VERSION" "$APP/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleVersion $BUILD_NUMBER" "$APP/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleGetInfoString AYN Thor Wi-Fi Fix v$VERSION" "$APP/Contents/Info.plist"
cp "$ROOT/packaging/macos/AppIcon.icns" "$APP/Contents/Resources/AppIcon.icns"
cp -R "$ROOT/packaging/macos/lproj/." "$APP/Contents/Resources/"
printf 'APPL????' > "$APP/Contents/PkgInfo"

echo "==> sign (ad-hoc)"
codesign --force --sign - --timestamp=none "$APP"
codesign --verify --deep --strict --verbose=2 "$APP"

echo "==> zip"
ZIP="$DIST/AYN_Thor_WiFi_Fix_${VERSION}_macos_universal.zip"
ditto -c -k --keepParent "$APP" "$ZIP"

echo "==> dmg"
STAGE="$BUILD/dmg"
mkdir -p "$STAGE"
cp -R "$APP" "$STAGE/"
ln -s /Applications "$STAGE/Applications"
DMG="$DIST/AYN_Thor_WiFi_Fix_${VERSION}_macos_universal.dmg"
hdiutil create -volname "$APP_NAME" -srcfolder "$STAGE" -ov -format UDZO "$DMG" >/dev/null

echo "==> checksums"
(cd "$DIST" && shasum -a 256 ./*.zip ./*.dmg | sed 's#  \./#  #' > SHA256SUMS)

echo
echo "Built:"
echo "  $APP"
echo "  $ZIP"
echo "  $DMG"
echo "  $DIST/SHA256SUMS"
