# macOS build (native port)

The `desktop/` tree builds the existing Windows executable and a native, universal macOS application from one source. The macOS host uses AppKit and WKWebView; the Go process still serves the existing eight-language UI over a loopback HTTP server with a random token and runs the same Android scripts and gates. The V4.3 module is never bundled.

## Requirements

- macOS 12 or later (Apple Silicon or Intel).
- Xcode Command Line Tools (`xcode-select --install`).
- Go 1.23 or later. On Homebrew: `brew install go`.
- Node.js only for the simulated UI test (`node ui-test.js`).
- `adb` at runtime: `brew install --cask android-platform-tools`, or the official Platform-Tools. No USB driver is required on macOS.

## Build

```sh
./scripts/build-macos.sh
```

Outputs in `dist/`:

- `AYN Thor Wi-Fi Fix.app` — universal (arm64 + x86_64), ad-hoc signed.
- `AYN_Thor_WiFi_Fix_<version>_macos_universal.zip`.
- `AYN_Thor_WiFi_Fix_<version>_macos_universal.dmg`.
- `SHA256SUMS`.

Override the release label for the artifact names:

```sh
VERSION=1.0.0-rc.3-macos.2 ./scripts/build-macos.sh
```

The script runs `go test ./...` and, when Node is present, `node ui-test.js`.

## Tests

```sh
cd desktop
go test ./...
go vet ./...
node ui-test.js
```

The Android gate lifecycle tests execute the device shell scripts against a Linux-root-owned fixture with GNU `stat`/`mv`; they are skipped on macOS with an explicit reason. Script syntax, embedded hashes, receipt parsing, ADB selection, logging, UI state and locale inventories still run. On Linux, run the lifecycle suite as root in a container with GNU coreutils.

Windows compilation is checked without cgo:

```sh
cd desktop
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o /tmp/ayn-thor.exe .
```

This verifies the shared source, not a device qualification. The published RC3 EXE remains the qualified Windows artifact.

## What the macOS app does

- Finds `adb` at `/opt/homebrew/bin/adb`, `/usr/local/bin/adb`, the Android Studio SDK, `PATH`, then `~/Downloads/platform-tools` (so a quarantined ZIP copy is a last resort).
- Ignores `emulator-*` transports and selects the single physical Thor by serial instead of relying on `adb -d`.
- Opens a native AppKit window with standard traffic lights, menus and confirmation sheets. External links open in the default browser; same-origin navigation is the only URL allowed inside WKWebView.
- Blocks window close and Cmd+Q while an operation or post-boot watch is active.
- Keeps the eight-language page selection and uses system-language menus via `Localizable.strings`.
- Writes sessions to `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/` (the `.app` bundle is signed and not a data directory). A standalone binary keeps `logs/` beside itself like the Windows portable build.
- Keeps the Mac awake during device operations and post-boot watches with `caffeinate`, and exits automatically after 15 minutes without UI polling when idle.
- Refuses to change device security, flash, install Magisk, or bundle the module. The exact `Thor_V43.zip` remains user-supplied and SHA-256 checked.

## Signing and Gatekeeper

The build uses an ad-hoc signature:

```sh
codesign --force --sign - --timestamp=none "dist/AYN Thor Wi-Fi Fix.app"
codesign --verify --deep --strict "dist/AYN Thor Wi-Fi Fix.app"
```

A downloaded ad-hoc app is not notarized. On first launch, use **right-click > Open** (or System Settings > Privacy & Security > Open Anyway). Do not disable Gatekeeper globally.

Notarization requires an Apple Developer ID and is intentionally not automated in this fork. With a Developer ID Application certificate:

```sh
codesign --force --options runtime --timestamp --sign "Developer ID Application: ..." "dist/AYN Thor Wi-Fi Fix.app"
ditto -c -k --keepParent "dist/AYN Thor Wi-Fi Fix.app" /tmp/app.zip
xcrun notarytool submit /tmp/app.zip --keychain-profile <profile> --wait
xcrun stapler staple "dist/AYN Thor Wi-Fi Fix.app"
```

Do not commit certificates, profiles, passwords or API keys.

## Qualification status

- Host build: PASS on macOS 26/27, arm64; the universal binary contains x86_64 and arm64.
- Native UI: PASS (AppKit window, menus, page, check action).
- ADB detection and physical-device selection: PASS with the reference Thor connected alongside an offline emulator.
- Read-only device gate: BLOCKED on the current test device because `adb shell` cannot find `su` (`/system/bin/sh: su: inaccessible or not found`). No write was attempted. The device still matches the exact .377 firmware, kalama, API 33, slot a.
- Install, removal and post-reboot verification on macOS: NOT QUALIFIED. They reuse the unchanged Android scripts but have not been exercised from a Mac host.
- Windows RC3 artifact: unchanged; the Windows cross-build is a compile check only.

Do not claim macOS device installation or recovery qualification without executing the full read-only gate and the authorized installation/removal path on the reference configuration.
