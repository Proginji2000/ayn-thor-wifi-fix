# V1 release preparation — 2026-11-28

## Status
Owner v0.4 acceptance: PASS (reported). V1 candidate: local automated tests PASS; physical UI acceptance pending. Public autonomous installation: NO-GO. One exact .377 reference device, slot a, Magisk 31.1 already installed. No partition writes by this installer. Do not combine Manual and Permanent editions.

## Evidence
- Owner reports restored Wi-Fi, automatic reboot detection, 120-second countdown completion and ready state. Raw Windows log not yet supplied. No claim of independent confirmation, long-term stability, actual failed-boot recovery or battery qualification.
- Local v0.4 archive: Go tests (21), go vet and simulated JavaScript UI tests rerun successfully. The separate Thor_V43.zip archive passed ZIP integrity and matches expected SHA-256 `166542683ca4814ac547d7315bdb31af2880556846b58c6d1fe0e372b53b4f35`. Contains firmware-derived JAR/ODEX/VDEX; not approved for redistribution.
- Local V1 candidate: contextual help for the four checks and visible log path. Go tests, go vet, JavaScript fixtures and Windows amd64 cross-build PASS. Native Windows/Thor execution of changed UI NOT_RUN. Candidate source and executable are local artifacts, not yet committed or published.

## Prerequisites and setup
1. On Windows, obtain official [Android SDK Platform-Tools](https://developer.android.com/tools/releases/platform-tools). Extract platform-tools into Downloads or configure PATH. Use an appropriate [USB driver](https://developer.android.com/studio/run/oem-usb) if needed.
2. Enable [developer options and USB debugging](https://developer.android.com/studio/debug/dev-options), connect a data-capable USB cable, unlock the Thor and approve only the trusted PC. Disconnect other ADB devices.
3. Exact supported build: Thor_V1.0.0.377_20260206_165408_user, slot a; [Magisk](https://github.com/topjohnwu/Magisk/releases) 31.1 already installed and ADB root authorized. No additional Magisk modules or global scripts. Do not root, unlock or weaken security solely to bypass a failed gate. Initial rooting and real boot-failure recovery are outside the qualified scope.
4. Supply the exact privately prepared Thor_V43.zip in Downloads, or select its path in advanced options. The installer verifies its SHA-256. No download or redistribution of proprietary payload is offered; a repeatable end-to-end local generation path remains a public release gate.
5. Run diagnostics. Stop on incompatibility. After confirmed installation/removal preparation, reboot normally, leave the installer running and allow automatic post-boot verification. Restore Wi-Fi means removing the fix, not undoing root or restoring partitions.

## Logs
Technical logs reside in `logs/session-*/` beside the executable in RC2 (RC1 used the user profile). Review/redact device IDs, network data and paths before sharing; no raw logs in Git.

## Release gates
- Test V1 contextual help, failure states and log path on Windows with the reference Thor; no repeat installation is needed for UI-only checks if core source remains identical.
- Publish source and checksummed unsigned Windows executable only after review. Do not publish Thor_V43.zip or derived firmware binaries without permission. Provide qualified local generator before claiming standalone availability.
- Preserve historical evidence; retain unqualified battery, extended use, independent device, recovery and translation limitations. New help is French/English with English fallback for other UI locales.

## RC2 — 2026-11-28
RC1 physical UI evidence: four prerequisite checks, disconnected diagnosis, guide and displayed log path passed. The supplied diagnostic output reports MANUAL=ABSENT, RETIRED=VERIFIED and CLEAN_STOCK_PASS. The clean stock gate requires the permanent module absent and original hashes/mounts; this is inconsistent with an assumption of an active module at that instant. Cause of the state transition is unknown. Do not claim a detection failure or reinstall automatically. RC2 locally built: portable logs beside the executable, no fallback, redirected directory rejection, result.txt summary, single guide numbering, explicit stock versus active message, corrected internal Installed flag. 26 top-level Go tests including five simulated diagnostic cases, go vet, JS fixtures and Windows amd64 cross-build passed. Windows test binary compiled but not executed. Android scripts and permanent.go identical to RC1. Physical RC2 verification pending. No proprietary module or raw logs committed; release remains unpublished.

## RC2 physical diagnosis — 2026-11-28
Owner screenshots validate the portable log path, single guide numbering, contextual help, disconnected and connected checks. Independent read-only ADB root diagnostic returned RC0, Magisk 31.1/31100, exact .377 firmware slot a, boot completed, empty active module directory in both root and init views, no modules_update directory, and all three exact stock hashes in init and system_server views. RC2 ready/stock diagnosis is correct for this measured state. The reason for absence following earlier owner-reported success remains unknown; no evidence of spontaneous removal. Next: one controlled RC2 installation from exact stock, preserve staging and post-reboot receipts, then reopen and recheck after a separate normal reboot. Do not infer persistence from Wi-Fi connectivity alone. Public release remains gated.
