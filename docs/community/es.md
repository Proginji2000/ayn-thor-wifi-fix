# AYN Thor Wi-Fi Fix — Guía de usuario

[English](en.md) · [Français](fr.md) · [Español](es.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Русский](ru.md)

**Versión preliminar pública v1.0.0-rc.3 — probada en una consola de referencia.** [Descarga](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3).

**macOS 12+:** Descarga la [versión preliminar universal oficial](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (ZIP o DMG, Apple Silicon/Intel), verifica SHA256SUMS y consulta las [notas de macOS](../RELEASE_NOTES_MACOS.md). No requiere compilación ni controlador USB. Firma ad hoc, sin notarización. El panel de dependencias proporciona Platform-Tools verificados y el módulo exacto separado. Las pruebas físicas fueron comunicadas por el colaborador; falta la validación independiente. Los pasos de Windows siguientes corresponden al EXE; en Mac usa la app nativa, los mismos controles de compatibilidad y sus indicaciones. Detente ante cualquier fallo. Registros: `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`.

## Requisitos
Haz una copia de seguridad y asegúrate de tener una vía de recuperación independiente. Solo se ha probado `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, ranura a, Windows x64, Magisk 31.1 ya instalado con root ADB autorizado, arranque desbloqueado (orange), SELinux Permissive y sin otros módulos ni scripts globales de Magisk. Otras versiones, ranuras, dispositivos y OTA no están cualificados. No cambies la seguridad para evitar un rechazo. Root inicial, flasheo y recuperación de fallos reales quedan fuera del alcance.

## Instalación
1. Descarga el EXE y `Thor_V43.zip` sin modificar. Consulta los avisos y sumas de comprobación. Extrae el ZIP de la aplicación antes de ejecutarla.
2. Descarga [Android Platform-Tools](https://developer.android.com/tools/releases/platform-tools), extrae en Descargas o configura PATH. Instala el [controlador USB](https://developer.android.com/studio/run/oem-usb) adecuado si hace falta.
3. Activa [depuración USB](https://developer.android.com/studio/debug/dev-options), conecta una sola consola por cable de datos, autoriza el PC de confianza y el root existente de [Magisk](https://github.com/topjohnwu/Magisk/releases).
4. Coloca Thor_V43.zip en Descargas o selecciona su ruta en opciones avanzadas; no lo extraigas ni reempaquetes. Ejecuta el EXE desde una carpeta escribible y comprueba la consola. Detente ante cualquier rechazo.
5. Si se confirma el Wi-Fi original, selecciona la corrección y confirma. Reinicia normalmente cuando se solicite y deja la aplicación abierta hasta la verificación automática.
6. Si el parche está activo, no reinstales. Si aparece la estabilización, espera 120 segundos y la comprobación final. El módulo funciona sin el PC tras instalarse.

## Restauración y soporte
Usa la opción de restaurar Wi-Fi cuando esté disponible; confirma y sigue las instrucciones. No restaura root ni particiones de arranque. No combines Manual y Permanent ni borres `pending`. Detente si falla una operación. Comparte solo registros anonimizados de `logs/session-*/` junto al EXE; elimina identificadores, SSID, BSSID y datos personales. No adjuntes firmware ni imágenes de arranque. Recuperación de fallos reales, estabilidad prolongada y batería no cualificadas.

## Distribución
EXE sin firma. El módulo se ofrece en la release; las licencias de terceros no se han verificado por completo. MIT cubre únicamente el código y la documentación propios. La generación local general no está cualificada. Consulta los avisos de terceros.

[Compatibility matrix](../../compatibility/firmware-matrix.json) · [Release status](../V1_RELEASE.md) · [Third-party notices](../THOR_V43_THIRD_PARTY_NOTICES.md) · [Manual Edition history](../MANUAL_EDITION.md)
