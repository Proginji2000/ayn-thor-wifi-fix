# AYN Thor Wi-Fi Fix — ユーザーガイド

[English](en.md) · [Français](fr.md) · [Español](es.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Русский](ru.md)

**公開プレリリース v1.0.0-rc.3 — 参照端末1台で検証済み。** [ダウンロード](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3)。

**macOS 12+：** [公式ユニバーサルプレリリース](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3)（ZIP または DMG、Apple Silicon/Intel）をダウンロードし、SHA256SUMS と [macOS リリースノート](../RELEASE_NOTES_MACOS.md) を確認してください。ビルドや USB ドライバーは不要です。アプリは ad-hoc 署名済み、未公証です。依存関係パネルから検証済み Platform-Tools と別配布の正確なモジュールを取得できます。実機テストは貢献者による報告であり、独立した実機検証は未実施です。以下の Windows 手順は EXE 用です。Mac ではネイティブアプリ、同じ互換性チェックと画面の案内に従い、失敗時は停止してください。ログ：`~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`。

## 前提条件
データをバックアップし、独立した復旧手段を確保してください。検証対象は `Thor_V1.0.0.377_20260206_165408_user`、kalama、Android 13/API 33、スロット a、Windows x64、既存の Magisk 31.1 と許可済み ADB root、ロック解除済み起動状態（orange）、SELinux Permissive、他の Magisk モジュールやグローバルスクリプトなし、のみです。他の端末、ファームウェア、スロット、OTA は未検証です。拒否を回避するためにセキュリティ設定を変更しないでください。root 導入、書き込み、実際の起動障害からの復旧は対象外です。

## インストール
1. EXE と未変更の `Thor_V43.zip` をダウンロードし、通知とチェックサムを確認します。アプリの ZIP は実行前に展開します。
2. 公式 [Android Platform-Tools](https://developer.android.com/tools/releases/platform-tools) を Downloads に展開するか PATH を設定します。必要なら適切な [USB ドライバー](https://developer.android.com/studio/run/oem-usb) を導入します。
3. [USB デバッグ](https://developer.android.com/studio/debug/dev-options) を有効にし、データケーブルで端末1台を接続し、信頼できる PC と既存の [Magisk](https://github.com/topjohnwu/Magisk/releases) root を許可します。
4. Thor_V43.zip を Downloads に置くか詳細設定で指定します。展開・再圧縮しないでください。書き込み可能なフォルダーで EXE を実行し、端末を確認します。拒否された場合は中止します。
5. 純正 Wi-Fi が確認された場合、修正を選択して確定します。指示があった場合のみ通常再起動し、自動確認が終わるまでアプリを開いたままにします。
6. 修正が有効なら再インストール不要です。安定化表示中は120秒と最終確認を待ちます。導入後は PC なしで動作します。

## 復元とサポート
アプリの Wi-Fi 復元機能が利用可能な場合は選択、確認し、指示に従います。root や起動パーティションは復元されません。Manual と Permanent を併用せず、`pending` を手動削除しないでください。失敗時は中止します。EXE 横の `logs/session-*/` から匿名化したログだけを共有し、端末識別子、起動 ID、SSID、BSSID、アドレス、個人情報を除去します。Issue にファームウェアや起動イメージを添付しないでください。実際の起動障害復旧、長期安定性、バッテリー影響は未検証です。

## 配布
EXE は未署名です。モジュールは公開添付ファイルですが、第三者ライセンスは完全には確認されていません。MIT はプロジェクト独自のコードと文書のみを対象とします。一般向けのローカル生成は未検証です。第三者通知を確認してください。

[Compatibility matrix](../../compatibility/firmware-matrix.json) · [Release status](../V1_RELEASE.md) · [Third-party notices](../THOR_V43_THIRD_PARTY_NOTICES.md) · [Manual Edition history](../MANUAL_EDITION.md)
