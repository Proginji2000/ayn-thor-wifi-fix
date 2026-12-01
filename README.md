# AYN Thor Wi-Fi Fix

[English](docs/community/en.md) · [Français](docs/community/fr.md) · [Español](docs/community/es.md) · [Deutsch](docs/community/de.md) · [简体中文](docs/community/zh-CN.md) · [日本語](docs/community/ja.md) · [한국어](docs/community/ko.md) · [Русский](docs/community/ru.md) · [README français](README.fr.md)

**Public prereleases: Windows v1.0.0-rc.3 · macOS v1.0.0-rc.3-macos.3 | Permanent Wi-Fi correction | Windows x64 · macOS 12+ (universal, native)**

Independent project addressing the intermittent Android Wi-Fi scanner stall. Install once on the reference configuration; the Magisk module then activates after boot without the desktop application. No claim of official AYN affiliation.

## Download
- [Release v1.0.0-rc.3](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3) — EXE, application ZIP, module, checksums and third-party notices.
- [Windows EXE](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/download/v1.0.0-rc.3/AYN_Thor_WiFi_Fix_v1.0.0-rc.3.exe)
- [Thor_V43.zip](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/download/v1.0.0-rc.3/Thor_V43.zip) — required exact module; do not unpack or repack.
- [macOS official prerelease — ZIP, DMG and SHA256SUMS](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (Apple Silicon and Intel). No source build required.
- **macOS source build (optional)**: build with `./scripts/build-macos.sh`; see [macOS build](docs/BUILD_MACOS.md). The app is ad-hoc signed and not notarized. Its **Dependencies** panel can download the pinned official Platform-Tools 37.0.3 for ADB (SHA-256 verified, staged, then replaced by two successive renames) and the exact `Thor_V43.zip` (SHA-256 checked).
- [Installation and restoration guide](docs/community/en.md)

The application ZIP does not embed the separate module. The Windows EXE is unsigned; the macOS app is ad-hoc signed and not notarized. See [release notes](docs/RELEASE_NOTES_RC3.md) for the Windows checksums and requirements.

## Compatibility and features
Only one AYN Thor was qualified: `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, slot a, existing Magisk 31.1, authorized ADB root, unlocked boot state (orange), SELinux Permissive, no other Magisk modules/global scripts. Do not change security settings to bypass checks.

**Host platforms:** Windows x64 (RC3) and macOS 12+ (universal native app, Apple Silicon and Intel). The macOS host keeps the same device-side scripts and gates.
- Guided ADB, USB, firmware and archive checks.
- Dependencies panel: pinned official ADB/Platform-Tools 37.0.3 (SHA-256, staged, replaced by renames) and module download with SHA-256; Magisk/root guidance only (no flash/root).
- Permanent correction and Wi-Fi stock restoration.
- Bounded 120-second post-boot stabilization and final read-only verification.
- Logs: `logs/session-*/` beside the Windows EXE; `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/` for the macOS app.
- Native macOS AppKit window, menus, confirmation sheets and external links in the default browser.
- Eight UI languages; newer help/messages FR/EN with English fallback.

RC2 installation and persistence verified in owner logs; RC3 stabilization accepted by the owner (raw RC3 log not supplied). RC3 device qualification is unchanged. Host-side, Go tests, simulated JS and the universal macOS build pass; the Android gate lifecycle tests require Linux root/GNU coreutils and are skipped on macOS. macOS device operations were exercised by the contributor; independent physical qualification remains outstanding. The official macOS packages passed [CI](https://github.com/Proginji2000/ayn-thor-wifi-fix/actions/runs/46716375697) and static artifact inspection. Other devices/builds, real boot failure recovery, prolonged stability and battery impact are unqualified. Do not combine the historical Manual Edition with Permanent.

## macOS (native port)
The `desktop/` tree builds both the existing Windows EXE and a native universal macOS app (AppKit + WKWebView). It keeps the eight-language UI and the exact Android scripts/gates, and never bundles the V4.3 module. The Dependencies panel downloads official Platform-Tools for ADB and the exact RC3 module with SHA-256 verification; Magisk 31.1/root remains a Thor-side prerequisite and the app does not flash or root. Build with `./scripts/build-macos.sh`; the ad-hoc signed app is in `dist/`. On first launch, macOS Gatekeeper requires right-click > Open. See [macOS build](docs/BUILD_MACOS.md).

## Documentation and support
- [Current release status](docs/V1_RELEASE.md) · [Firmware matrix](compatibility/firmware-matrix.json) · [Desktop sources](desktop/) · [macOS build](docs/BUILD_MACOS.md)
- [macOS release notes](docs/RELEASE_NOTES_MACOS.md) · [Host platform matrix](compatibility/host-platforms.json)
- [Historical technical evidence](docs/TEST_RESULTS.md) · [Permanent Edition](docs/PERMANENT_EDITION.md) · [Manual Edition](docs/MANUAL_EDITION.md) · [Recovery limits](docs/RECOVERY_GATE.md)
- [Community release history](docs/COMMUNITY_RELEASE.md) · [Development handoff](docs/HANDOFF.md) · [Upstream report](docs/UPSTREAM_REPORT.md)
- [Report an issue](https://github.com/Proginji2000/ayn-thor-wifi-fix/issues) — redact logs; do not upload device identifiers, firmware or boot images.

### AI-assisted installation support
You can give this repository to ChatGPT, Claude or another assistant that can read GitHub. Ask it to follow the [AI user support guide](docs/AI_USER_SUPPORT.md) step by step. It can help interpret diagnostics, but must stop on a mismatch and must not bypass checks or alter device security.

## Contributors and AI assistance
The project is maintained and physically tested by [Proginji2000](https://github.com/Proginji2000), with engineering assistance from ChatGPT (OpenAI) and Claude (Anthropic). The native macOS port was contributed by [izdat-sl4w](https://github.com/izdat-sl4w). See [contributors and development credits](CONTRIBUTORS.md) for their respective roles and the attribution limits. GitHub's commit-based Contributors panel does not capture all development assistance.

## License and attribution
[MIT](LICENSE) covers project-owned code and documentation only. The released firmware-derived module has separate [third-party notices](docs/THOR_V43_THIRD_PARTY_NOTICES.md); full vendor licensing and redistribution rights remain unverified. Apache-2.0 applies only to components covered by that license. See [license scope](docs/LICENSE_SCOPE.md). Publication does not establish third-party rights.

Reference: [JoelMomo/AYN-Thor-WiFi-Recovery](https://github.com/JoelMomo/AYN-Thor-WiFi-Recovery). No upstream affiliation implied.
