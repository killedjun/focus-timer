# Changelog

## 0.3.0 - 2026-12-04

- 新增无窗口 FocusAgent.exe：回环随机端口单行 JSON IPC，支持 status/pause/resume。
- GUI 显示守护连接状态与累计番茄数，开始/暂停向守护发送请求；守护不可达时继续独立运行。
- focusctl 保留 CSV 导出并新增 --status。
- 安装后启动守护并注册 FocusTimerAgent 用户级登录计划任务；卸载先删除任务、终止守护，再删除程序文件，保留用户存档。
- 三个程序统一出包，图标资源版本更新为 0.3.0；沿用 google/uuid 和原 go.sum，没有新依赖。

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
