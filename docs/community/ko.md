# AYN Thor Wi-Fi Fix — 사용자 안내서

[English](en.md) · [Français](fr.md) · [Español](es.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Русский](ru.md)

**공개 프리릴리스 v1.0.0-rc.3 — 기준 기기 한 대에서 검증.** [다운로드](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3).

**macOS 12+:** [공식 유니버설 프리릴리스](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3) (ZIP 또는 DMG, Apple Silicon/Intel)를 다운로드하고 SHA256SUMS와 [macOS 릴리스 노트](../RELEASE_NOTES_MACOS.md)를 확인하세요. 빌드나 USB 드라이버는 필요 없습니다. 앱은 ad-hoc 서명되었으며 공증되지 않았습니다. 종속성 패널에서 검증된 Platform-Tools와 별도 모듈을 제공합니다. 실기기 시험은 기여자의 보고이며 독립적인 검증은 아직 완료되지 않았습니다. 아래 Windows 단계는 EXE용입니다. Mac에서는 네이티브 앱, 동일한 호환성 검사 및 안내를 따르고 실패하면 중단하세요. 로그: `~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`.

## 사전 조건
데이터를 백업하고 독립적인 복구 수단을 확보하십시오. `Thor_V1.0.0.377_20260206_165408_user`, kalama, Android 13/API 33, 슬롯 a, Windows x64, 기존 Magisk 31.1 및 승인된 ADB root, 잠금 해제 부팅 상태(orange), SELinux Permissive, 다른 Magisk 모듈/전역 스크립트가 없는 환경만 검증되었습니다. 다른 기기, 펌웨어, 슬롯 및 OTA는 미검증입니다. 거부를 우회하기 위해 보안 설정을 바꾸지 마십시오. 초기 루팅, 플래싱, 실제 부팅 실패 복구는 범위 밖입니다.

## 설치 및 확인
1. EXE 및 변경하지 않은 `Thor_V43.zip`을 다운로드하고 고지와 체크섬을 확인합니다. 앱 ZIP은 실행 전에 압축을 풉니다.
2. 공식 [Android Platform-Tools](https://developer.android.com/tools/releases/platform-tools)를 Downloads에 풀거나 PATH를 설정합니다. 필요한 경우 적절한 [USB 드라이버](https://developer.android.com/studio/run/oem-usb)를 설치합니다.
3. [USB 디버깅](https://developer.android.com/studio/debug/dev-options)을 활성화하고 데이터 케이블로 기기 한 대를 연결한 뒤 신뢰하는 PC 및 기존 [Magisk](https://github.com/topjohnwu/Magisk/releases) root 요청을 승인합니다.
4. Thor_V43.zip을 Downloads에 두거나 고급 옵션에서 지정합니다. 압축 해제 또는 재압축하지 마십시오. 쓰기 가능한 폴더에서 EXE를 실행하여 확인하고 거부 시 중단합니다.
5. 순정 Wi-Fi 상태가 확인되면 수정 기능을 선택하고 확인합니다. 요청할 때만 정상 재부팅하고 자동 검증이 끝날 때까지 프로그램을 열어 둡니다.
6. 이미 수정이 적용된 경우 재설치하지 않습니다. 안정화 상태에서는 120초와 최종 검사를 기다립니다. 설치 후 PC 없이 동작합니다.

## 복원 및 지원
제공되는 Wi-Fi 복원 기능을 선택하고 확인한 후 지시를 따릅니다. root 및 부팅 파티션은 복원하지 않습니다. Manual과 Permanent를 함께 사용하거나 `pending`을 수동 삭제하지 마십시오. 오류 시 중단합니다. EXE 옆 `logs/session-*/`에서 개인정보를 제거한 로그만 공유합니다. 기기 식별자, 부팅 ID, SSID, BSSID, 주소 및 개인정보를 삭제하고 Issue에 펌웨어나 부팅 이미지를 첨부하지 마십시오. 실제 부팅 장애 복구, 장기 안정성, 배터리 영향은 미검증입니다.

## 배포
EXE는 서명되지 않았습니다. 모듈은 공개 릴리스 파일로 제공되지만 제3자 라이선스는 완전히 확인되지 않았습니다. MIT는 프로젝트 자체 코드와 문서에만 적용됩니다. 일반적인 로컬 모듈 생성은 미검증입니다. 제3자 고지를 확인하십시오.

[Compatibility matrix](../../compatibility/firmware-matrix.json) · [Release status](../V1_RELEASE.md) · [Third-party notices](../THOR_V43_THIRD_PARTY_NOTICES.md) · [Manual Edition history](../MANUAL_EDITION.md)
