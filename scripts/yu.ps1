<#
.SYNOPSIS
  MinIO Yu 快捷菜单：环境检查、构建、运行、系统服务管理与日常维护。双击 scripts\yu.bat 打开。

.EXAMPLE
  .\scripts\yu.ps1                                  # 菜单
  .\scripts\yu.ps1 -Run BuildExe                    # 非交互执行一个动作，跑完即退，返回退出码
  .\scripts\yu.ps1 -Run ServiceStart -HomeDir D:\minio-yu
#>
[CmdletBinding()]
param(
    [string]$Run,
    # $HOME 是 PowerShell 的只读变量，参数名用 HomeDir，-Home 作为别名
    [Alias('Home')][string]$HomeDir,
    [string]$Exe,
    [string]$Version,
    [string]$ShortcutDir,
    [string]$LogFile,
    # 由 yu-panel.ps1 调用时为 panel：提示里写面板按钮名而不是菜单编号
    [ValidateSet('menu', 'panel')][string]$Ui = 'menu'
)

$YuScript = Join-Path $PSScriptRoot 'yu.ps1'
$RepoRoot = Split-Path -Parent $PSScriptRoot
$BuildScript = Join-Path $PSScriptRoot 'build-release.ps1'
$PanelScript = Join-Path $PSScriptRoot 'yu-panel.ps1'
$WebDir = Join-Path $RepoRoot 'web-console'
$IconFile = Join-Path $RepoRoot 'internal\yulauncher\tray\icon.ico'
$ServiceName = 'minio-yu'
$Utf8NoBom = New-Object Text.UTF8Encoding $false

function Resolve-FullPath([string]$Path) {
    $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Path).TrimEnd('\')
}
$HomeDir = Resolve-FullPath $(if ($HomeDir) { $HomeDir } else { Join-Path $RepoRoot 'run' })
$Exe = Resolve-FullPath $(if ($Exe) { $Exe } else { Join-Path $RepoRoot 'dist\local\minio-yu.exe' })

# 动作名 → 说明。菜单与 -Run 共用，函数名为 Invoke-Yu<动作>。
$ActionTable = [ordered]@{
    CheckEnv         = '环境自检'
    InstallDeps      = '安装或修复依赖'
    BuildWeb         = '构建前端'
    BuildExe         = '构建 exe'
    Release          = '打包发布'
    Run              = '前台运行'
    Dev              = '开发模式'
    Open             = '打开控制台'
    ServiceStart     = '启动服务'
    ServiceStop      = '停止服务'
    ServiceRestart   = '重启服务'
    ServiceStatus    = '服务状态'
    ServiceInstall   = '安装服务'
    ServiceUninstall = '卸载服务'
    AutostartOn      = '开启开机自启'
    AutostartOff     = '关闭开机自启'
    Logs             = '查看实时日志'
    ResetPassword    = '重置管理员密码'
    Backup           = '备份配置'
    Update           = '更新代码'
    Shortcut         = '创建桌面快捷方式'
}
$MenuKeys = @{
    '1' = 'CheckEnv'; '2' = 'InstallDeps'; '3' = 'BuildWeb'; '4' = 'BuildExe'; '5' = 'Release'
    '6' = 'Run'; '7' = 'Dev'; '8' = 'Open'; '9' = 'Logs'; '10' = 'ResetPassword'
    '11' = 'Backup'; '12' = 'Update'; '13' = 'Shortcut'
}
$ServiceKeys = @{
    's' = 'ServiceStart'; 'p' = 'ServiceStop'; 'r' = 'ServiceRestart'; 'v' = 'ServiceStatus'
    'i' = 'ServiceInstall'; 'u' = 'ServiceUninstall'; 'a' = 'AutostartToggle'
}
$AdminActions = @('ServiceStart', 'ServiceStop', 'ServiceRestart', 'ServiceInstall', 'ServiceUninstall', 'AutostartOn', 'AutostartOff')
$PanelButtons = @{
    BuildExe = '「构建并运行」'; Run = '「构建并运行」'; Open = '「打开控制台」'
    ServiceStart = '「启动服务」'; ServiceStop = '「停止服务」'; ServiceRestart = '「重启服务」'
}
$script:LogPath = $null
$script:Interactive = $false

# ── 输出与日志 ────────────────────────────────────────

function Write-LogLine([string]$Text) {
    if ($script:LogPath) { [IO.File]::AppendAllText($script:LogPath, "$Text`r`n", $Utf8NoBom) }
}
function Write-Line([string]$Text, [string]$Color) {
    if ($Color) { Write-Host $Text -ForegroundColor $Color } else { Write-Host $Text }
    Write-LogLine $Text
}
function Write-Step([string]$Message) { Write-Line "[*] $Message" Cyan }
function Write-OK([string]$Message) { Write-Line "[OK] $Message" Green }
function Write-Warn([string]$Message) { Write-Line "[!] $Message" Yellow }
function Write-Fail([string]$Message) { Write-Line "[!] $Message" Red }

# Write-Check 输出一项检查结果：ok ✓、fail ✗、warn !（不算失败）、info ·。
function Write-Check([string]$State, [string]$Label, [string]$Hint) {
    $mark, $color = switch ($State) {
        'ok' { '✓', 'Green' }
        'fail' { '✗', 'Red' }
        'warn' { '!', 'Yellow' }
        default { '·', 'Gray' }
    }
    Write-Line "  [$mark] $Label" $color
    if ($Hint) { Write-Line "        $Hint" DarkGray }
}

function Get-LineColor([string]$Line) {
    switch -Regex ($Line) {
        '^\s*\[OK\]' { 'Green'; break }
        '^\s*\[\*\]' { 'Cyan'; break }
        '^\s*\[!\] 构建失败|^\s*错误' { 'Red'; break }
        '^\s*\[!\]' { 'Yellow'; break }
        '^\s*\[✓\]' { 'Green'; break }
        '^\s*\[✗\]' { 'Red'; break }
    }
}

function Initialize-Log {
    $path = $LogFile
    if (-not $path) {
        $path = Join-Path $PSScriptRoot ("logs\yu-{0}.log" -f (Get-Date -Format 'yyyyMMdd-HHmmss'))
    }
    $path = Resolve-FullPath $path
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $path) | Out-Null
    $script:LogPath = $path
    $what = if ($Run) { "-Run $Run" } else { '菜单' }
    Write-LogLine "=== yu.ps1 $what  $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')  home=$HomeDir  exe=$Exe ==="
}

# Invoke-Logged 运行外部命令，输出（含 stderr）同时显示并写入日志；返回退出码。
function Invoke-Logged {
    param([string]$File, [string[]]$Arguments, [string]$WorkDir)
    $eap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    if ($WorkDir) { Push-Location -LiteralPath $WorkDir }
    try {
        & $File @Arguments 2>&1 | ForEach-Object { $t = "$_"; Write-Line $t (Get-LineColor $t) }
        $LASTEXITCODE
    } finally {
        if ($WorkDir) { Pop-Location }
        $ErrorActionPreference = $eap
    }
}

function Invoke-BuildScript([string[]]$Arguments) {
    Invoke-Logged "$PSHOME\powershell.exe" (@('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', $BuildScript) + $Arguments)
}

# ── 配置与实例 ────────────────────────────────────────

# Read-EnvFile 读取 config.env（规则与 minio-yu 一致：# 注释、export 前缀、成对引号）。
function Read-EnvFile([string]$Path) {
    $values = @{}
    if (-not (Test-Path -LiteralPath $Path)) { return $values }
    $text = [IO.File]::ReadAllText($Path).TrimStart([char]0xFEFF)
    foreach ($raw in $text -split "`r?`n") {
        $line = $raw.Trim()
        if (-not $line -or $line.StartsWith('#')) { continue }
        if ($line.StartsWith('export ')) { $line = $line.Substring(7).Trim() }
        $i = $line.IndexOf('=')
        if ($i -lt 1) { continue }
        $key = $line.Substring(0, $i).Trim()
        $val = $line.Substring($i + 1).Trim()
        if ($val.Length -ge 2 -and ($val[0] -eq '"' -or $val[0] -eq "'") -and $val[-1] -eq $val[0]) {
            $val = $val.Substring(1, $val.Length - 2)
        }
        if ($key) { $values[$key] = $val }
    }
    $values
}

# Get-LocalUrl 把监听地址换成本机可访问的网址：未指定、0.0.0.0、回环地址都换成 127.0.0.1。
function Get-LocalUrl([string]$Address) {
    if (-not $Address) { $Address = '0.0.0.0:9001' }
    if ($Address -notmatch '^(?<host>\[[^\]]*\]|[^:]*):(?<port>\d+)$') { return "http://127.0.0.1:9001" }
    $h = $Matches.host.Trim('[', ']')
    $port = $Matches.port
    if ($h -eq '' -or $h -eq '0.0.0.0' -or $h -eq '::' -or $h -eq 'localhost' -or $h -eq '::1' -or $h -match '^127\.') {
        return "http://127.0.0.1:$port"
    }
    if ($h.Contains(':')) { return "http://[$h]:$port" }
    "http://${h}:$port"
}

function Get-AddressPort([string]$Address, [int]$Default) {
    if ($Address -match ':(\d+)$') { [int]$Matches[1] } else { $Default }
}

function Get-YuConfig { Read-EnvFile (Join-Path $HomeDir 'config.env') }

function Get-WebAddress { $v = (Get-YuConfig)['YU_WEB_ADDRESS']; if ($v) { $v } else { '0.0.0.0:9001' } }
function Get-ApiAddress { $v = (Get-YuConfig)['MINIO_ADDRESS']; if ($v) { $v } else { '0.0.0.0:9000' } }
function Get-ConfiguredUrl { Get-LocalUrl (Get-WebAddress) }

# Get-InstanceInfo 请求 <网址>/api/launcher/ping；是 minio-yu 时返回 ping 结果（mode、initialized 等），否则 $null。
function Get-InstanceInfo([string]$Url, [int]$TimeoutMs = 1500) {
    try {
        $req = [Net.HttpWebRequest]::Create("$($Url.TrimEnd('/'))/api/launcher/ping")
        $req.Timeout = $TimeoutMs
        $req.ReadWriteTimeout = $TimeoutMs
        $req.Proxy = $null
        $resp = $req.GetResponse()
        try {
            $reader = New-Object IO.StreamReader($resp.GetResponseStream(), [Text.Encoding]::UTF8)
            $info = $reader.ReadToEnd() | ConvertFrom-Json
        } finally { $resp.Close() }
        if ($info.app -eq 'minio-yu') { return $info }
    } catch {
    }
    $null
}

function Wait-Instance([string]$Url, [int]$Seconds) {
    $deadline = (Get-Date).AddSeconds($Seconds)
    while ((Get-Date) -lt $deadline) {
        $info = Get-InstanceInfo $Url
        if ($info) { return $info }
        Start-Sleep -Milliseconds 500
    }
    $null
}

function Format-Mode([string]$Mode) {
    switch ($Mode) { 'desktop' { '桌面程序' } 'foreground' { '前台运行' } 'service' { '系统服务' } default { $Mode } }
}

function Get-ServiceState {
    $s = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if (-not $s) { return $null }
    [pscustomobject]@{ Running = ($s.Status -eq 'Running'); Autostart = ("$($s.StartType)" -eq 'Automatic'); Status = "$($s.Status)" }
}

function Format-ServiceState($State) {
    if (-not $State) { return '未安装' }
    $run = if ($State.Running) { '运行中' } else { '已停止' }
    $auto = if ($State.Autostart) { '开机自启：开' } else { '开机自启：关' }
    "已安装，$run，$auto"
}

function Test-Admin {
    ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
        [Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Get-ElevatedArguments([string]$Action, [string]$ChildLog) {
    $q = { param($s) '"' + $s.TrimEnd('\') + '"' }
    "-NoProfile -ExecutionPolicy Bypass -File $(& $q $YuScript) -Run $Action -HomeDir $(& $q $HomeDir) -Exe $(& $q $Exe) -Ui $Ui -LogFile $(& $q $ChildLog)"
}

# Get-Hint 返回执行某个动作的入口：菜单里是编号（菜单 6、S → s），面板里是按钮名。
function Get-Hint([string]$Action) {
    if ($Ui -eq 'panel' -and $PanelButtons.ContainsKey($Action)) { return $PanelButtons[$Action] }
    $key = $MenuKeys.Keys | Where-Object { $MenuKeys[$_] -eq $Action } | Select-Object -First 1
    $hint = if ($key) { $key } else { "S → $($ServiceKeys.Keys | Where-Object { $ServiceKeys[$_] -eq $Action } | Select-Object -First 1)" }
    if ($Ui -eq 'panel') { "完整菜单 $hint" } elseif ($key) { "菜单 $key" } else { $hint }
}

# Invoke-Elevated 以管理员身份运行本脚本的同一动作，等待结束，回显其日志并返回退出码。
function Invoke-Elevated([string]$Action) {
    $base = if ($script:LogPath) { $script:LogPath -replace '\.log$', '' } else { Join-Path $PSScriptRoot "logs\yu-$(Get-Date -Format 'yyyyMMdd-HHmmss')" }
    $childLog = "$base-admin-$Action.log"
    Write-Step '需要管理员权限，请在弹出的「用户账户控制」窗口中点「是」'
    try {
        $p = Start-Process -FilePath "$PSHOME\powershell.exe" -ArgumentList (Get-ElevatedArguments $Action $childLog) `
            -Verb RunAs -WindowStyle Hidden -Wait -PassThru -ErrorAction Stop
    } catch {
        Write-Fail '没有获得管理员授权，操作未执行'
        return 1223
    }
    if (Test-Path -LiteralPath $childLog) {
        foreach ($line in [IO.File]::ReadAllLines($childLog)) {
            if ($line -notmatch '^=== ') { Write-Line "    $line" (Get-LineColor $line) }
        }
    }
    $p.ExitCode
}

# Start-InNewWindow 在新控制台窗口里运行命令行，返回进程 ID。
# 直接 CreateProcess：不走 ShellExecute（未签名 exe 会弹安全警告），也不继承句柄
# （否则子进程占住调用方的输出管道，捕获 yu.ps1 输出的调用方会一直等到服务退出）。
function Start-InNewWindow([string]$Title, [string]$CommandLine, [string]$WorkDir) {
    if (-not ('YuNative' -as [type])) {
        Add-Type -TypeDefinition @'
using System;
using System.ComponentModel;
using System.Runtime.InteropServices;
using System.Text;

public static class YuNative {
    [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
    struct STARTUPINFO {
        public int cb; public string lpReserved; public string lpDesktop; public string lpTitle;
        public int dwX, dwY, dwXSize, dwYSize, dwXCountChars, dwYCountChars, dwFillAttribute, dwFlags;
        public short wShowWindow, cbReserved2;
        public IntPtr lpReserved2, hStdInput, hStdOutput, hStdError;
    }
    [StructLayout(LayoutKind.Sequential)]
    struct PROCESS_INFORMATION { public IntPtr hProcess, hThread; public int dwProcessId, dwThreadId; }

    [DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    static extern bool CreateProcessW(string app, StringBuilder cmd, IntPtr pa, IntPtr ta, bool inherit,
        uint flags, IntPtr env, string dir, ref STARTUPINFO si, out PROCESS_INFORMATION pi);
    [DllImport("kernel32.dll")]
    static extern bool CloseHandle(IntPtr h);

    public static int StartNewConsole(string commandLine, string dir, string title) {
        var si = new STARTUPINFO();
        si.cb = Marshal.SizeOf(typeof(STARTUPINFO));
        si.lpTitle = title;
        PROCESS_INFORMATION pi;
        const uint CREATE_NEW_CONSOLE = 0x10;
        if (!CreateProcessW(null, new StringBuilder(commandLine), IntPtr.Zero, IntPtr.Zero, false,
                CREATE_NEW_CONSOLE, IntPtr.Zero, dir, ref si, out pi))
            throw new Win32Exception();
        CloseHandle(pi.hThread);
        CloseHandle(pi.hProcess);
        return pi.dwProcessId;
    }
}
'@
    }
    $dir = if ($WorkDir) { $WorkDir } else { $RepoRoot }
    [YuNative]::StartNewConsole($CommandLine, $dir, $Title)
}

function Test-ExeBuilt {
    if (Test-Path -LiteralPath $Exe) { return $true }
    Write-Fail "找不到 $Exe，请先构建 exe（$(Get-Hint BuildExe)）"
    $false
}

function Test-Initialized {
    if (Test-Path -LiteralPath (Join-Path $HomeDir 'config.env')) { return $true }
    Write-Fail "尚未初始化（$HomeDir 下没有 config.env）：先前台运行（$(Get-Hint Run)）并在浏览器里完成初始化"
    $false
}

# Test-NoDesktopInstance 同一目录（同一端口）已有桌面 / 前台实例时不能再启动系统服务。
function Test-NoDesktopInstance {
    $url = Get-ConfiguredUrl
    $info = Get-InstanceInfo $url
    if ($info -and $info.mode -ne 'service') {
        Write-Fail "$(Format-Mode $info.mode)正在使用 $url，请先退出它再启动系统服务"
        return $false
    }
    $true
}

function Invoke-ExeService([string]$Sub) { Invoke-Logged $Exe @('service', $Sub, '--home', $HomeDir) }

# ── 版本检查 ──────────────────────────────────────────

function Get-ToolVersion([string]$Command, [string[]]$Arguments, [string]$Pattern) {
    if (-not (Get-Command $Command -ErrorAction SilentlyContinue)) { return $null }
    $eap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try { $out = (& $Command @Arguments 2>&1 | Out-String) } catch { return '' } finally { $ErrorActionPreference = $eap }
    if ($out -match $Pattern) { $Matches[1] } else { '' }
}

function Test-MinVersion([string]$Actual, [string]$Minimum) {
    if ($Actual -notmatch '^\d+(\.\d+){0,3}') { return $false }
    $a = $Matches[0]
    if ($a -notmatch '\.') { $a += '.0' }
    [version]$a -ge [version]$Minimum
}

function Get-PortOwner([int]$Port) {
    $c = Get-NetTCPConnection -State Listen -LocalPort $Port -ErrorAction SilentlyContinue | Select-Object -First 1
    if (-not $c) { return $null }
    $p = Get-Process -Id $c.OwningProcess -ErrorAction SilentlyContinue
    if ($p) { "$($p.ProcessName)（PID $($p.Id)）" } else { "PID $($c.OwningProcess)" }
}

function Update-SessionPath {
    $env:Path = [Environment]::GetEnvironmentVariable('Path', 'Machine') + ';' + [Environment]::GetEnvironmentVariable('Path', 'User')
}

# ── 动作 ──────────────────────────────────────────────

function Invoke-YuCheckEnv {
    $counts = @{ ok = 0; fail = 0; warn = 0 }
    $check = { param($state, $label, $hint) Write-Check $state $label $hint; if ($counts.ContainsKey($state)) { $counts[$state]++ } }
    Write-Step '环境自检'
    foreach ($t in @(
            @{ Name = 'Go'; Cmd = 'go'; Args = @('version'); Pattern = 'go(\d+\.\d+(?:\.\d+)?)'; Min = '1.24' },
            @{ Name = 'Node.js'; Cmd = 'node'; Args = @('--version'); Pattern = 'v(\d+\.\d+\.\d+)'; Min = '18.12' },
            @{ Name = 'pnpm'; Cmd = 'pnpm'; Args = @('--version'); Pattern = '(\d+\.\d+\.\d+)'; Min = '9.0.2' },
            @{ Name = 'Git'; Cmd = 'git'; Args = @('--version'); Pattern = '(\d+\.\d+\.\d+)'; Min = '2.0' })) {
        $v = Get-ToolVersion $t.Cmd $t.Args $t.Pattern
        if ($null -eq $v) { & $check fail "$($t.Name) 未安装（需要 ≥ $($t.Min)）" "$(Get-Hint InstallDeps) 可自动安装" }
        elseif (Test-MinVersion $v $t.Min) { & $check ok "$($t.Name) $v" }
        else { & $check fail "$($t.Name) $v 版本过低（需要 ≥ $($t.Min)）" "$(Get-Hint InstallDeps) 可自动升级" }
    }
    if (Test-Path -LiteralPath (Join-Path $WebDir 'node_modules')) { & $check ok '前端依赖已安装' }
    else { & $check warn '前端依赖未安装' "构建前端前需要安装：$(Get-Hint InstallDeps)" }
    if (Test-Path -LiteralPath $Exe) {
        & $check ok "已构建：$Exe（$(Get-ToolVersion $Exe @('version') '(minio-yu [^\r\n]*)')）"
    } else { & $check warn "尚未构建 $Exe" "$(Get-Hint BuildExe) 构建" }

    $url = Get-ConfiguredUrl
    $info = Get-InstanceInfo $url
    foreach ($p in @(@{ Name = 'Web'; Port = (Get-AddressPort (Get-WebAddress) 9001) }, @{ Name = 'S3'; Port = (Get-AddressPort (Get-ApiAddress) 9000) })) {
        $owner = Get-PortOwner $p.Port
        if (-not $owner) { & $check ok "$($p.Name) 端口 $($p.Port) 空闲" }
        elseif ($info) { & $check ok "$($p.Name) 端口 $($p.Port) 由正在运行的 MinIO Yu 使用（$(Format-Mode $info.mode)）" }
        else { & $check fail "$($p.Name) 端口 $($p.Port) 被 $owner 占用" "修改 $HomeDir\config.env 中的 YU_WEB_ADDRESS / MINIO_ADDRESS，或停止占用端口的程序" }
    }
    $root = [IO.Path]::GetPathRoot($HomeDir)
    $freeGB = [math]::Round((New-Object IO.DriveInfo $root).AvailableFreeSpace / 1GB, 1)
    if ($freeGB -ge 2) { & $check ok "磁盘 $root 剩余 $freeGB GB" } else { & $check fail "磁盘 $root 只剩 $freeGB GB（至少 2 GB）" }
    Write-Check info "系统服务 ${ServiceName}：$(Format-ServiceState (Get-ServiceState))"
    if ($info) { Write-Check info "MinIO Yu 运行中（$(Format-Mode $info.mode)）：$url" } else { Write-Check info "MinIO Yu 未运行（配置的网址 $url）" }

    Write-Line ("通过 {0} 项，未通过 {1} 项，提醒 {2} 项" -f $counts.ok, $counts.fail, $counts.warn) $(if ($counts.fail) { 'Red' } else { 'Green' })
    if ($counts.fail) { 1 } else { 0 }
}

function Install-WithWinget([string]$Id, [string]$Name, [string]$Url) {
    if (-not (Get-Command winget -ErrorAction SilentlyContinue)) {
        Write-Fail "没有 winget，请手动安装 ${Name}：$Url"
        return 1
    }
    Write-Step "用 winget 安装 $Name（$Id）"
    $code = Invoke-Logged winget @('install', '-e', '--id', $Id, '--accept-source-agreements', '--accept-package-agreements')
    if ($code) { Write-Fail "安装 $Name 失败（退出码 $code）"; return 1 }
    Update-SessionPath
    0
}

function Invoke-YuInstallDeps {
    $failed = 0
    $go = Get-ToolVersion go @('version') 'go(\d+\.\d+(?:\.\d+)?)'
    if ($go -and (Test-MinVersion $go '1.24')) { Write-OK "Go $go 已安装" }
    else { $failed += Install-WithWinget 'GoLang.Go' 'Go' 'https://go.dev/dl/' }
    $node = Get-ToolVersion node @('--version') 'v(\d+\.\d+\.\d+)'
    if ($node -and (Test-MinVersion $node '18.12')) { Write-OK "Node.js $node 已安装" }
    else { $failed += Install-WithWinget 'OpenJS.NodeJS.LTS' 'Node.js' 'https://nodejs.org/' }
    if ($failed) { return 1 }

    $pnpm = Get-ToolVersion pnpm @('--version') '(\d+\.\d+\.\d+)'
    if ($pnpm -and (Test-MinVersion $pnpm '9.0.2')) { Write-OK "pnpm $pnpm 已安装" }
    else {
        Write-Step '安装 pnpm：npm install -g pnpm@9'
        $code = Invoke-Logged npm @('install', '-g', 'pnpm@9')
        if ($code) { Write-Fail "安装 pnpm 失败（退出码 $code）"; return 1 }
        Update-SessionPath
    }
    Write-Step '安装前端依赖：pnpm install --frozen-lockfile'
    $code = Invoke-Logged pnpm @('install', '--frozen-lockfile') $WebDir
    if ($code) { Write-Fail "前端依赖安装失败（退出码 $code）"; return $code }
    Write-OK '依赖已就绪'
    0
}

function Invoke-YuBuildWeb { Invoke-BuildScript @('-WebOnly', '-Force') }

function Invoke-YuBuildExe { Invoke-BuildScript @('-Quick') }

function Invoke-YuRelease {
    $v = $Version
    if (-not $v -and $script:Interactive) { $v = (Read-Host '版本号（如 v1.0.0，直接回车使用 dev-<提交号>）').Trim() }
    $a = @()
    if ($v) { $a = @('-Version', $v) }
    Invoke-BuildScript $a
}

function Invoke-YuRun {
    if (-not (Test-Path -LiteralPath $Exe)) {
        Write-Step '还没有构建 exe，先构建'
        $code = Invoke-YuBuildExe
        if ($code) { return $code }
    }
    $url = Get-ConfiguredUrl
    $info = Get-InstanceInfo $url
    if ($info) {
        Write-OK "MinIO Yu 已在运行（$(Format-Mode $info.mode)）：$url"
        return 0
    }
    New-Item -ItemType Directory -Force -Path $HomeDir | Out-Null
    Write-Step "在新窗口前台运行：minio-yu run --home $HomeDir"
    [void](Start-InNewWindow 'MinIO Yu' "`"$Exe`" run --home `"$HomeDir`"" $HomeDir)
    $info = Wait-Instance $url 60
    if (-not $info) {
        Write-Fail "60 秒内没有在 $url 检测到 MinIO Yu，请查看新窗口里的输出（端口被占用时程序会改用其他端口并在窗口里显示网址）"
        return 1
    }
    if ($info.initialized) { Write-OK "已在新窗口运行：$url（关闭该窗口即停止）" }
    else { Write-OK "已启动，首次使用请在浏览器打开 $url 完成初始化（关闭该窗口即停止）" }
    0
}

function Invoke-YuDev {
    if (-not (Test-Path -LiteralPath (Join-Path $WebDir 'node_modules'))) {
        Write-Fail "前端依赖未安装，请先安装依赖（$(Get-Hint InstallDeps)）"
        return 1
    }
    $url = Get-ConfiguredUrl
    if (Get-InstanceInfo $url) { Write-OK "后端已在运行：$url" }
    else {
        $code = Invoke-YuRun
        if ($code) { return $code }
    }
    Write-Step "在新窗口启动前端开发服务器（Vite 热更新，接口转发到 $url）"
    $saved = $env:VITE_PROXY_TARGET
    $env:VITE_PROXY_TARGET = $url
    try { [void](Start-InNewWindow 'MinIO Yu Dev' "`"$env:ComSpec`" /k pnpm dev" $WebDir) } finally { $env:VITE_PROXY_TARGET = $saved }
    Write-OK 'Vite 启动后会在新窗口显示地址并自动打开浏览器；关闭窗口即停止'
    0
}

function Invoke-YuOpen {
    $url = Get-ConfiguredUrl
    if (-not (Get-InstanceInfo $url)) {
        Write-Fail "MinIO Yu 没有在运行（$url）：可以前台运行（$(Get-Hint Run)）或启动系统服务（$(Get-Hint ServiceStart)）"
        return 1
    }
    Start-Process "$url/"
    Write-OK "已在浏览器打开 $url"
    0
}

function Invoke-YuServiceStart {
    if (-not ((Test-ExeBuilt) -and (Test-Initialized) -and (Test-NoDesktopInstance))) { return 1 }
    $st = Get-ServiceState
    if (-not $st) {
        Write-Step "服务尚未安装：先安装并启动，开机自启保持关闭（可用 $(Get-Hint AutostartToggle) 打开）"
        $code = Invoke-ExeService install
        if ($code) { return $code }
        $code = Invoke-ExeService disable
    } elseif ($st.Running) {
        Write-OK '系统服务已在运行'
        return 0
    } else {
        $code = Invoke-ExeService start
    }
    if ($code) { return $code }
    Write-OK "系统服务已启动：$(Get-ConfiguredUrl)"
    0
}

function Invoke-YuServiceStop {
    if (-not (Test-ExeBuilt)) { return 1 }
    $st = Get-ServiceState
    if (-not $st) { Write-Fail '系统服务未安装'; return 1 }
    if (-not $st.Running) { Write-OK '系统服务已是停止状态'; return 0 }
    $code = Invoke-ExeService stop
    if ($code) { return $code }
    Write-OK '系统服务已停止'
    0
}

function Invoke-YuServiceRestart {
    if (-not (Test-ExeBuilt)) { return 1 }
    if (-not (Get-ServiceState)) { Write-Fail '系统服务未安装'; return 1 }
    $code = Invoke-ExeService restart
    if ($code) { return $code }
    Write-OK "系统服务已重启：$(Get-ConfiguredUrl)"
    0
}

function Invoke-YuServiceStatus {
    if (Test-Path -LiteralPath $Exe) {
        $code = Invoke-ExeService status
        if ($code) { return $code }
    } else {
        Write-Line "系统服务 ${ServiceName}：$(Format-ServiceState (Get-ServiceState))"
    }
    $url = Get-ConfiguredUrl
    $info = Get-InstanceInfo $url
    if ($info) { Write-Line "网页入口: $url（$(Format-Mode $info.mode)，minio $($info.minio)）" }
    else { Write-Line "网页入口: $url（未运行）" }
    0
}

function Invoke-YuServiceInstall {
    if (-not ((Test-ExeBuilt) -and (Test-Initialized) -and (Test-NoDesktopInstance))) { return 1 }
    Invoke-ExeService install
}

function Invoke-YuServiceUninstall {
    if (-not (Test-ExeBuilt)) { return 1 }
    if (-not (Get-ServiceState)) { Write-OK '系统服务未安装，无需卸载'; return 0 }
    Invoke-ExeService uninstall
}

function Invoke-YuAutostartOn {
    if (-not ((Test-ExeBuilt) -and (Test-Initialized))) { return 1 }
    $code = Invoke-ExeService enable
    if ($code) { return $code }
    $st = Get-ServiceState
    if ($st -and -not $st.Running) { Write-Line "服务会在下次开机时自动启动；现在启动请选 $(Get-Hint ServiceStart)" DarkGray }
    0
}

function Invoke-YuAutostartOff {
    if (-not (Test-ExeBuilt)) { return 1 }
    if (-not (Get-ServiceState)) { Write-OK '系统服务未安装，开机自启本来就是关闭的'; return 0 }
    Invoke-ExeService disable
}

# Show-LogTail 显示日志末尾若干行；有控制台输入时继续追加显示新内容，按 Q 返回。
function Show-LogTail([string]$Path, [int]$Lines = 40) {
    Get-Content -LiteralPath $Path -Tail $Lines -Encoding UTF8 | ForEach-Object { Write-Host $_ }
    $canPoll = $true
    try { if ([Console]::IsInputRedirected) { $canPoll = $false } else { [void][Console]::KeyAvailable } } catch { $canPoll = $false }
    if (-not $canPoll) { return 0 }
    Write-Host "—— 正在实时显示 $Path，按 Q 返回 ——" -ForegroundColor DarkGray
    $pos = (Get-Item -LiteralPath $Path).Length
    $decoder = [Text.Encoding]::UTF8.GetDecoder()
    $buf = New-Object byte[] 65536
    $chars = New-Object char[] 65537
    while ($true) {
        while ([Console]::KeyAvailable) {
            $k = [Console]::ReadKey($true)
            if ($k.Key -eq 'Q' -or $k.Key -eq 'Escape') { return 0 }
        }
        if (Test-Path -LiteralPath $Path) {
            $fs = [IO.File]::Open($Path, 'Open', 'Read', 'ReadWrite, Delete')
            try {
                if ($fs.Length -lt $pos) { $pos = 0 }
                [void]$fs.Seek($pos, 'Begin')
                while (($n = $fs.Read($buf, 0, $buf.Length)) -gt 0) {
                    $c = $decoder.GetChars($buf, 0, $n, $chars, 0)
                    Write-Host -NoNewline ([string]::new($chars, 0, $c))
                    $pos += $n
                }
            } finally { $fs.Dispose() }
        }
        Start-Sleep -Milliseconds 500
    }
}

function Invoke-YuLogs {
    $name = 'minio.log'
    if ($script:Interactive) {
        $c = (Read-Host '查看哪个日志？1) minio.log 文件存储（默认）  2) launcher.log 启动器').Trim()
        if ($c -eq '2') { $name = 'launcher.log' }
    }
    $path = Join-Path $HomeDir "logs\$name"
    if (-not (Test-Path -LiteralPath $path)) {
        Write-Fail "日志文件不存在：$path（程序还没有在这个目录运行过？）"
        return 1
    }
    Show-LogTail $path
}

function Invoke-YuResetPassword {
    if (-not ((Test-ExeBuilt) -and (Test-Initialized))) { return 1 }
    Write-Step "重置管理员密码（$HomeDir）"
    # 不经过管道：minio-yu 要在控制台里隐藏输入的密码
    & $Exe passwd --home $HomeDir
    $code = $LASTEXITCODE
    if ($code) { Write-Fail "重置失败（退出码 $code）"; return $code }
    Write-OK '已更新管理员密码'
    $st = Get-ServiceState
    if ($st -and $st.Running) {
        if ($script:Interactive -and (Read-Host '系统服务正在运行，重启后新密码才生效。现在重启？(Y/n)').Trim() -notmatch '^[nN]') {
            return (Invoke-YuAction 'ServiceRestart')
        }
        Write-Warn "系统服务正在运行，重启服务（$(Get-Hint ServiceRestart)）后新密码生效"
    }
    0
}

function Invoke-YuBackup {
    $cfg = Join-Path $HomeDir 'config.env'
    if (-not (Test-Path -LiteralPath $cfg)) { Write-Fail "找不到配置文件：$cfg"; return 1 }
    $dir = Join-Path $HomeDir 'backup'
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    $dst = Join-Path $dir ("config-{0}.env" -f (Get-Date -Format 'yyyyMMdd-HHmmss'))
    Copy-Item -LiteralPath $cfg -Destination $dst
    Write-OK "已备份到 $dst（内含管理员密码，请妥善保管）"
    0
}

function Invoke-YuUpdate {
    $eap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $branch = (& git -C $RepoRoot rev-parse --abbrev-ref HEAD 2>$null)
        $upstream = (& git -C $RepoRoot rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>$null)
        if ($LASTEXITCODE -ne 0 -or -not $upstream) {
            Write-Fail "当前分支 $branch 没有上游分支，无法自动更新。设置方法：git branch --set-upstream-to=origin/<分支名>"
            return 1
        }
        $before = (& git -C $RepoRoot rev-parse HEAD 2>$null)
    } finally { $ErrorActionPreference = $eap }
    Write-Step "拉取 $upstream（git pull --ff-only）"
    $code = Invoke-Logged git @('-C', $RepoRoot, 'pull', '--ff-only')
    if ($code) { Write-Fail "git pull 失败（退出码 $code）：本地有冲突的改动或分支已分叉，请手动处理"; return $code }
    $after = (& git -C $RepoRoot rev-parse HEAD 2>$null)
    if ($after -eq $before) { Write-OK '代码已是最新，无需重新构建'; return 0 }
    Write-OK "已更新：$($before.Substring(0, 9))..$($after.Substring(0, 9))"
    [void](Invoke-Logged git @('-C', $RepoRoot, 'log', '--oneline', "$before..$after"))
    Write-Step '重新构建'
    Invoke-YuBuildExe
}

function Invoke-YuShortcut {
    $dir = if ($ShortcutDir) { Resolve-FullPath $ShortcutDir } else { [Environment]::GetFolderPath('Desktop') }
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    $path = Join-Path $dir 'MinIO Yu.lnk'
    $target = "$env:SystemRoot\System32\WindowsPowerShell\v1.0\powershell.exe"
    $arguments = "-NoProfile -ExecutionPolicy Bypass -STA -WindowStyle Hidden -File `"$PanelScript`""
    $icon = "$IconFile,0"
    $shell = New-Object -ComObject WScript.Shell
    $lnk = $shell.CreateShortcut($path)
    if ((Test-Path -LiteralPath $path) -and $lnk.TargetPath -eq $target -and $lnk.Arguments -eq $arguments -and $lnk.IconLocation -eq $icon) {
        Write-OK "快捷方式已存在：$path"
        return 0
    }
    $lnk.TargetPath = $target
    $lnk.Arguments = $arguments
    $lnk.WorkingDirectory = $RepoRoot
    $lnk.IconLocation = $icon
    $lnk.Description = 'MinIO Yu 控制面板'
    $lnk.WindowStyle = 7
    $lnk.Save()
    Write-OK "已创建快捷方式：$path（双击打开 MinIO Yu 控制面板）"
    0
}

# ── 调度与菜单 ────────────────────────────────────────

function Resolve-RunAction([string]$Name) {
    foreach ($k in $ActionTable.Keys) { if ($k -ieq $Name) { return $k } }
    $null
}

function Resolve-MenuAction([string]$Key, [switch]$Service) {
    $k = "$Key".Trim().ToLowerInvariant()
    if ($Service) { return $ServiceKeys[$k] }
    $MenuKeys[$k]
}

function Resolve-AutostartToggle {
    $st = Get-ServiceState
    if ($st -and $st.Autostart) { 'AutostartOff' } else { 'AutostartOn' }
}

function Invoke-YuAction([string]$Action) {
    Write-LogLine "--- $Action ($($ActionTable[$Action])) ---"
    try {
        if ($AdminActions -contains $Action -and -not (Test-Admin)) { return [int](Invoke-Elevated $Action) }
        $result = & "Invoke-Yu$Action"
        [int]($result | Select-Object -Last 1)
    } catch {
        Write-Fail "$($ActionTable[$Action])出错：$($_.Exception.Message)"
        1
    }
}

function Show-Result([string]$Action, [int]$Code) {
    if ($Code -eq 0) { Write-Line "✓ $($ActionTable[$Action])：完成" Green }
    else { Write-Line "✗ $($ActionTable[$Action])：失败（退出码 $Code），日志 $script:LogPath" Red }
}

function Show-Menu {
    while ($true) {
        $url = Get-ConfiguredUrl
        $info = Get-InstanceInfo $url
        Write-Host ''
        Write-Host '===== MinIO Yu 快捷菜单 =====' -ForegroundColor Cyan
        Write-Host "  运行目录  $HomeDir" -ForegroundColor DarkGray
        Write-Host "  程序      $Exe$(if (-not (Test-Path -LiteralPath $Exe)) { '（未构建）' })" -ForegroundColor DarkGray
        if ($info) { Write-Host "  状态      运行中（$(Format-Mode $info.mode)）$url" -ForegroundColor Green }
        else { Write-Host "  状态      未运行（$url）" -ForegroundColor DarkGray }
        Write-Host '【环境】' -ForegroundColor Magenta
        Write-Host '  1) 环境自检（Go / Node / pnpm / Git / 端口占用 / 磁盘空间）'
        Write-Host '  2) 安装或修复依赖（winget 安装 Go 和 Node，启用 pnpm，安装前端依赖）'
        Write-Host '【构建】' -ForegroundColor Magenta
        Write-Host '  3) 构建前端      4) 构建 exe（快速：只编 Windows，前端没改则跳过）'
        Write-Host '  5) 打包发布（Windows + Linux + 校验和）'
        Write-Host '【运行】' -ForegroundColor Magenta
        Write-Host '  6) 前台运行（新窗口看日志）   7) 开发模式（Vite 热更新 + 后端）'
        Write-Host '  8) 打开控制台'
        Write-Host '【服务】' -ForegroundColor Magenta
        Write-Host '  S) 服务管理：s 启动 / p 停止 / r 重启 / v 状态 / i 安装 / u 卸载 / a 开机自启开关'
        Write-Host '【维护】' -ForegroundColor Magenta
        Write-Host '  9) 查看实时日志   10) 重置管理员密码   11) 备份配置'
        Write-Host '  12) 更新代码（git pull 后重新构建）   13) 创建桌面快捷方式'
        Write-Host '  0) 退出'
        $choice = "$(Read-Host '请选择')".Trim()
        if ($choice -eq '0') { return }
        if (-not $choice) { continue }
        if ($choice -ieq 'S') {
            Write-Host "  系统服务：$(Format-ServiceState (Get-ServiceState))" -ForegroundColor DarkGray
            Write-Host '  s=启动  p=停止  r=重启  v=状态  i=安装  u=卸载  a=开机自启开关' -ForegroundColor DarkGray
            $key = "$(Read-Host '选择操作（直接回车返回）')".Trim()
            if (-not $key) { continue }
            $action = Resolve-MenuAction $key -Service
        } else {
            $action = Resolve-MenuAction $choice
        }
        if (-not $action) { Write-Fail "无效选择：$choice"; continue }
        if ($action -eq 'AutostartToggle') { $action = Resolve-AutostartToggle }
        Show-Result $action (Invoke-YuAction $action)
    }
}

if ($MyInvocation.InvocationName -ne '.') {
    try { [Console]::OutputEncoding = [Text.Encoding]::UTF8 } catch { }
    $OutputEncoding = $Utf8NoBom
    Initialize-Log
    if ($Run) {
        $action = Resolve-RunAction $Run
        if (-not $action) {
            Write-Fail "未知动作：$Run"
            Write-Host "可用动作：$($ActionTable.Keys -join ', ')"
            exit 2
        }
        $code = Invoke-YuAction $action
        if ($code) { Write-Line "✗ $($ActionTable[$action])：失败（退出码 $code），日志 $script:LogPath" Red }
        exit $code
    }
    $script:Interactive = $true
    Write-Host "日志：$script:LogPath" -ForegroundColor DarkGray
    Show-Menu
    exit 0
}
