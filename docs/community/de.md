# AYN Thor Wi-Fi Fix — Benutzerhandbuch

[English](en.md) · [Français](fr.md) · [Español](es.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Русский](ru.md)

**Öffentliche Vorabversion v1.0.0-rc.3 — auf einer Referenzkonsole getestet.** [Download](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3).

**macOS 12+:** Lade die [offizielle universelle Vorabversion](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (ZIP oder DMG, Apple Silicon/Intel) herunter, prüfe SHA256SUMS und lies die [macOS-Hinweise](../RELEASE_NOTES_MACOS.md). Kein Build oder USB-Treiber erforderlich. Die App ist ad-hoc signiert, nicht notarisiert. Der Bereich Abhängigkeiten liefert geprüfte Platform-Tools und das separate exakte Modul. Gerätetests wurden vom Beitragenden berichtet; unabhängige physische Qualifikation steht aus. Die folgenden Windows-Schritte gelten für die EXE; auf Mac die native App, dieselben Kompatibilitätsprüfungen und ihre Hinweise verwenden. Bei Fehler stoppen. Logs: `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`.

## Voraussetzungen
Daten sichern und einen unabhängigen Wiederherstellungsweg sicherstellen. Getestet wurden nur `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, Slot a, Windows x64, vorhandenes Magisk 31.1 mit autorisiertem ADB-Root, entsperrter Bootzustand (orange), SELinux Permissive und keine weiteren Magisk-Module/globalen Skripte. Andere Geräte, Firmware, Slots und OTA sind nicht qualifiziert. Sicherheitseinstellungen nicht zur Umgehung einer Ablehnung ändern. Root-Einrichtung, Flashen und echte Bootfehler-Wiederherstellung sind nicht Teil dieses Leitfadens.

## Installation
1. EXE und unveränderte `Thor_V43.zip` herunterladen. Hinweise und Prüfsummen beachten. Anwendungs-ZIP vor dem Start entpacken.
2. Offizielle [Android Platform-Tools](https://developer.android.com/tools/releases/platform-tools) nach Downloads entpacken oder PATH konfigurieren. Bei Bedarf passenden [USB-Treiber](https://developer.android.com/studio/run/oem-usb) installieren.
3. [USB-Debugging](https://developer.android.com/studio/debug/dev-options) aktivieren, eine Konsole per Datenkabel anschließen, vertrauenswürdigen PC und vorhandenen [Magisk](https://github.com/topjohnwu/Magisk/releases)-Root autorisieren.
4. Thor_V43.zip in Downloads ablegen oder Pfad in erweiterten Optionen wählen; nicht entpacken oder neu packen. EXE in einem beschreibbaren Ordner starten und Konsole prüfen. Bei Ablehnung abbrechen.
5. Bei bestätigtem Original-WLAN Korrektur auswählen und bestätigen. Erst bei Aufforderung normal neu starten und Anwendung bis zur automatischen Prüfung geöffnet lassen.
6. Ist der Patch aktiv, nicht erneut installieren. Bei Stabilisierung 120 Sekunden und abschließende Prüfung abwarten. Das Modul funktioniert danach ohne PC.

## Wiederherstellung und Support
Angebotene WLAN-Wiederherstellung auswählen, bestätigen und Anweisungen befolgen. Root und Bootpartitionen werden nicht wiederhergestellt. Manual und Permanent nicht kombinieren; `pending` nicht manuell löschen. Bei Fehler abbrechen. Nur anonymisierte Protokolle aus `logs/session-*/` neben der EXE teilen; Kennungen, SSID, BSSID und persönliche Daten entfernen. Keine Firmware oder Boot-Images an Issues anhängen. Echte Bootfehler-Wiederherstellung, Langzeitstabilität und Akkuverbrauch sind nicht qualifiziert.

## Verteilung
EXE unsigniert. Modul als Release-Datei verfügbar; Drittanbieterlizenzen nicht vollständig geklärt. MIT gilt nur für projekteigenen Code und Dokumentation. Allgemeine lokale Modulerstellung nicht qualifiziert. Drittanbieterhinweise beachten.

[Compatibility matrix](../../compatibility/firmware-matrix.json) · [Release status](../V1_RELEASE.md) · [Third-party notices](../THOR_V43_THIRD_PARTY_NOTICES.md) · [Manual Edition history](../MANUAL_EDITION.md)
