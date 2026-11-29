<#
.SYNOPSIS
  构建 MinIO Yu：前端（源码没变就跳过）+ 单个 minio-yu 程序；发布模式生成 Windows / Linux 发布物与校验和。

.EXAMPLE
  .\scripts\build-release.ps1 -Quick              # 本机调试版：dist\local\minio-yu.exe
  .\scripts\build-release.ps1 -Quick -Force       # 同上，强制重建前端
  .\scripts\build-release.ps1 -WebOnly            # 只构建前端
  .\scripts\build-release.ps1 -Version v1.0.0     # 发布：dist\v1.0.0\ 下的 exe、tar.gz、SHA256SUMS.txt
  .\scripts\build-release.ps1 -SkipWeb -Targets windows   # CI：使用已下载的前端产物，只编 Windows
#>
[CmdletBinding()]
param(
    [string]$Version,
    [switch]$Quick,
    [switch]$Force,
    [switch]$WebOnly,
    [switch]$SkipWeb,
    [string[]]$Targets = @('windows', 'linux')
)

$RepoRoot = Split-Path -Parent $PSScriptRoot
$WebDir = Join-Path $RepoRoot 'web-console'
$EmbedDir = Join-Path $RepoRoot 'pkg\yuconsoleassets\dist'
# 放在 dist 外：dist 整个被 go:embed 打进程序
$StampFile = Join-Path $RepoRoot 'pkg\yuconsoleassets\.build-hash'
$LinuxReadme = Join-Path $PSScriptRoot 'release\README-linux.md'
$VersionVar = 'github.com/minio/minio/internal/yulauncher.Version'
# 与 build-release.sh 保持一致（大小写敏感）
$WebExcludedDirs = @('node_modules', 'dist', '.turbo', '.cache', '.git')

function Write-Step([string]$Message) { Write-Host "[*] $Message" -ForegroundColor Cyan }
function Write-OK([string]$Message) { Write-Host "[OK] $Message" -ForegroundColor Green }
function Write-Warn([string]$Message) { Write-Host "[!] $Message" -ForegroundColor Yellow }

# Invoke-Native 运行外部命令并把输出（含 stderr）原样显示；退出码非 0 时抛错。
function Invoke-Native {
    param([string]$File, [string[]]$Arguments, [string]$WorkDir = $RepoRoot)
    $eap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    Push-Location -LiteralPath $WorkDir
    try {
        & $File @Arguments 2>&1 | ForEach-Object { "$_" } | Out-Host
        $code = $LASTEXITCODE
    } finally {
        Pop-Location
        $ErrorActionPreference = $eap
    }
    if ($code -ne 0) { throw "$File $($Arguments -join ' ') 失败（退出码 $code）" }
}

function ConvertTo-Hex([byte[]]$Bytes) {
    ([BitConverter]::ToString($Bytes) -replace '-', '').ToLowerInvariant()
}

function Get-FileSha256([string]$Path) {
    $sha = [Security.Cryptography.SHA256]::Create()
    $stream = [IO.File]::OpenRead($Path)
    try { ConvertTo-Hex $sha.ComputeHash($stream) } finally { $stream.Dispose(); $sha.Dispose() }
}

function Test-ExcludedPath([string]$RelativePath) {
    $parts = $RelativePath -split '/'
    for ($i = 0; $i -lt $parts.Count - 1; $i++) {
        if ($WebExcludedDirs -ccontains $parts[$i]) { return $true }
    }
    $false
}

# Get-GitFiles 列出 git 跟踪的和未被忽略的新文件（相对 $Dir，/ 分隔）；不在 git 仓库里时返回空。
function Get-GitFiles([string]$Dir) {
    $psi = New-Object Diagnostics.ProcessStartInfo 'git', 'ls-files -co --exclude-standard -z'
    $psi.WorkingDirectory = $Dir
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [Text.Encoding]::UTF8
    try { $p = [Diagnostics.Process]::Start($psi) } catch { return @() }
    $stderr = $p.StandardError.ReadToEndAsync()
    $out = $p.StandardOutput.ReadToEnd()
    $p.WaitForExit()
    [void]$stderr.Result
    if ($p.ExitCode -ne 0) { return @() }
    @($out -split "`0" | Where-Object { $_ })
}

# Get-WalkFiles 遍历目录（没有 git 时使用），跳过 $WebExcludedDirs 与目录链接。
function Get-WalkFiles([string]$Root) {
    $pending = New-Object Collections.Generic.Stack[string]
    $pending.Push('')
    while ($pending.Count -gt 0) {
        $rel = $pending.Pop()
        foreach ($item in (New-Object IO.DirectoryInfo (Join-Path $Root $rel)).GetFileSystemInfos()) {
            $isDir = ($item.Attributes -band [IO.FileAttributes]::Directory) -ne 0
            if (-not $isDir) { "$rel$($item.Name)"; continue }
            $isLink = ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0
            if (-not $isLink -and -not ($WebExcludedDirs -ccontains $item.Name)) { $pending.Push("$rel$($item.Name)/") }
        }
    }
}

<#
  Get-WebSourceHash 计算前端源码哈希（build-release.sh 必须用同一算法）：
  文件按相对路径（/ 分隔）序数排序，每个文件一行 "<sha256>  <相对路径>\n"，再对全部行求 SHA256。
#>
function Get-WebSourceHash {
    param([Parameter(Mandatory = $true)][string]$WebDir)
    $root = (Resolve-Path -LiteralPath $WebDir).ProviderPath
    $files = @(Get-GitFiles $root)
    if ($files.Count -eq 0) { $files = @(Get-WalkFiles $root) }
    $files = [string[]]@($files | Where-Object { -not (Test-ExcludedPath $_) -and [IO.File]::Exists((Join-Path $root $_)) })
    [Array]::Sort($files, [StringComparer]::Ordinal)
    $lines = New-Object Text.StringBuilder
    foreach ($f in $files) { [void]$lines.Append("$(Get-FileSha256 (Join-Path $root $f))  $f`n") }
    $sha = [Security.Cryptography.SHA256]::Create()
    try { ConvertTo-Hex $sha.ComputeHash([Text.Encoding]::UTF8.GetBytes($lines.ToString())) } finally { $sha.Dispose() }
}

# Invoke-WebBuild 构建前端并复制到 pkg/yuconsoleassets/dist；源码哈希与上次一致时跳过。返回是否实际构建。
function Invoke-WebBuild {
    param([switch]$Force)
    $hash = Get-WebSourceHash -WebDir $WebDir
    $haveDist = Test-Path -LiteralPath (Join-Path $EmbedDir 'index.html')
    $stamp = if (Test-Path -LiteralPath $StampFile) { ([IO.File]::ReadAllText($StampFile)).Trim() } else { '' }
    if (-not $Force -and $haveDist -and $stamp -eq $hash) {
        Write-OK '前端源码没有变化，跳过前端构建（-Force 可强制重建）'
        return $false
    }
    if (-not (Test-Path -LiteralPath (Join-Path $WebDir 'node_modules'))) {
        Write-Step '安装前端依赖：pnpm install --frozen-lockfile'
        Invoke-Native pnpm @('install', '--frozen-lockfile') $WebDir
    }
    Remove-Item -LiteralPath $StampFile -Force -ErrorAction SilentlyContinue
    Write-Step '构建前端：pnpm build:embed'
    Invoke-Native pnpm @('build:embed') $WebDir
    # 构建过程可能重新生成类型声明文件，以构建后的源码为准
    [IO.File]::WriteAllText($StampFile, (Get-WebSourceHash -WebDir $WebDir))
    Write-OK '前端已构建：pkg\yuconsoleassets\dist'
    $true
}

# Move-LockedFile 让出目标路径：能删就删；文件被运行中的程序占用时改名为 .old。
function Move-LockedFile {
    param([Parameter(Mandatory = $true)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { return }
    try {
        [IO.File]::Delete($Path)
        return
    } catch [UnauthorizedAccessException], [IO.IOException] {
    }
    $old = "$Path.old"
    try { [IO.File]::Delete($old) } catch { $old = "$Path.$(Get-Date -Format 'yyyyMMddHHmmss').old" }
    [IO.File]::Move($Path, $old)
    Write-Warn "$(Split-Path -Leaf $Path) 正在运行，旧文件已改名为 $(Split-Path -Leaf $old)，重启程序后生效"
}

# Invoke-ExeBuild 编译 minio-yu；Windows 目标先生成图标与版本信息资源。
function Invoke-ExeBuild {
    param(
        [Parameter(Mandatory = $true)][string]$GOOS,
        [string]$GOARCH = 'amd64',
        [Parameter(Mandatory = $true)][string]$Out,
        [Parameter(Mandatory = $true)][string]$Version
    )
    $syso = $null
    if ($GOOS -eq 'windows') {
        $syso = Join-Path $RepoRoot "rsrc_windows_$GOARCH.syso"
        Invoke-Native go @('run', './scripts/winres', '-version', $Version, '-arch', $GOARCH, '-out', $syso)
    }
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Out) | Out-Null
    $tmp = "$Out.tmp"
    $saved = @{}
    foreach ($k in 'GOOS', 'GOARCH', 'CGO_ENABLED') { $saved[$k] = [Environment]::GetEnvironmentVariable($k, 'Process') }
    try {
        $env:GOOS = $GOOS
        $env:GOARCH = $GOARCH
        $env:CGO_ENABLED = '0'
        Invoke-Native go @('build', '-trimpath', '-ldflags', "-s -w -X $VersionVar=$Version", '-o', $tmp, '.')
    } finally {
        foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k], 'Process') }
        if ($syso) { Remove-Item -LiteralPath $syso -Force -ErrorAction SilentlyContinue }
    }
    Move-LockedFile -Path $Out
    [IO.File]::Move($tmp, $Out)
}

function Set-TarField([byte[]]$Header, [int]$Offset, [int]$Length, [byte[]]$Value) {
    if ($Value.Length -gt $Length) { throw "tar 字段超长（偏移 $Offset）" }
    [Array]::Copy($Value, 0, $Header, $Offset, $Value.Length)
}

function ConvertTo-TarOctal([long]$Value, [int]$Length) {
    [Text.Encoding]::ASCII.GetBytes([Convert]::ToString($Value, 8).PadLeft($Length - 1, '0') + "`0")
}

<#
  New-TarGz 写 ustar 格式的 .tar.gz。在 Windows 上打包 Linux 程序必须自己写文件权限（tar.exe 取不到可执行位）。
  每个条目：@{ Name = 'dir/'; Directory = $true } 或 @{ Name; Source = 文件路径 | Bytes = 内容; Mode = 493(0755) / 420(0644) }
#>
function New-TarGz {
    param([Parameter(Mandatory = $true)][string]$Path, [Parameter(Mandatory = $true)][hashtable[]]$Entries)
    $mtime = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    $file = [IO.File]::Create($Path)
    $gz = New-Object IO.Compression.GZipStream($file, [IO.Compression.CompressionLevel]::Optimal)
    try {
        foreach ($e in $Entries) {
            $source = $null
            $size = 0
            if ($e.Directory) {
                $type = '5'
                $mode = 493
            } else {
                $type = '0'
                $mode = if ($e.Mode) { $e.Mode } else { 420 }
                if ($e.Source) {
                    $source = [IO.File]::OpenRead($e.Source)
                    $size = $source.Length
                } else {
                    $size = $e.Bytes.Length
                }
            }
            $h = New-Object byte[] 512
            Set-TarField $h 0 100 ([Text.Encoding]::UTF8.GetBytes($e.Name))
            Set-TarField $h 100 8 (ConvertTo-TarOctal $mode 8)
            Set-TarField $h 108 8 (ConvertTo-TarOctal 0 8)
            Set-TarField $h 116 8 (ConvertTo-TarOctal 0 8)
            Set-TarField $h 124 12 (ConvertTo-TarOctal $size 12)
            Set-TarField $h 136 12 (ConvertTo-TarOctal $mtime 12)
            Set-TarField $h 148 8 ([Text.Encoding]::ASCII.GetBytes('        '))
            $h[156] = [byte][char]$type
            Set-TarField $h 257 8 ([Text.Encoding]::ASCII.GetBytes("ustar`0" + '00'))
            Set-TarField $h 265 32 ([Text.Encoding]::ASCII.GetBytes('root'))
            Set-TarField $h 297 32 ([Text.Encoding]::ASCII.GetBytes('root'))
            $sum = 0
            foreach ($b in $h) { $sum += $b }
            Set-TarField $h 148 8 ([Text.Encoding]::ASCII.GetBytes([Convert]::ToString($sum, 8).PadLeft(6, '0') + "`0 "))
            $gz.Write($h, 0, 512)
            if ($source) {
                try { $source.CopyTo($gz) } finally { $source.Dispose() }
            } elseif ($size) {
                $gz.Write([byte[]]$e.Bytes, 0, $size)
            }
            $pad = (512 - $size % 512) % 512
            if ($pad) { $gz.Write((New-Object byte[] $pad), 0, $pad) }
        }
        $gz.Write((New-Object byte[] 1024), 0, 1024)
    } finally {
        $gz.Dispose()
        $file.Dispose()
    }
}

# Write-Sha256Sums 生成与 sha256sum -c 兼容的 SHA256SUMS.txt。
function Write-Sha256Sums {
    param([Parameter(Mandatory = $true)][string]$Dir, [Parameter(Mandatory = $true)][string[]]$Files)
    $names = [string[]]@($Files)
    [Array]::Sort($names, [StringComparer]::Ordinal)
    $text = -join ($names | ForEach-Object { "$(Get-FileSha256 (Join-Path $Dir $_))  $_`n" })
    [IO.File]::WriteAllText((Join-Path $Dir 'SHA256SUMS.txt'), $text, (New-Object Text.UTF8Encoding $false))
}

# Get-DefaultVersion 返回 dev-<短提交号>，已跟踪文件有未提交改动时加 -dirty；没有 git 时为 dev。
function Get-DefaultVersion {
    $eap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $sha = & git -C $RepoRoot rev-parse --short HEAD 2>$null
        if ($LASTEXITCODE -ne 0 -or -not $sha) { return 'dev' }
        $dirty = & git -C $RepoRoot status --porcelain --untracked-files=no 2>$null
        if ($dirty) { "dev-$sha-dirty" } else { "dev-$sha" }
    } catch {
        'dev'
    } finally {
        $ErrorActionPreference = $eap
    }
}

function Invoke-Release([string]$Version, [string[]]$Targets) {
    $dir = Join-Path $RepoRoot "dist\$Version"
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    $artifacts = @()
    if ($Targets -contains 'windows') {
        $name = "minio-yu-$Version-windows-amd64.exe"
        Write-Step "编译 windows/amd64 → $name"
        Invoke-ExeBuild -GOOS windows -Out (Join-Path $dir $name) -Version $Version
        $artifacts += $name
    }
    if ($Targets -contains 'linux') {
        $base = "minio-yu-$Version-linux-amd64"
        $stage = Join-Path $dir '.stage'
        $bin = Join-Path $stage 'minio-yu'
        Write-Step "编译 linux/amd64 → $base.tar.gz"
        Invoke-ExeBuild -GOOS linux -Out $bin -Version $Version
        $readme = ([IO.File]::ReadAllText($LinuxReadme)).Replace('{{VERSION}}', $Version) -replace "`r`n", "`n"
        New-TarGz -Path (Join-Path $dir "$base.tar.gz") -Entries @(
            @{ Name = "$base/"; Directory = $true },
            @{ Name = "$base/minio-yu"; Source = $bin; Mode = 493 },
            @{ Name = "$base/README.md"; Bytes = [Text.Encoding]::UTF8.GetBytes($readme); Mode = 420 }
        )
        Remove-Item -LiteralPath $stage -Recurse -Force
        $artifacts += "$base.tar.gz"
    }
    Write-Sha256Sums -Dir $dir -Files $artifacts
    Write-OK "发布物：$dir"
    foreach ($a in $artifacts + 'SHA256SUMS.txt') {
        Write-Host ('      {0,-48} {1,8:N1} MB' -f $a, ((Get-Item -LiteralPath (Join-Path $dir $a)).Length / 1MB))
    }
}

function Invoke-Main {
    $targetList = @($Targets | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim().ToLowerInvariant() } | Where-Object { $_ })
    foreach ($t in $targetList) {
        if (@('windows', 'linux') -notcontains $t) { throw "不支持的目标平台：$t（可选 windows、linux）" }
    }
    $v = if ($Version) { $Version } else { Get-DefaultVersion }
    if ($v -notmatch '^[0-9A-Za-z][0-9A-Za-z._+-]*$') { throw "版本号只能包含字母、数字和 . _ + -：$v" }
    Write-Host "MinIO Yu 构建  版本 $v" -ForegroundColor Magenta

    if ($WebOnly) {
        [void](Invoke-WebBuild -Force:$Force)
        return
    }
    if ($SkipWeb) {
        if (-not (Test-Path -LiteralPath (Join-Path $EmbedDir 'index.html'))) {
            throw '缺少前端产物 pkg\yuconsoleassets\dist\index.html：去掉 -SkipWeb 让脚本构建前端'
        }
        Write-OK '使用现有前端产物（-SkipWeb）'
    } else {
        [void](Invoke-WebBuild -Force:$Force)
    }

    if ($Quick) {
        $out = Join-Path $RepoRoot 'dist\local\minio-yu.exe'
        Write-Step '编译 windows/amd64 → dist\local\minio-yu.exe'
        Invoke-ExeBuild -GOOS windows -Out $out -Version $v
        Write-OK "完成：$out"
        return
    }
    Invoke-Release -Version $v -Targets $targetList
}

if ($MyInvocation.InvocationName -ne '.') {
    # 输出被 yu.ps1 或 CI 读取时按 UTF-8 解码
    try { [Console]::OutputEncoding = [Text.Encoding]::UTF8 } catch { }
    $ErrorActionPreference = 'Stop'
    $watch = [Diagnostics.Stopwatch]::StartNew()
    try {
        Invoke-Main
        Write-OK ('用时 {0:N0} 秒' -f $watch.Elapsed.TotalSeconds)
        exit 0
    } catch {
        Write-Host "[!] 构建失败：$($_.Exception.Message)" -ForegroundColor Red
        exit 1
    }
}
