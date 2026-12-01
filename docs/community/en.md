# AYN Thor Wi-Fi Fix — Community guide

[English](en.md) · [Français](fr.md) · [Español](es.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Русский](ru.md)

**Public prerelease v1.0.0-rc.3 — tested on one reference console.** [Download](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3).

**macOS 12+:** Download the [official universal prerelease](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (ZIP or DMG, Apple Silicon/Intel), verify it against SHA256SUMS and consult the [macOS release notes](../RELEASE_NOTES_MACOS.md). No build or USB driver is required. The app is ad-hoc signed, not notarized. The Dependencies panel supplies verified Platform-Tools and the exact separate module. The contributor exercised the device flow; independent physical qualification remains outstanding. The Windows-specific instructions below apply to the EXE; on Mac use the native app, the same compatibility checks and the app's prompts. Stop on any failed check. Logs: `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`.

## Before starting
Back up your data and ensure an independent recovery path. Only firmware `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, slot a, Windows x64, existing Magisk 31.1 with authorized ADB root, unlocked boot state (orange), SELinux Permissive and no other Magisk modules/global scripts were tested. Other devices, builds, slots and OTA updates are not qualified. Do not change security settings to bypass a refusal. Rooting, flashing and actual failed-boot recovery are outside this guide.

## Installation and verification
1. Download the EXE and unchanged `Thor_V43.zip` from the release. Review the notices and checksums. The qualified ZIP also contains the Windows executable and documentation; extract it before use.
2. Install official [Android Platform-Tools](https://developer.android.com/tools/releases/platform-tools), extract them to Downloads or configure PATH. Use an appropriate [USB driver](https://developer.android.com/studio/run/oem-usb) if required.
3. Enable [USB debugging](https://developer.android.com/studio/debug/dev-options). Connect one device with a data cable, authorize your trusted PC and grant the existing [Magisk](https://github.com/topjohnwu/Magisk/releases) root request.
4. Put Thor_V43.zip in Downloads or select its path in advanced options. Do not extract or repack it. Run the EXE from a writable folder and click Check. Stop if any check fails; use the contextual guide.
5. If stock Wi-Fi is verified, choose the offered correction and confirm. Reboot normally only when requested. Keep the program open until automatic verification finishes.
6. If the patch is already active, no installation is needed. During a verified pending boot, wait for the 120-second countdown and final check. A successful result is “Wi-Fi already fixed”. The permanent module works without the PC after installation.

## Restoration and support
Use the application's restore action when offered, confirm and follow its reboot/verification prompts. This restores Wi-Fi, not root or boot partitions. Do not combine Manual and Permanent editions. Never clear `pending` manually or retry a failed mutation automatically. If verification fails, stop and report the redacted logs in `logs/session-*/` beside the EXE. Remove serials, boot IDs, SSIDs, BSSIDs, addresses and personal data. Do not attach firmware binaries or boot images to issues. Actual failed-boot recovery, prolonged stability and battery impact are unqualified.

## AI-assisted help
Share the repository with an AI assistant that can read GitHub, and ask it to follow [AI user support](../AI_USER_SUPPORT.md). It can guide you through checks and interpret redacted diagnostics; it must stop on any mismatch. No rooting, security changes or bypasses.

## Distribution
The Windows EXE is unsigned. The module is available as a release asset; full third-party licensing remains unverified. MIT covers project-owned code and documentation, not the entire firmware-derived payload. See the third-party notices. Local bundle generation is not yet qualified for general use.

[Compatibility matrix](../../compatibility/firmware-matrix.json) · [Release status](../V1_RELEASE.md) · [Third-party notices](../THOR_V43_THIRD_PARTY_NOTICES.md) · [Manual Edition history](../MANUAL_EDITION.md)
