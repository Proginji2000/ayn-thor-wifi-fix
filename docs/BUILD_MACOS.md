# macOS build (native port)

The `desktop/` tree builds the existing Windows executable and a native, universal macOS application from one source. The macOS host uses AppKit and WKWebView; the Go process still serves the existing eight-language UI over a loopback HTTP server with a random token and runs the same Android scripts and gates. The V4.3 module is never bundled.

## Published application
Users do not need to build the app. Download the [official macOS prerelease](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (ZIP or DMG), verify SHA256SUMS and read [release notes](RELEASE_NOTES_MACOS.md) and [user guide](community/en.md). The requirements below are for developers building from source. Official CI: [run 46716375697](https://github.com/Proginji2000/ayn-thor-wifi-fix/actions/runs/46716375697). Independent physical qualification remains outstanding.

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
VERSION=1.0.0-rc.3-macos.3 ./scripts/build-macos.sh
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

Manual integration tests are behind the `manual` build tag and are not run in CI:

```sh
THOR_SERIAL=<serial> go test -tags manual -run TestLiveThorDiagnostic -v
go test -tags manual -run TestPinnedPlatformToolsDownload -v
```

`TestLiveThorDiagnostic` is read-only: it runs the app's diagnostic against the connected unit and accepts `ready` (clean stock, module absent) or `already_fixed` (installed and verified). `TestPinnedPlatformToolsDownload` downloads the pinned Platform-Tools archive into a temporary directory, verifies the SHA-256, extracts it into a staging directory and runs the staged `adb version`; it never writes to the app support directory or the device.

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
- Provides a **Dependencies** panel: official Platform-Tools download for ADB, exact RC3 `Thor_V43.zip` download with SHA-256, and Magisk/root guidance. It never installs Magisk, roots or flashes.
- Writes sessions to `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/` (the `.app` bundle is signed and not a data directory). A standalone binary keeps `logs/` beside itself like the Windows portable build.
- Keeps the Mac awake during device operations and post-boot watches with `caffeinate`, and exits automatically after 15 minutes without UI polling when idle.
- Refuses to change device security, flash, install Magisk, or bundle the module. The exact `Thor_V43.zip` remains user-supplied and SHA-256 checked.

## Dependencies panel

The app's **Dependencies** section can:

- download the pinned official Platform-Tools 37.0.3 (`platform-tools_r37.0.3-darwin.zip`, SHA-256 `df21339b9371fef9b19264404338dc686f59a88a1dce634b963da344909001d6`) into a staged directory under `~/Library/Application Support/AYN Thor Wi-Fi Fix`, verify the ZIP SHA-256, validate `adb version`, and replace `platform-tools` only after validation, by two successive renames (not a global transaction); the previous install is restored if the second rename fails. The app prefers this adb, so Homebrew is not required;
- download the exact RC3 `Thor_V43.zip` into `~/Downloads` and verify its SHA-256 before use;
- link to official Magisk and state that Magisk 31.1 plus authorized root remain Thor-side prerequisites. The app never installs Magisk, roots, flashes or changes SELinux; those remain explicit user actions outside the app.

Both downloads are host-side and never write to the Thor. The dependency log and errors are shown in the panel. Unit tests cover the Platform-Tools ZIP extraction, module SHA-256 rejection and endpoint guards; the simulated UI test covers the eight dependency locale inventories.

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
- Native UI: PASS (AppKit window, menus, page, check action, dependency panel).
- CI: the macOS workflow runs on `macos-15-intel` (macOS 15 Intel; avoids the constrained arm64 hosted-runner queue). The retired `macos-13` label is no longer used.
- Dependency downloads: PASS in unit tests with local fixtures (pinned Platform-Tools ZIP extraction, staged `adb version` validation, bad-SHA rejection, preservation of an existing install, module SHA-256 rejection); the live official endpoints are not re-downloaded by CI.
- Manual integration tests: pinned Platform-Tools 37.0.3 download/SHA/staged `adb version` PASS; read-only Thor diagnostic on the macOS contributor's connected unit PASS (state `ready`, clean stock, module absent; no writes).
- ADB detection and physical-device selection: PASS with the reference Thor connected alongside an offline emulator.
- Device state on the macOS contributor's unit: Magisk 31.1 active, SELinux Permissive, no other Magisk modules/global scripts, exact stock Wi-Fi hashes and PCI auto. The app's Check/install/post-reboot flow was exercised manually after the device was brought to the reference state; this is contributor-reported, not an independent qualification.
- macOS install/removal and post-reboot verification: exercised on the macOS contributor's unit; this is not a new independent-device qualification. The app's dependency panel does not change the device gates.
- Windows RC3 artifact: unchanged; the Windows cross-build is a compile check only.

Do not claim macOS device installation or recovery qualification without executing the full read-only gate and the authorized installation/removal path on the reference configuration.
