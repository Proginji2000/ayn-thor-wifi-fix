# AYN Thor — Correctif Wi-Fi

[English](docs/community/en.md) · [Français](docs/community/fr.md) · [Español](docs/community/es.md) · [Deutsch](docs/community/de.md) · [简体中文](docs/community/zh-CN.md) · [日本語](docs/community/ja.md) · [한국어](docs/community/ko.md) · [Русский](docs/community/ru.md) · [English README](README.md)

**Prérelease publique v1.0.0-rc.3 | Correction permanente | Windows x64**

Projet indépendant corrigeant un blocage intermittent du scanner Wi-Fi Android. Après installation, le module Magisk fonctionne au démarrage sans PC.

## Téléchargement
- [Release v1.0.0-rc.3](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3) — EXE, ZIP du logiciel, module, empreintes et mentions tierces.
- [Exécutable Windows](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/download/v1.0.0-rc.3/AYN_Thor_WiFi_Fix_v1.0.0-rc.3.exe)
- [Thor_V43.zip](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/download/v1.0.0-rc.3/Thor_V43.zip) — module exact obligatoire ; ne pas extraire ni reconditionner.
- [Guide d'installation et de restauration en français](docs/community/fr.md)

Le ZIP du logiciel ne contient pas le module séparé. L'EXE n'est pas signé. Consulte les [notes de release](docs/RELEASE_NOTES_RC3.md).

## Compatibilité et fonctions
Une seule console qualifiée : `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, slot a, Magisk 31.1 déjà installé, root ADB autorisé, état de démarrage déverrouillé (orange), SELinux Permissive, aucun autre module/script global Magisk. Ne modifie pas la sécurité pour contourner un refus.
- Contrôles ADB, USB, firmware et archive avec guide contextuel.
- Correction permanente et restauration du Wi-Fi d'origine.
- Stabilisation bornée à 120 secondes et contrôle final en lecture seule.
- Journaux portables sous `logs/session-*/` à côté de l'EXE.
- Interface en huit langues ; aide et nouveaux messages FR/EN avec repli anglais.

Installation et persistance RC2 confirmées dans les journaux ; stabilisation RC3 validée par retour du propriétaire (journal RC3 non fourni). 31 tests Go, vet, simulations JS et compilation Windows réussis. Autres appareils/firmwares, récupération après panne réelle, stabilité prolongée et autonomie non qualifiés. Ne combine pas Manual et Permanent.

## Documentation
- [Statut V1](docs/V1_RELEASE.md) · [Matrice de compatibilité](compatibility/firmware-matrix.json) · [Sources Windows](windows/)
- [Preuves historiques](docs/TEST_RESULTS.md) · [Permanent Edition](docs/PERMANENT_EDITION.md) · [Manual Edition](docs/MANUAL_EDITION.fr.md) · [Limites de récupération](docs/RECOVERY_GATE.md)
- [Historique de publication](docs/COMMUNITY_RELEASE.md) · [Passation](docs/HANDOFF.md) · [Rapport upstream](docs/UPSTREAM_REPORT.md)
- [Assistance / issues](https://github.com/Proginji2000/ayn-thor-wifi-fix/issues) : anonymise les journaux ; ne joins ni identifiants de console, ni firmware, ni images de démarrage.

### Assistance à l'installation par IA
Tu peux transmettre le dépôt à ChatGPT, Claude ou un autre assistant capable de lire GitHub. Demande-lui de suivre le [guide d'assistance IA](docs/AI_USER_SUPPORT.md) étape par étape, sans contourner les contrôles ni modifier la sécurité de la console. Il doit s'arrêter sur toute incompatibilité.

## Contributions et assistance IA
Le projet est maintenu et testé sur matériel réel par [Proginji2000](https://github.com/Proginji2000), avec l'assistance technique de ChatGPT (OpenAI) et Claude (Anthropic). Les [crédits et rôles détaillés](CONTRIBUTORS.md) distinguent les contributions établies et leurs limites. Le panneau Contributors de GitHub, fondé sur les commits, ne recense pas tous les outils utilisés.

## Licences
[MIT](LICENSE) couvre uniquement le code et la documentation propres au projet. Les [mentions tierces](docs/THOR_V43_THIRD_PARTY_NOTICES.md) concernent le module dérivé du firmware ; les droits tiers ne sont pas entièrement établis. Apache-2.0 s'applique uniquement aux composants couverts. Voir [périmètre des licences](docs/LICENSE_SCOPE.md). La publication ne constitue pas une validation juridique.

Référence : [JoelMomo/AYN-Thor-WiFi-Recovery](https://github.com/JoelMomo/AYN-Thor-WiFi-Recovery). Projet non officiel AYN.
