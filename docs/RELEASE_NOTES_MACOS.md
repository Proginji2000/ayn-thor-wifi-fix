# macOS release notes — v1.0.0-rc.3-macos.3

Native macOS host port of AYN Thor Wi-Fi Fix. The device-side correction, Magisk module gate, 120-second stabilization and stock restoration are unchanged. This is a new host, not a new device patch.

## Published release and provenance
- [Official prerelease](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3).
- Source/tag: `c1243f11d44c45101baeccf74dba2844d0c9717e`; [official CI](https://github.com/Proginji2000/ayn-thor-wifi-fix/actions/runs/46716375697) PASS.
- ZIP/DMG integrity and static inspection PASS; published asset digests match the qualified values. Independent physical qualification remains outstanding.
- SHA-256 values and the unchanged Windows RC3 reference are recorded in [V1 release status](V1_RELEASE.md).

## Assets

- `AYN_Thor_WiFi_Fix_1.0.0-rc.3-macos.3_macos_universal.zip` — universal app (arm64 + x86_64), ad-hoc signed.
- `AYN_Thor_WiFi_Fix_1.0.0-rc.3-macos.3_macos_universal.dmg` — same app in a disk image.
- `SHA256SUMS`.

The V4.3 module is **not bundled**. The app can download the exact RC3 `Thor_V43.zip` and verify its SHA-256; you can also place it in Downloads yourself. Do not unpack or repack it.

## Requirements

- macOS 12 or later, Apple Silicon or Intel.
- `adb` from Homebrew, the official Platform-Tools, or the app's **Dependencies** panel (official Platform-Tools download into `~/Library/Application Support/AYN Thor Wi-Fi Fix/platform-tools`). No USB driver is required.
- The same reference console: `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, slot a, Magisk 31.1 installed, authorized ADB root, unlocked boot state (orange), SELinux Permissive, no other Magisk modules/global scripts.
- The exact `Thor_V43.zip` in Downloads or selected in the advanced field; the Dependencies panel can download it with SHA-256 verification.

Do not change security settings to bypass a failed check.

## Host changes

- Native AppKit window, standard menus, native confirmation sheets, external links in the default browser and a Dock icon; the eight-language UI and language selector are preserved.
- macOS log location: `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`.
- ADB discovery for Homebrew, Android Studio and official Platform-Tools; emulator transports are ignored and the physical Thor is selected by serial.
- Window close and Cmd+Q are blocked during an operation or post-boot watch.
- `caffeinate` keeps the Mac awake during device operations and post-boot watches; an idle app exits after 15 minutes without UI polling.
- Universal binary; ad-hoc signature; no notarization in this build.
- **Dependencies panel**: pinned official Platform-Tools 37.0.3 with SHA-256, staged extraction, `adb version` validation and replacement by two successive renames (not a global transaction; the previous install is restored if the second rename fails); exact RC3 module download with SHA-256; dependency log; and a link/explanation for the Magisk 31.1 + root prerequisite. The app never installs Magisk, roots or flashes.

## Validation

Contributor-reported tests on 2026-11-30 and 2026-12-01:

- Host build, universal `lipo`, bundle assembly, ad-hoc `codesign --verify`: PASS.
- Full local suite on 2026-12-01: `go test ./... -count=1`, `go vet ./...`, `node ui-test.js`, Windows amd64 cross-build, universal arm64/x86_64 build, `codesign --verify` and ZIP/DMG checksums PASS.
- Native AppKit window, menus, page load, read-only Check action and dependency panel: PASS. Eight-language inventory: PASS in the simulated UI test.
- Dependency download logic: PASS in unit tests with local fixtures (pinned Platform-Tools ZIP SHA-256, staged `adb version` validation, existing-install preservation on bad SHA or validation failure, module SHA-256 rejection); the live official endpoints are not re-downloaded by CI.
- Manual integration tests: pinned Platform-Tools download/validation PASS; read-only Thor diagnostic PASS on the macOS contributor's connected unit (`ready`, clean stock, module absent; no writes).
- ADB discovery and physical-device selection with an offline emulator present: PASS.
- Device state on the macOS contributor's unit after manual setup: Magisk 31.1 active (`magisk -V` = 31100, `su` root), SELinux Permissive, no other Magisk modules/global scripts, exact stock Wi-Fi hashes, PCI `auto`, slot a. The app's Check/install flow was exercised manually; the permanent fix was installed and verified.
- This is the macOS contributor's unit, not a new independent-device qualification. The dependency panel is host-side and does not change the device gates.
- Android gate lifecycle Go tests require Linux root and GNU coreutils; they are skipped on macOS with an explicit reason. Syntax, hashes, receipts, ADB selection, logging, dependency downloads and simulated UI tests pass.
- The Windows RC3 EXE is unchanged. The Windows cross-build is a compile check, not a device test.

## Follow-up in .3

- Platform-Tools is pinned to 37.0.3 with SHA-256 `df21339b9371fef9b19264404338dc686f59a88a1dce634b963da344909001d6`; the ZIP is verified before extraction, extraction is staged, `adb version` is validated, and the existing install is preserved until the replacement succeeds (two successive renames, not a global transaction; the previous install is restored if the second rename fails).
- The macOS CI runner is `macos-15-intel` (macOS 15 Intel), avoiding the constrained arm64 hosted-runner queue; the retired `macos-13` label is no longer used.
- `V1_RELEASE.md` and `AI_USER_SUPPORT.md` now describe the contributor-unit macOS flow separately from independent qualification; the host matrix is aligned.
- `CONTRIBUTORS.md` credits the macOS contributor and the AI assistance; the macOS contributions in the pull request are provided under the project's MIT license.
- Manual integration tests (behind the `manual` build tag): pinned Platform-Tools 37.0.3 download/SHA/staged `adb version` PASS; read-only Thor diagnostic on the macOS contributor's connected unit PASS (`ready`, clean stock, module absent; no writes).
- The Windows RC3 EXE and the Android module remain unchanged.

## Evidence levels

| Level | What it covers | Status |
|---|---|---|
| Continuous integration | Go tests and vet, simulated UI tests, universal build, ZIP/DMG generation on a hosted macOS runner | PASS on the audited commit; the live Platform-Tools and module endpoints are not downloaded by CI |
| macOS contributor's tests | Native window, read-only Check, installation and post-reboot verification on the contributor's own Thor, after manual Magisk/root setup | Reported by the contributor, not independently reproduced |
| Independent qualification | A second unit or tester reproducing the macOS flow, failed-boot recovery, long-term stability | **Outstanding** |
| Windows RC3 | Original reference-device qualification of the published EXE | Unchanged |

## Limits

- The app is ad-hoc signed and not notarized: first launch needs right-click > Open, or an explicit Privacy & Security approval. No Apple Developer credentials are included.
- Native menus and alert buttons follow the macOS system language; the page keeps its own eight-language selector.
- The app is not sandboxed or intended for the Mac App Store (it launches `adb` and reads a user-selected archive).
- Magisk 31.1/root is not automated: the app links to official Magisk and explains the device-side prerequisite, but never installs Magisk, roots, flashes or changes SELinux.
- Long-term stability, battery impact, failed-boot recovery and other devices were not qualified on macOS or Windows by this change.
- Do not combine the historical Manual Edition with Permanent.

## Verify

```sh
cd dist
shasum -a 256 -c SHA256SUMS
codesign --verify --deep --strict "AYN Thor Wi-Fi Fix.app"
```

Hashes are regenerated by `./scripts/build-macos.sh`; use the `SHA256SUMS` shipped with the assets.

## Acknowledgements

The native macOS port is the work of **izdat-sl4w**, who contributed it to this project under the MIT license. Thank you for:

- the native AppKit and WKWebView integration;
- the universal Apple Silicon and Intel build;
- the Dependencies panel (pinned Platform-Tools and verified module download);
- the ZIP and DMG packaging;
- the macOS continuous integration;
- testing on your own Thor and documenting it candidly;
- the quick and thorough handling of the review feedback.

The contributor declared AI assistance (DeepSeek V4.1 Flash via OpenCode); see `CONTRIBUTORS.md`.

## License

MIT for project-owned code and documentation. The firmware-derived V4.3 module has separate third-party notices and unverified redistribution rights; it is not part of these assets.
