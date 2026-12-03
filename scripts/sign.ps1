# 可选签名脚本，由 release.yml 在「编译后 / 打包后」各调用一次。
# 不配置 secrets.WIN_CERT_PFX 时整段跳过，未签名包照常发布。
#
# 签名顺序必须是：签主 exe → ISCC 压包 → 签 setup.exe
# 反过来，安装包里嵌的那份 exe 就是没签名的。

param(
  [Parameter(Mandatory = $true)][string[]]$Files,
  [string]$PfxBase64   = $env:WIN_CERT_PFX,
  [string]$PfxPassword = $env:WIN_CERT_PASSWORD,
  [string]$TimestampUrl = 'http://timestamp.digicert.com'
)

$ErrorActionPreference = 'Stop'
if (-not $PfxBase64)   { throw '缺少 WIN_CERT_PFX' }
if (-not $PfxPassword) { throw '缺少 WIN_CERT_PASSWORD' }

$pfx = Join-Path ($env:RUNNER_TEMP ?? $env:TEMP) 'focus-codesign.pfx'

try {
  [IO.File]::WriteAllBytes($pfx, [Convert]::FromBase64String($PfxBase64))

  # Windows SDK 的 signtool 路径带版本号，runner 镜像一升级就变，别硬编码
  $sdkBin = "${env:ProgramFiles(x86)}\Windows Kits\10\bin"
  $signtool = Get-ChildItem $sdkBin -Recurse -Filter signtool.exe -ErrorAction SilentlyContinue |
              Where-Object { $_.FullName -like '*\x64\*' } |
              Sort-Object FullName -Descending |
              Select-Object -First 1
  if (-not $signtool) { throw "找不到 signtool.exe（检查 $sdkBin）" }
  $tool = $signtool.FullName
  Write-Host "使用 $tool"

  foreach ($f in $Files) {
    if (-not (Test-Path $f)) { throw "文件不存在：$f" }

    # 时间戳服务器会限流/抽风，重试三次
    $ok = $false
    foreach ($attempt in 1..3) {
      & $tool sign /f $pfx /p $PfxPassword `
        /fd SHA256 /tr $TimestampUrl /td SHA256 $f
      if ($LASTEXITCODE -eq 0) { $ok = $true; break }
      Start-Sleep -Seconds (10 * $attempt)
    }
    if (-not $ok) { throw "签名失败：$f" }

    & $tool verify /pa /v $f
    if ($LASTEXITCODE -ne 0) { throw "验签失败：$f" }
    Write-Host "已签名并验证：$f"
  }
}
finally {
  # 私钥只在 runner 上临时落盘，用完立刻删
  if (Test-Path $pfx) { Remove-Item $pfx -Force }
}
