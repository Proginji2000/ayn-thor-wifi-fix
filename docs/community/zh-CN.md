# AYN Thor Wi-Fi Fix — 用户指南

[English](en.md) · [Français](fr.md) · [Español](es.md) · [Deutsch](de.md) · [简体中文](zh-CN.md) · [日本語](ja.md) · [한국어](ko.md) · [Русский](ru.md)

**公开预发布版 v1.0.0-rc.3，仅在一台参考设备上验证。** [下载](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3)。

**macOS 12+：** 下载[官方通用预发布版](https://github.com/Proginji2000/ayn-thor-wifi-fix/releases/tag/v1.0.0-rc.3-macos.3)（ZIP 或 DMG，Apple Silicon/Intel），核对 SHA256SUMS 并阅读 [macOS 发布说明](../RELEASE_NOTES_MACOS.md)。无需编译或 USB 驱动。应用采用 ad-hoc 签名，未公证。依赖项面板提供经过验证的 Platform-Tools 和单独分发的指定模块。实机测试由贡献者报告，独立实机验证尚未完成。以下 Windows 步骤适用于 EXE；Mac 用户请使用原生应用、相同的兼容性检查和应用提示。任何检查失败时停止。日志：`~/Library/Logs/AYN Thor Wi-Fi Fix/session-*/`。

## 前提条件
备份数据并确保有独立恢复方案。仅测试了 `Thor_V1.0.0.377_20260206_165408_user`、kalama、Android 13/API 33、a 槽位、Windows x64、已安装 Magisk 31.1 且授权 ADB root、解锁启动状态（orange）、SELinux Permissive，无其他 Magisk 模块或全局脚本。其他设备、固件、槽位及 OTA 未验证。不得修改安全设置来绕过检查失败。初始 root、刷写及真实启动故障恢复不在本指南范围内。

## 安装与验证
1. 下载 EXE 和未经修改的 `Thor_V43.zip`，查阅声明及校验值。运行前解压应用程序 ZIP。
2. 下载官方 [Android Platform-Tools](https://developer.android.com/tools/releases/platform-tools)，解压到 Downloads 或配置 PATH。如有需要，安装适当的 [USB 驱动](https://developer.android.com/studio/run/oem-usb)。
3. 启用 [USB 调试](https://developer.android.com/studio/debug/dev-options)，用数据线连接一台设备，授权可信 PC 和已安装的 [Magisk](https://github.com/topjohnwu/Magisk/releases) root 请求。
4. 将 Thor_V43.zip 放入 Downloads 或在高级选项中指定路径，不要解压或重新打包。于可写目录运行 EXE 并检查设备，失败时停止。
5. 确认原厂 Wi-Fi 状态后选择修复并确认。仅在提示时正常重启，保持程序开启直到自动验证结束。
6. 修复已生效时无需重新安装。出现稳定等待时，等待 120 秒及最终检查。安装后模块无需 PC 即可运行。

## 恢复与支持
使用程序提供的 Wi-Fi 恢复功能，确认并遵循提示。不会恢复 root 或启动分区。不要混用 Manual 与 Permanent，不要手动删除 `pending`。操作失败时停止。仅分享 EXE 旁 `logs/session-*/` 中脱敏的日志，删除设备标识、启动 ID、SSID、BSSID、地址和个人数据。不要在 Issue 上传固件或启动镜像。真实启动故障恢复、长期稳定性及电池影响未验证。

## 分发
EXE 未签名。模块已作为发布附件提供，但第三方许可尚未完全确认。MIT 仅覆盖项目自身代码及文档。通用本地模块生成尚未验证。请查阅第三方声明。

[Compatibility matrix](../../compatibility/firmware-matrix.json) · [Release status](../V1_RELEASE.md) · [Third-party notices](../THOR_V43_THIRD_PARTY_NOTICES.md) · [Manual Edition history](../MANUAL_EDITION.md)
