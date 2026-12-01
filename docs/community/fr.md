# AYN Thor Wi-Fi Fix — Guide utilisateur

[English](en.md) · [Français](fr.md) · [Español](es.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Русский](ru.md)

**Prérelease publique v1.0.0-rc.3 — testée sur une console de référence.** [Télécharger](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3).

**macOS 12+ :** Télécharge la [prérelease universelle officielle](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (ZIP ou DMG, Apple Silicon/Intel), vérifie son empreinte avec SHA256SUMS et consulte les [notes macOS](../RELEASE_NOTES_MACOS.md). Aucune compilation ni pilote USB nécessaire. L’app est signée ad-hoc, non notariée. Le panneau Dépendances fournit les Platform-Tools vérifiés et le module exact séparé. Le contributeur a testé les opérations sur sa console ; la qualification physique indépendante reste à faire. Les instructions Windows ci-dessous concernent l’EXE ; sur Mac, utilise l’app native, les mêmes contrôles et les indications du logiciel. Arrête en cas d’échec. Journaux : `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`.

## Avant de commencer
Sauvegarde tes données et assure-toi de disposer d'une solution de récupération indépendante. Seuls le firmware `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, slot a, Windows x64, Magisk 31.1 déjà installé avec root ADB autorisé, démarrage déverrouillé (orange), SELinux Permissive et absence d'autres modules/scripts globaux Magisk ont été testés. Autres appareils, firmwares, slots et OTA non qualifiés. Ne modifie pas les paramètres de sécurité pour contourner un refus. Le root initial, le flash et la récupération après panne réelle sont hors périmètre.

## Installation et vérification
1. Télécharge l'EXE et `Thor_V43.zip` inchangé depuis la release. Consulte les mentions de licence et les empreintes. Le ZIP qualifié contient aussi l'exécutable Windows et sa documentation : extrais-le avant usage.
2. Télécharge les [Android Platform-Tools officiels](https://developer.android.com/tools/releases/platform-tools). Extrais-les dans Téléchargements ou configure PATH. Installe un [pilote USB adapté](https://developer.android.com/studio/run/oem-usb) si nécessaire.
3. Active le [débogage USB](https://developer.android.com/studio/debug/dev-options). Connecte une seule console avec un câble de données, autorise ton PC de confiance et accepte la demande root de [Magisk](https://github.com/topjohnwu/Magisk/releases) déjà installé.
4. Place Thor_V43.zip dans Téléchargements ou sélectionne son chemin dans les options avancées. Ne l'extrais pas et ne le reconditionne pas. Lance l'EXE depuis un dossier accessible en écriture et clique sur Vérifier ma Thor. Arrête en cas d'échec et consulte le guide contextuel.
5. Si le Wi-Fi d'origine est vérifié, sélectionne Corriger le Wi-Fi et confirme. Redémarre normalement uniquement à la demande du logiciel. Laisse-le ouvert jusqu'à la vérification automatique.
6. Si le correctif est déjà actif, aucune installation n'est nécessaire. Pendant une stabilisation reconnue, attends le décompte de 120 secondes et le contrôle final. Le résultat attendu est « Wi-Fi déjà corrigé ». Après installation, le module permanent fonctionne sans PC.

## Restauration et assistance
Utilise Restaurer le Wi-Fi d'origine lorsque l'action est proposée, confirme et suis les indications de redémarrage/vérification. Cela restaure le Wi-Fi, pas le root ni les partitions de démarrage. Ne combine pas Manual et Permanent. Ne supprime jamais `pending` manuellement et ne relance pas automatiquement une modification en échec. En cas d'erreur, arrête et transmets les journaux anonymisés de `logs/session-*/`, à côté de l'EXE. Retire numéros de série, boot IDs, SSID, BSSID, adresses et données personnelles. Ne joins aucun binaire de firmware ni image de démarrage aux issues. Récupération après panne réelle, stabilité prolongée et autonomie non qualifiées.

## Assistance par IA
Transmets le dépôt à un assistant capable de lire GitHub et demande-lui de suivre le [guide d'assistance IA](../AI_USER_SUPPORT.md). Il peut t'accompagner et interpréter les diagnostics anonymisés, mais doit s'arrêter sur toute incompatibilité. Aucun root initial, changement de sécurité ou contournement.

## Distribution
L'EXE Windows n'est pas signé. Le module est disponible dans la release ; ses droits tiers ne sont pas intégralement établis. La licence MIT couvre le code et la documentation propres au projet, pas l'intégralité du contenu dérivé du firmware. Consulte les mentions tierces. La génération locale du module n'est pas qualifiée pour un usage général.

[Compatibility matrix](../../compatibility/firmware-matrix.json) · [Release status](../V1_RELEASE.md) · [Third-party notices](../THOR_V43_THIRD_PARTY_NOTICES.md) · [Manual Edition history](../MANUAL_EDITION.md)
