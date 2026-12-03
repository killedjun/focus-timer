# 只启动本项目程序，验证原生控件并保存窗口截图，最后正常关闭。
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$exe = Join-Path $root 'dist/FocusTimer.exe'
$out = Join-Path $root 'out'
if (-not (Test-Path $root)) { throw '项目目录不存在' }
if (-not (Test-Path $out)) { New-Item -ItemType Directory -Path $out | Out-Null }
if (-not [Environment]::UserInteractive) { throw '无交互桌面：未验证窗口和按钮' }

Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
using System.Text;
public static class FocusWindow {
  [StructLayout(LayoutKind.Sequential)]
  public struct Rect { public int Left, Top, Right, Bottom; }
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr window);
  [DllImport("user32.dll")] public static extern bool IsWindowEnabled(IntPtr window);
  [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr window, int id);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)]
  public static extern int GetWindowText(IntPtr window, StringBuilder text, int capacity);
  [DllImport("user32.dll", SetLastError=true)]
  public static extern IntPtr SendMessageTimeout(IntPtr window, uint message, UIntPtr w, IntPtr l, uint flags, uint timeout, out UIntPtr result);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr window, out Rect rect);
  [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr window, IntPtr hdc, uint flags);
}
'@

function Get-Text([IntPtr]$window) {
  $text = [Text.StringBuilder]::new(256)
  [void][FocusWindow]::GetWindowText($window, $text, $text.Capacity)
  $text.ToString()
}
function Send-WindowMessage([IntPtr]$window, [uint32]$message) {
  $result = [UIntPtr]::Zero
  $ok = [FocusWindow]::SendMessageTimeout($window, $message, [UIntPtr]::Zero, [IntPtr]::Zero, 2, 3000, [ref]$result)
  if ($ok -eq [IntPtr]::Zero) { throw '窗口消息无响应，停止烟测' }
}

$p = Start-Process -FilePath $exe -PassThru
try {
  if (-not $p.WaitForInputIdle(10000)) { throw '窗口未进入空闲状态' }
  $p.Refresh()
  $window = $p.MainWindowHandle
  if ($window -eq [IntPtr]::Zero -or -not [FocusWindow]::IsWindowVisible($window)) { throw '窗口不可见' }
  if ((Get-Text $window) -ne 'FocusTimer') { throw '窗口标题错误或出现错误弹窗' }
  $display = [FocusWindow]::GetDlgItem($window, 104)
  $start = [FocusWindow]::GetDlgItem($window, 101)
  $pause = [FocusWindow]::GetDlgItem($window, 102)
  $reset = [FocusWindow]::GetDlgItem($window, 103)
  if ((Get-Text $display) -ne '25:00') { throw '初始倒计时错误' }
  if ((Get-Text $start) -ne '开始' -or (Get-Text $pause) -ne '暂停' -or (Get-Text $reset) -ne '重置') { throw '按钮文字错误' }
  Send-WindowMessage $start 0x00f5
  if ([FocusWindow]::IsWindowEnabled($start) -or -not [FocusWindow]::IsWindowEnabled($pause)) { throw '开始按钮无响应' }
  if ($p.WaitForExit(1250)) { throw '计时过程中程序意外退出' }
  if ((Get-Text $display) -eq '25:00') { throw '开始后倒计时未减少' }
  Send-WindowMessage $pause 0x00f5
  $paused = Get-Text $display
  if ($p.WaitForExit(1250)) { throw '暂停过程中程序意外退出' }
  if ((Get-Text $display) -ne $paused) { throw '暂停后仍在倒计时' }
  Send-WindowMessage $reset 0x00f5
  if ((Get-Text $display) -ne '25:00' -or [FocusWindow]::IsWindowEnabled($pause)) { throw '重置无响应' }

  Add-Type -AssemblyName System.Drawing
  $rect = [FocusWindow+Rect]::new()
  if (-not [FocusWindow]::GetWindowRect($window, [ref]$rect)) { throw '无法获取窗口范围' }
  $bitmap = [Drawing.Bitmap]::new($rect.Right - $rect.Left, $rect.Bottom - $rect.Top)
  $graphics = [Drawing.Graphics]::FromImage($bitmap)
  $dc = $graphics.GetHdc()
  try {
    if (-not [FocusWindow]::PrintWindow($window, $dc, 0)) { throw '截图失败；控件响应已验证' }
  } finally { $graphics.ReleaseHdc($dc) }
  try { $bitmap.Save((Join-Path $out 'window-smoke.png'), [Drawing.Imaging.ImageFormat]::Png) }
  finally { $graphics.Dispose(); $bitmap.Dispose() }
  'PASS: 窗口可见，25:00，开始倒计时、暂停、重置均有响应；已保存 out/window-smoke.png'
} finally {
  if (-not $p.HasExited) {
    [void]$p.CloseMainWindow()
    if (-not $p.WaitForExit(10000)) { throw '程序未正常退出；未强杀' }
  }
  if ($p.ExitCode -ne 0) { throw "窗口程序退出码：$($p.ExitCode)" }
}
