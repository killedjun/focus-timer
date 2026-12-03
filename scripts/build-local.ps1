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
  if ($LASTEXITCODE -ne 0) { throw '编译失败' }

  if (Test-Path assets) { Copy-Item -Recurse -Force assets dist\assets }
  Copy-Item -Force LICENSE, README.md, CHANGELOG.md dist\
  Write-Host 'OK: dist\FocusTimer.exe（本机主程序，不是安装包）'
  if (-not $NoLaunch) { Start-Process .\dist\FocusTimer.exe }
}
finally {
  Pop-Location
}
