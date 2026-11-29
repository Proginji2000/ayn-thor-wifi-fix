# AYN Thor Wi-Fi Fix v1.0.0 RC3 — qualified reference build

Public prerelease, 28 November 2026. The exact tested RC3 executable is unchanged.

## Download and use
Download the Windows EXE (or extract the qualified application ZIP) and the separate, unchanged Thor_V43.zip. Place the module in Downloads or select it in advanced options. Read the [English guide](https://github.com/Proginji2000/ayn-thor-wifi-fix/blob/main/docs/community/en.md) or [guide français](https://github.com/Proginji2000/ayn-thor-wifi-fix/blob/main/docs/community/fr.md). Install official Android Platform-Tools, connect a single authorized USB device, then run Check. Follow the application prompts. No Python is required for the Windows installer.

## What's included
- Windows x64 portable installer: guided prerequisite checks, install and stock Wi-Fi restoration, live journal, portable technical logs.
- Automatic 120-second read-only stabilization and final check; no automatic repeated mutation.
- Permanent Magisk module 4.3-rc1; separate exact archive, no PC needed after installation.
- Sources, qualification report, checksums, Apache-2.0 text and third-party attribution.

## Compatibility and qualification
Only Thor_V1.0.0.377_20260206_165408_user (kalama, Android 13/API 33), slot a, existing Magisk 31.1, authorized ADB root, unlocked boot state (orange), SELinux Permissive, no other Magisk modules/global scripts. Never change security settings to bypass a refusal. Back up data and establish an independent recovery path before installing. No root onboarding, flashing or partition restoration by this installer. Do not combine Manual and Permanent editions. EXE unsigned.

RC2 install and persistence supported by owner logs; RC3 physical stabilization accepted by owner (raw RC3 log not supplied). 31 Go tests with race detector, vet, simulated JS and Windows cross-build PASS. Other hardware/builds/slots, OTA, actual failed-boot recovery, long-term stability and battery impact unqualified.

## SHA-256 (GitHub asset metadata verified)
| Asset | SHA-256 |
|---|---|
| AYN_Thor_WiFi_Fix_v1.0.0-rc.3.exe | `50a5149544962fe3b571671826f4ddf9f200f6b7e5c07c911aa46e61dd87c0c7` |
| AYN_Thor_WiFi_Fix_v1.0.0-rc.3-qualified.zip | `76e8699b9504bd469c9dd49221f3a96f6018cc1d5a97f97c933b202fdf289204` |
| Thor_V43.zip | `166542683ca4814ac547d7315bdb31af2880556846b58c6d1fe0e372b53b4f35` |

## Development credits
Maintained and physically tested by Proginji2000, with AI-assisted engineering from ChatGPT (OpenAI) and Claude (Anthropic). See [detailed contributor credits](https://github.com/Proginji2000/ayn-thor-wifi-fix/blob/main/CONTRIBUTORS.md). No change to the qualified executable, module or historical commit authorship.

## Licenses and support
MIT covers project-owned code/documentation; third-party firmware-derived components retain their respective rights. See the accompanying THOR_V43_THIRD_PARTY_NOTICES.md and Apache-2.0 license text. Full third-party provenance and redistribution rights remain unverified. Independent project, not an official AYN release. Share only redacted logs through issues. Current documentation: https://github.com/Proginji2000/ayn-thor-wifi-fix .
