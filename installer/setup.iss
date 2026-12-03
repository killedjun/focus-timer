; FocusTimer Windows 安装包脚本，CI 从 tag 覆盖版本号和输出文件名。
#ifndef MyAppVersion
  #define MyAppVersion "0.3.0"
#endif

#define MyAppName      "FocusTimer"
#define MyAppExeName   "FocusTimer.exe"
#define MyAppPublisher "FocusTimer contributors"

[Setup]
; AppId 发布后保持不变。
AppId={{A23A24D0-10A0-4B75-9E45-68F9E1F74A0C}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={autopf}\FocusTimer
DefaultGroupName={#MyAppName}
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
OutputBaseFilename=FocusTimer-setup-{#MyAppVersion}
#ifexist "..\dist\assets\icon.ico"
SetupIconFile=..\dist\assets\icon.ico
#endif
UninstallDisplayIcon={app}\{#MyAppExeName}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
DisableProgramGroupPage=yes
LicenseFile=..\LICENSE

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Files]
Source: "..\dist\{#MyAppExeName}"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\focusctl.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\FocusAgent.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\assets\*"; DestDir: "{app}\assets"; Flags: ignoreversion recursesubdirs createallsubdirs skipifsourcedoesntexist
Source: "..\dist\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\CHANGELOG.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加任务:"; Flags: unchecked

[Run]
Filename: "{app}\FocusAgent.exe"; Flags: nowait runhidden
Filename: "{sys}\schtasks.exe"; Parameters: "/Create /TN FocusTimerAgent /TR ""\""{app}\FocusAgent.exe\"""" /SC ONLOGON /F"; Flags: runhidden waituntilterminated
Filename: "{app}\{#MyAppExeName}"; Description: "立即启动 FocusTimer"; Flags: postinstall skipifsilent

[UninstallRun]
; 固定顺序：先删除登录任务，再终止守护，最后 Inno Setup 删除文件。
Filename: "{sys}\schtasks.exe"; Parameters: "/Delete /TN FocusTimerAgent /F"; Flags: runhidden waituntilterminated; RunOnceId: "DeleteFocusTimerAgentTask"
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM FocusAgent.exe"; Flags: runhidden waituntilterminated; RunOnceId: "StopFocusTimerAgent"
