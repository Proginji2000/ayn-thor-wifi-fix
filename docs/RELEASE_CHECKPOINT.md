# Consolidated release gates — 2026-11-28

**Owner reference evidence: PASS for exact binary reconstruction, historical runtime correction, and RC4 storage lifecycle. Public installation: NO-GO.**

This is a current-state checkpoint, not an installation guide. The detailed history remains in COMMUNITY_RELEASE.md and HANDOFF.md. The firmware matrix is authoritative for machine-readable qualification scope.

| Lot | Verified | Remaining exit gate |
|---|---|---|
| A — Reproducible build | Exact owner JAR/DEX/ODEX/VDEX, isolated replay and identical V4.3 ZIP | Independent clean host, dependency provenance, independent compatible device |
| B — Manual, authorized root | Linux 16/16 synthetic scenarios and real payload lifecycle; Android inert 8/8; owner stock storage cycle 9/9 ordered markers; original RC1 restored | Clean host-to-device input staging, independently verified final installation/activation and rollback on a compatible independent device; interruption handling and explicit recovery plan |
| C — Manual, native without Magisk | Historical RC1 private activation; native launcher line-oriented dispatch and discarded response established | Supported vendor execution contract and independent install/uninstall qualification; RC3 remains blocked |
| D — Permanent | Exact V4.3 owner lifecycle, automatic health commitment, strict installed preflight, exact rebuilt ZIP | Stock preflight, ownership-aware rollback review, recovery readiness, independent compatible device; no mixed-module support |
| E — Release | Eight documentation drafts, initial static review | Independent security review, licensing and dependency inventory, private vendor coordination, translation review and explicit release approval |

## Stop repeating reference-device tests

Do not repeat the same build, ART compilation, scans, reboot, or storage lifecycle solely to accumulate PASS results. A changed binary, new input path, previously untested failure mode or independent environment justifies new testing.

## Current owner state

The last reported RC4 storage cycle completed successfully with the permanent module disabled and stock Wi-Fi. Original Manual files were restored. The storage workspace and activation exclusion lock were deliberately retained. Normal reactivation of the previously qualified V4.3 module and reboot are appropriate after successful completion; confirm installed-mode preflight after the health commit. This final reactivation has not yet been observed for the latest session.

## Bounded remaining work

1. Owner restores normal V4.3 use and records the existing read-only preflight once. No Manual launcher while V4.3 is active.
2. Develop clean-input staging offline, with strict hashes, no overwrite, explicit transaction states and independent final-state verification. Do not treat the owner storage-cycle controller as a clean installer. Do not implement a new privilege mechanism.
3. Review Permanent recovery and rollback and all source/dependency licenses. Obtain supported vendor recovery and native-execution documentation. No forced power loss or new flash merely for evidence.
4. Recruit one consenting independent compatible tester, with verified recovery and exact prerequisites; group only genuinely untested paths into a bounded session. Owner reference results do not authorize that session.
5. Make separate release decisions for each edition. Do not conflate an authorized-root Manual workflow with the no-Magisk objective.

No APK, proprietary binaries, raw logs, private scripts or detailed vendor implementation have been added by this checkpoint. No device action was performed by this documentation update.


## RC4 — Clean PC staging and interruption classifier
RC4 clean PC input staging and interruption classification (2026-11-28): private thor-rc4-pc-stage.py SHA256 559e04532d77953721715bf1c53fc1207772bb370e32e793393114c87cf52ba1 created. Actual prior offline core, storage controller and preflight hashes checked; core loads exact RC3 templates and pinned five-file manifest. New private host workspace, regular files only, no hardlinks/symlinks, exact inventory/modes/hashes, fsync file/directory, intent journal with directory identity, no-clobber rename and commit record. Read-only classifier distinguishes PREPARED_NOT_PUBLISHED, PUBLISHED_NOT_ACKNOWLEDGED, COMMITTED_VERIFIED and BLOCKED_AMBIGUOUS; no automatic recovery. Python compilation and final-version Linux tests 14/14 PASS with actual RC3 Worker/Enable and synthetic ART bytes, including three subprocess abrupt exits via os._exit at before-rename, after-rename and after-commit checkpoints, corruption/missing/extra/mode/symlink/dual-state/journal/commit/input/destination rejection. Extra CLI test using local candidate JAR and invalid synthetic ODEX/VDEX rejected (RC1, input hash). Real complete bundle not available here. Owner next single offline invocation with exact real triplet prepares ready tree and validates it in a separate interpreter; that real path is NOT_RUN here. This is host staging, not an Android installer or a complete recovery engine. Android transfer, live clean install, power-loss durability, and automatic interruption recovery remain unqualified. No device operations, privilege changes, activation or proprietary source publication. Owner V4.3 restoration after previous stock cycle still not reported. Native no-Magisk blocked; public release NO-GO.


## RC4 — Real PC staging PASS / USB staging bench prepared
RC4 real PC staging PASS (2026-11-28): owner supplied verified script SHA, 14/14 scenarios including three abrupt process exits, REAL_PC_STAGING_PASS and separate-process verification PASS. No device access. Prepared private thor-rc4-usb-stage.py SHA256 56dae2e8c5f0a5888cf21fe53ce800e54393b3e7d85102b7563256431f640361. Loads four exact hash-verified host helpers, validates committed real PC stage against pinned hashes, freezes inputs in fresh local private tree. Requires previously restored V4.3 installed preflight and legacy snapshot. USB transfer via existing ADB shell account only to fresh shell-owned mode-700 workspace; no root writes, no execution of transferred files, no live Manual changes or mounts. Separate remote inventory, owner, mode, link count and hash checks, five pull-back byte comparisons and final remote verification; existing read-only root snapshots and preflight before/after. Local actual checks: Python compilation, all four dependency hashes, rendered verifier synthetic positive and four negative cases (corrupt, mode, extra, symlink), path parser one positive/three negative, creation shell syntax. No end-to-end mocked ADB or Android USB test executed here. Windows ADB UNC path handling, actual Toybox stat format and transfer are to be qualified. Remote staging is retained; no automatic cleanup. Next single owner invocation with prior committed PC workspace real/ and V4.3 active after normal restoration. USB staging is not a live installer; root-owned import, clean device installation and recovery remain unqualified. Native no-Magisk BLOCKED, public release NO-GO. No proprietary sources or private script published.


## RC4 — Owner USB roundtrip PASS
RC4 owner USB staging PASS (2026-11-28): exact USB controller hash verified; latest owner run reports installed preflight-before RC0, snapshot-before RC0, exclusive shell workspace creation, five absent/push/mode checks RC0, USB_REMOTE_TREE_PASS, five pull operations RC0, final remote check RC0, USB_ROUNDTRIP_PASS, snapshot-after and installed preflight-after RC0, V43_AND_LEGACY_MANUAL_UNCHANGED_PASS. This establishes owner V4.3 restored and the exact five-file USB roundtrip on tested configuration. Earlier LEGACY_LOCK stop is historical; intervening exact lock identity and second failed attempt reason not independently established. Trailing shell syntax error after the PASS report does not invalidate completed test. Remote staging retained; treat as untrusted mutable input for any later import and reverify exact inventory and hashes. No live installation, privileged import, activation or clean-device qualification occurred. Next integrate protected import using previously authorized root, exclusive isolated staging and independent postconditions; offline test before any physical trial. Avoid repeated reference-device cycles; keep V4.3 active. Native no-Magisk remains blocked; public release NO-GO.
