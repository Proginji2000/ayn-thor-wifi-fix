# Thor_V43.zip — Third-party provenance and attribution

## Scope

This notice accompanies the exact Thor_V43.zip module (4.3-rc1), prepared for AYN Thor firmware Thor_V1.0.0.377_20260206_165408_user, slot a. SHA-256: 166542683ca4814ac547d7315bdb31af2880556846b58c6d1fe0e372b53b4f35.

## Attribution

- Android Open Source Project (AOSP) and its contributors: the underlying Android Wi-Fi framework and related open-source components. AOSP source: https://android.googlesource.com/platform/packages/modules/Wifi/ . License information: https://source.android.com/docs/setup/contribute/licenses .
- AYN and the relevant firmware suppliers: the device-specific firmware from which the Wi-Fi artifacts were obtained.
- Qualcomm Technologies and other applicable rights holders: the JAR contains class definitions in the vendor.qti.hardware.wifi namespace. The exact authorship, copyright statements and applicable licenses of those definitions have not been established.
- Magisk / John Wu and contributors: the separate root/module platform used by this project, https://github.com/topjohnwu/Magisk . Magisk itself is not included in this archive.
- AYN Thor Wi-Fi Fix project: the guarded module scripts, integration work, and targeted correction to the Wi-Fi parser; the JAR and associated ART ODEX/VDEX artifacts are modified/generated firmware-derived files, not unmodified official AOSP or AYN binaries.

All third-party rights remain with their respective holders. This is an independent project, not endorsed by AYN, Qualcomm, Google or the Magisk project.

## License scope and limitations

Apache License 2.0 applies to portions actually licensed under Apache-2.0; its text is available at https://www.apache.org/licenses/LICENSE-2.0.html . This notice does not license, relicense or establish permission for other third-party components. No complete component-level license inventory or original firmware NOTICE has been established. Attribution alone is not a substitute for any required permission or original license/notice obligations. The project does not claim that the entire module is Apache-2.0 licensed.

## Technical scope

Use only on the exact qualified reference configuration; other devices, firmware/slots and actual failed-boot recovery are not qualified. Do not use to bypass compatibility or security checks. Keep the original ZIP unchanged because the Windows installer verifies its exact SHA-256. See docs/V1_RELEASE.md for details.

Rights holders can contact the repository maintainer via GitHub to provide applicable notices, provenance corrections or raise distribution concerns.
