# FocusTimer

极简 Windows 番茄钟，使用 Go 标准库 `syscall` 创建原生 Win32 窗口。v0.2.0 仅依赖纯 Go 的 `github.com/google/uuid`，不使用 CGO。

## v0.3.0 守护与计划任务（同仓库三连升级）

- 新增无窗口 `FocusAgent.exe`；安装完成即启动，以当前用户注册 `FocusTimerAgent` 登录计划任务，不使用 SYSTEM 或提权。
- 守护只监听 `127.0.0.1` 随机端口，把端口写入 `%APPDATA%\FocusTimer\agent.port`；写入失败会报错并退出。
- IPC 每连接只接收一行 JSON：`{"action":"status"}`、`pause` 或 `resume`，回应一行状态（PID、running、total）。仅本机回环访问，不对外提供服务。
- GUI 显示“守护：已连接/未连接”及累计数；开始/暂停同步守护状态，倒计时和归零存档仍由 GUI 完成。守护缺失时 GUI 仍可独立运行，连接有短超时。
- `focusctl.exe --status` 查询守护；原 `--help` 和 `--export` 保留。
- 卸载顺序：删除登录任务 → 终止 FocusAgent → 删除安装文件；不删除 APPDATA 用户存档。
- 开发/验收不得留下后台进程：先记 agent PID，查询与 GUI 两秒烟测后按 PID 结束；安装烟测不能用等待完整子进程树的方式等待安装器，否则会等住常驻守护。

## v0.2.0 升级说明（从 v0.1.0 升级）

- 保持安装 AppId 不变，安装到原目录即可覆盖升级，不会增加第二条卸载项。
- 增加托盘图标：最小化隐藏到托盘，双击恢复；右键可恢复窗口、查看统计或退出。
- 完成一个 25 分钟番茄后，生成会话 UUID 并将累计数与会话记录写入 `%APPDATA%\FocusTimer\saves.json`。
- “统计”显示累计番茄数、今日完成数、记录明细与专注分钟数；旧数据中的 `total` 保留。
- 新增控制台程序 `focusctl.exe`：`--help` 查看说明，`--export <路径>` 导出 CSV，完成即退出。
- 图标以 `go:embed` 嵌入，纯 Go 资源生成器生成带 0.2.0 版本信息的 Win32 COFF 资源；不需要额外资源工具。
- 升级、同版本覆盖安装与卸载均不会清除存档。损坏的存档会报告错误，不会用空数据覆盖。

## 使用

- 初始倒计时为 **25:00**。
- **开始**：开始或继续倒计时，重复点击不会加速。
- **暂停**：保留剩余时间。
- **重置**：停止计时并恢复 25:00。
- 归零时显示提示；再次开始会开启新的 25 分钟。

关闭窗口即退出并移除托盘图标；最小化时仍在托盘计时。GUI 负责番茄完成时更新存档；v0.3.0 的无窗口守护独立运行，不因关闭 GUI 自动退出。

CSV 为每条已记录会话一行，包含 ID、完成时间、专注分钟数和累计值。只有 `total` 的旧数据会导出一行累计摘要。

## 本机开发（Windows）

需要 Go 1.25 或更高版本。PowerShell 中逐行执行：

```powershell
# 仅缺本机依赖缓存时，在本条命令进程内使用镜像：
$env:GOPROXY='https://goproxy.cn,direct'; go mod download
go generate ./...
go test ./...
go build -ldflags '-H=windowsgui' -o dist\FocusTimer.exe .\cmd\timer
go build -o dist\focusctl.exe .\cmd\focusctl
go build -ldflags '-H=windowsgui' -o dist\FocusAgent.exe .\cmd\agent
.\dist\focusctl.exe --help
.\dist\focusctl.exe --export .\out\focus.csv
.\scripts\build-local.ps1 -NoLaunch
```

不带 `-NoLaunch` 时脚本会启动窗口，等待 2 秒后结束该进程，不让它常驻。脚本拷贝 `assets/` 时保留缺失自动跳过的容错，但图标资源生成必须成功，不会静默跳过。

## 发版

推送 `v*` annotated tag 后，`windows-release` 在 Windows runner 上测试、编译和生成 Inno Setup 安装包。

Release 产物为 `FocusTimer-setup-<版本>.exe`、`FocusTimer.exe`、`focusctl.exe`、`FocusAgent.exe` 与 `SHA256SUMS.txt`。清单格式为 `文件名  SHA256`，逐行列出全部四个 exe。最终用户交付安装包和清单，不用独立主程序替代安装包。

`dist/FocusTimer.exe` 是本机主程序，不是安装包；`dist/` 与 `out/` 不提交。
未配置签名证书时两个签名步骤按预期跳过，未签名安装包仍可发布。
安装包默认按当前用户安装，可选桌面快捷方式。静默安装不自动启动 GUI，但会启动守护并注册登录计划任务。

## 许可证

MIT，见 `LICENSE`。
