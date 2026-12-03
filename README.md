# FocusTimer

极简 Windows 番茄钟，使用 Go 标准库 `syscall` 创建原生 Win32 窗口，零第三方依赖。

## 使用

- 初始倒计时为 **25:00**。
- **开始**：开始或继续倒计时，重复点击不会加速。
- **暂停**：保留剩余时间。
- **重置**：停止计时并恢复 25:00。
- 归零时显示提示；再次开始会开启新的 25 分钟。

关闭窗口即退出，不写配置、存档或后台服务。

## 本机开发（Windows）

需要 Go 1.25 或更高版本。PowerShell 中逐行执行：

```powershell
go test ./...
go build -ldflags '-H=windowsgui' -o dist\FocusTimer.exe .\cmd\timer
.\scripts\build-local.ps1 -NoLaunch
```

不带 `-NoLaunch` 时脚本会启动窗口。`assets/` 可选，缺失时自动跳过。

## 发版

推送 `v*` annotated tag 后，`windows-release` 在 Windows runner 上测试、编译和生成 Inno Setup 安装包。

Release 交付物为 `FocusTimer-setup-<版本>.exe` 与 `SHA256SUMS.txt`。清单格式为 `文件名  SHA256`，只包含安装包。

`dist/FocusTimer.exe` 是本机主程序，不是安装包；`dist/` 与 `out/` 不提交。
未配置签名证书时两个签名步骤按预期跳过，未签名安装包仍可发布。
安装包默认按当前用户安装，可选桌面快捷方式。静默安装不自动启动程序。

## 许可证

MIT，见 `LICENSE`。
