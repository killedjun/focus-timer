# Changelog

## 0.2.0 - 2026-12-04

- 在 v0.1.0 的同一 AppId 下覆盖升级，安装包新增 focusctl.exe。
- 增加托盘图标、最小化到托盘、恢复窗口与右键菜单。
- 增加 JSON 持久化累计番茄数、会话 UUID 与完成时间，升级和卸载保留用户存档。
- 增加统计报表以及独立控制台 CSV 导出工具（--help / --export）。
- 新增 embed 图标及纯 Go Win32 资源生成器，生成 0.2.0 版本与真实 icon.ico/syso。
- 仅新增一个纯 Go 依赖 google/uuid；提交 go.sum，CI 开启 Go 缓存，校验清单覆盖全部 exe。

## 0.1.0 - 2026-12-04

- 首次发布 FocusTimer：原生 Win32 窗口与 25 分钟倒计时。
- 支持开始、暂停、重置与归零提示。
- 使用 Go 标准库 syscall，零第三方依赖。
- 提供 Windows GUI 主程序、Inno Setup 安装包与安装包 SHA256 校验清单。
