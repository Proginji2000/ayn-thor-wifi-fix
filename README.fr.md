# AYN Thor — Correctif Wi-Fi

[English](docs/community/en.md) · [Français](docs/community/fr.md) · [Español](docs/community/es.md) · [Deutsch](docs/community/de.md) · [简体中文](docs/community/zh-CN.md) · [日本語](docs/community/ja.md) · [한국어](docs/community/ko.md) · [Русский](docs/community/ru.md) · [English README](README.md)

**Préreleases publiques : Windows v1.0.0-rc.3 · macOS v1.0.0-rc.3-macos.3 | Correction permanente | Windows x64 · macOS 12+ (universel, natif)**

Projet indépendant corrigeant un blocage intermittent du scanner Wi-Fi Android. Après installation, le module Magisk fonctionne au démarrage sans PC.

## Téléchargement
- [Release v1.0.0-rc.3](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3) — EXE, ZIP du logiciel, module, empreintes et mentions tierces.
- [Exécutable Windows](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/download/v1.0.0-rc.3/AYN_Thor_WiFi_Fix_v1.0.0-rc.3.exe)
- [Thor_V43.zip](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/download/v1.0.0-rc.3/Thor_V43.zip) — module exact obligatoire ; ne pas extraire ni reconditionner.
- [Prérelease officielle macOS — ZIP, DMG et SHA256SUMS](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (Apple Silicon et Intel). Aucune compilation nécessaire.
- **Compilation macOS (facultative)** : `./scripts/build-macos.sh` ; voir [compilation macOS](docs/BUILD_MACOS.md). L’app est signée ad-hoc et non notariée. Son panneau **Dépendances** peut télécharger les Platform-Tools officiels 37.0.3 épinglés pour ADB (SHA-256 vérifié, extraction étagée puis remplacement par deux renommages successifs) et le `Thor_V43.zip` exact (SHA-256 vérifié).
- [Guide d'installation et de restauration en français](docs/community/fr.md)

Le ZIP du logiciel ne contient pas le module séparé. L’EXE Windows n’est pas signé ; l’app macOS est signée ad-hoc et non notariée. Consulte les [notes de release](docs/RELEASE_NOTES_RC3.md) pour Windows.

## Compatibilité et fonctions
Une seule console qualifiée : `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, slot a, Magisk 31.1 déjà installé, root ADB autorisé, état de démarrage déverrouillé (orange), SELinux Permissive, aucun autre module/script global Magisk. Ne modifie pas la sécurité pour contourner un refus.

**Hôtes :** Windows x64 (RC3) et macOS 12+ (app native universelle, Apple Silicon et Intel). Le port macOS conserve les mêmes scripts et gates côté console.
- Contrôles ADB, USB, firmware et archive avec guide contextuel.
- Panneau Dépendances : ADB/Platform-Tools 37.0.3 épinglés (SHA-256, étagé, remplacé par renommages) et module avec SHA-256 ; Magisk/root en guide seulement (pas de flash/root).
- Correction permanente et restauration du Wi-Fi d'origine.
- Stabilisation bornée à 120 secondes et contrôle final en lecture seule.
- Journaux : `logs/session-*/` à côté de l’EXE Windows ; `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/` pour l’app macOS.
- Fenêtre AppKit native, menus, feuilles de confirmation et liens externes dans le navigateur par défaut.
- Interface en huit langues ; aide et nouveaux messages FR/EN avec repli anglais.

Installation et persistance RC2 confirmées dans les journaux ; stabilisation RC3 validée par retour du propriétaire (journal RC3 non fourni). La qualification RC3 de la console reste inchangée. Côté hôte, tests Go, simulations JS et build macOS universel réussis ; les tests de cycle de vie des gates Android exigent Linux root/GNU coreutils et sont ignorés sur macOS. Les opérations sur console ont été testées par le contributeur macOS ; la qualification physique indépendante reste à faire. Les packages officiels ont passé la [CI](https://github.com/Proginji2000/ayn-thor-wifi-fix/actions/runs/46716375697) et l’inspection statique. Autres appareils/firmwares, récupération après panne réelle, stabilité prolongée et autonomie non qualifiés. Ne combine pas Manual et Permanent.

## macOS (port natif)
L’arborescence `desktop/` produit l’EXE Windows existant et une app macOS native universelle (AppKit + WKWebView). Elle conserve l’interface en huit langues et les scripts/gates Android exacts, sans embarquer le module V4.3. Le panneau Dépendances télécharge les Platform-Tools officiels pour ADB et le module RC3 exact avec vérification SHA-256 ; Magisk 31.1/root reste un prérequis côté Thor, l’app ne flashe pas et ne root pas. Compile avec `./scripts/build-macos.sh` ; l’app signée ad-hoc est dans `dist/`. Au premier lancement, Gatekeeper demande un clic droit > Ouvrir. Voir [compilation macOS](docs/BUILD_MACOS.md).

## Documentation
- [Statut V1](docs/V1_RELEASE.md) · [Matrice de compatibilité](compatibility/firmware-matrix.json) · [Sources desktop](desktop/) · [Compilation macOS](docs/BUILD_MACOS.md)
- [Notes de release macOS](docs/RELEASE_NOTES_MACOS.md) · [Matrice des hôtes](compatibility/host-platforms.json)
- [Preuves historiques](docs/TEST_RESULTS.md) · [Permanent Edition](docs/PERMANENT_EDITION.md) · [Manual Edition](docs/MANUAL_EDITION.fr.md) · [Limites de récupération](docs/RECOVERY_GATE.md)
- [Historique de publication](docs/COMMUNITY_RELEASE.md) · [Passation](docs/HANDOFF.md) · [Rapport upstream](docs/UPSTREAM_REPORT.md)
- [Assistance / issues](https://github.com/Proginji2000/ayn-thor-wifi-fix/issues) : anonymise les journaux ; ne joins ni identifiants de console, ni firmware, ni images de démarrage.

### Assistance à l'installation par IA
Tu peux transmettre le dépôt à ChatGPT, Claude ou un autre assistant capable de lire GitHub. Demande-lui de suivre le [guide d'assistance IA](docs/AI_USER_SUPPORT.md) étape par étape, sans contourner les contrôles ni modifier la sécurité de la console. Il doit s'arrêter sur toute incompatibilité.

## Contributions et assistance IA
Le projet est maintenu et testé sur matériel réel par [Proginji2000](https://github.com/Proginji2000), avec l'assistance technique de ChatGPT (OpenAI) et Claude (Anthropic). Le port macOS natif a été réalisé par [izdat-sl4w](https://github.com/izdat-sl4w). Les [crédits et rôles détaillés](CONTRIBUTORS.md) distinguent les contributions établies et leurs limites. Le panneau Contributors de GitHub, fondé sur les commits, ne recense pas tous les outils utilisés.

## Licences
[MIT](LICENSE) couvre uniquement le code et la documentation propres au projet. Les [mentions tierces](docs/THOR_V43_THIRD_PARTY_NOTICES.md) concernent le module dérivé du firmware ; les droits tiers ne sont pas entièrement établis. Apache-2.0 s'applique uniquement aux composants couverts. Voir [périmètre des licences](docs/LICENSE_SCOPE.md). La publication ne constitue pas une validation juridique.

Référence : [JoelMomo/AYN-Thor-WiFi-Recovery](https://github.com/JoelMomo/AYN-Thor-WiFi-Recovery). Projet non officiel AYN.
