# 本机编译与验证 FocusTimer；安装包交给 GitHub Actions，不配置证书。
param([switch]$NoLaunch)

$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '..')
try {
  go generate ./...
  if ($LASTEXITCODE -ne 0) { throw 'go generate 失败' }
  go test ./...
  if ($LASTEXITCODE -ne 0) { throw '测试失败，禁止发版' }

  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  New-Item -ItemType Directory -Force dist | Out-Null
  go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist\FocusTimer.exe .\cmd\timer
  if ($LASTEXITCODE -ne 0) { throw 'GUI 编译失败' }
  go build -trimpath -ldflags '-s -w' -o dist\focusctl.exe .\cmd\focusctl
  if ($LASTEXITCODE -ne 0) { throw 'CLI 编译失败' }
  go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist\FocusAgent.exe .\cmd\agent
  if ($LASTEXITCODE -ne 0) { throw 'Agent 编译失败' }
  .\dist\focusctl.exe --help
  if ($LASTEXITCODE -ne 0) { throw 'CLI --help 失败' }
  if (-not (Test-Path cmd\timer\resources_windows_amd64.syso)) { throw '缺少生成的 syso' }
  if ((Get-Item dist\FocusTimer.exe).VersionInfo.FileVersion -ne '0.3.0.0') { throw '版本资源不符' }

  if (Test-Path assets) { Copy-Item -Recurse -Force assets dist\assets }
  Copy-Item -Force LICENSE, README.md, CHANGELOG.md dist\
  Write-Host 'OK: dist\FocusTimer.exe（本机主程序，不是安装包）'
  if (-not $NoLaunch) {
    $gui = Start-Process .\dist\FocusTimer.exe -PassThru
    if ($gui.WaitForExit(2000)) { throw "GUI 提前退出：$($gui.ExitCode)" }
    Stop-Process -Id $gui.Id -Force -Confirm:$false
    $gui.WaitForExit()
  }
}
finally {
  Pop-Location
}
