<#
.SYNOPSIS
  MinIO Yu 控制面板：桌面快捷方式打开的按钮面板。按钮执行 yu.ps1 -Run <动作>，服务类按钮以管理员身份运行。

.EXAMPLE
  powershell -STA -WindowStyle Hidden -File scripts\yu-panel.ps1
  powershell -STA -File scripts\yu-panel.ps1 -Preview .tmp\panel.png    # 渲染成图片后退出，用来检查外观
#>
param(
    [Alias('Home')][string]$HomeDir,
    [string]$Preview
)

$psExe = "$env:SystemRoot\System32\WindowsPowerShell\v1.0\powershell.exe"
$panelLogDir = Join-Path $PSScriptRoot 'logs'
$yuScript = Join-Path $PSScriptRoot 'yu.ps1'
if ($HomeDir) { . $yuScript -HomeDir $HomeDir } else { . $yuScript }

Add-Type -AssemblyName System.Windows.Forms, System.Drawing
if (-not ('YuPanel.FlatButton' -as [type])) {
    Add-Type -ReferencedAssemblies System.Drawing, System.Windows.Forms -TypeDefinition @'
using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Runtime.InteropServices;
using System.Windows.Forms;

namespace YuPanel {
    public static class Native {
        [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
        [DllImport("user32.dll")] static extern bool ReleaseCapture();
        [DllImport("user32.dll")] static extern IntPtr SendMessage(IntPtr h, int msg, IntPtr w, IntPtr l);
        [DllImport("user32.dll")] static extern IntPtr GetDC(IntPtr h);
        [DllImport("user32.dll")] static extern int ReleaseDC(IntPtr h, IntPtr dc);
        [DllImport("gdi32.dll")] static extern int GetDeviceCaps(IntPtr dc, int index);

        public static int Dpi() {
            IntPtr dc = GetDC(IntPtr.Zero);
            int dpi = GetDeviceCaps(dc, 88);
            ReleaseDC(IntPtr.Zero, dc);
            return dpi;
        }
        // 无边框窗口：按住任意位置拖动
        public static void Drag(IntPtr hwnd) {
            ReleaseCapture();
            SendMessage(hwnd, 0xA1, (IntPtr)2, IntPtr.Zero);
        }
    }

    public static class Geo {
        public static GraphicsPath RoundRect(float x, float y, float w, float h, float r) {
            var p = new GraphicsPath();
            float d = Math.Min(r * 2f, Math.Min(w, h));
            p.AddArc(x, y, d, d, 180, 90);
            p.AddArc(x + w - d, y, d, d, 270, 90);
            p.AddArc(x + w - d, y + h - d, d, d, 0, 90);
            p.AddArc(x, y + h - d, d, d, 90, 90);
            p.CloseFigure();
            return p;
        }
    }

    public class PanelForm : Form {
        protected override CreateParams CreateParams {
            get { var cp = base.CreateParams; cp.ClassStyle |= 0x20000; return cp; } // CS_DROPSHADOW
        }
    }

    // Card 是白底圆角卡片，颜色取晴空主题的 --bg-card / --border-color。
    public class Card : Panel {
        public float Radius = 10f;
        public Card() {
            SetStyle(ControlStyles.UserPaint | ControlStyles.AllPaintingInWmPaint | ControlStyles.OptimizedDoubleBuffer | ControlStyles.ResizeRedraw, true);
        }
        protected override void OnPaint(PaintEventArgs e) {
            var g = e.Graphics;
            // 先不开抗锯齿铺底色：抗锯齿下整数矩形的首行首列只覆盖一半，会混入双缓冲的黑底
            g.Clear(Parent != null ? Parent.BackColor : Color.White);
            g.SmoothingMode = SmoothingMode.AntiAlias;
            using (var path = Geo.RoundRect(0.5f, 0.5f, Width - 2f, Height - 2f, Radius))
            using (var fill = new SolidBrush(Color.White))
            using (var pen = new Pen(Color.FromArgb(229, 229, 229))) {
                g.FillPath(fill, path);
                g.DrawPath(pen, path);
            }
        }
    }

    // FlatButton：主按钮为靛蓝实底，次按钮为白底描边，悬停时描边与文字变为强调色。
    public class FlatButton : Button {
        public bool Primary;
        public float Radius = 8f;
        bool hover, down;
        static readonly Color Accent = Color.FromArgb(99, 102, 241);
        static readonly Color AccentHover = Color.FromArgb(79, 70, 229);
        static readonly Color AccentDown = Color.FromArgb(67, 56, 202);

        public FlatButton() {
            SetStyle(ControlStyles.UserPaint | ControlStyles.AllPaintingInWmPaint | ControlStyles.OptimizedDoubleBuffer | ControlStyles.ResizeRedraw, true);
            FlatStyle = FlatStyle.Flat;
            FlatAppearance.BorderSize = 0;
            Cursor = Cursors.Hand;
            TabStop = false;
        }
        protected override bool ShowFocusCues { get { return false; } }
        protected override void OnMouseEnter(EventArgs e) { hover = true; Invalidate(); base.OnMouseEnter(e); }
        protected override void OnMouseLeave(EventArgs e) { hover = false; down = false; Invalidate(); base.OnMouseLeave(e); }
        protected override void OnMouseDown(MouseEventArgs e) { down = true; Invalidate(); base.OnMouseDown(e); }
        protected override void OnMouseUp(MouseEventArgs e) { down = false; Invalidate(); base.OnMouseUp(e); }
        protected override void OnEnabledChanged(EventArgs e) { Invalidate(); base.OnEnabledChanged(e); }

        protected override void OnPaint(PaintEventArgs e) {
            var g = e.Graphics;
            g.Clear(Parent != null ? Parent.BackColor : Color.White);
            g.SmoothingMode = SmoothingMode.AntiAlias;
            Color fill, border, text;
            if (!Enabled) {
                fill = Primary ? Color.FromArgb(199, 200, 250) : Color.FromArgb(250, 250, 250);
                border = Primary ? fill : Color.FromArgb(229, 229, 229);
                text = Primary ? Color.White : Color.FromArgb(156, 163, 175);
            } else if (Primary) {
                fill = down ? AccentDown : (hover ? AccentHover : Accent);
                border = fill;
                text = Color.White;
            } else {
                fill = down ? Color.FromArgb(238, 238, 252) : (hover ? Color.FromArgb(245, 245, 255) : Color.White);
                border = hover ? Accent : Color.FromArgb(212, 212, 216);
                text = hover ? Accent : Color.FromArgb(28, 32, 36);
            }
            using (var path = Geo.RoundRect(1f, 1f, Width - 3f, Height - 3f, Radius))
            using (var b = new SolidBrush(fill))
            using (var pen = new Pen(border, 1.2f)) {
                g.FillPath(b, path);
                g.DrawPath(pen, path);
            }
            TextRenderer.DrawText(g, Text, Font, ClientRectangle, text,
                TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter | TextFormatFlags.EndEllipsis);
        }
    }
}
'@
}

try { [void][YuPanel.Native]::SetProcessDPIAware(); $dpi = [YuPanel.Native]::Dpi() } catch { $dpi = 96 }
$scale = [math]::Max(1.0, $dpi / 96.0)
function Px([double]$v) { [int][math]::Round($v * $scale) }
function Rgb([int]$r, [int]$g, [int]$b) { [Drawing.Color]::FromArgb($r, $g, $b) }

# 晴空主题（web-console/src/design/themes/sky.less）
$cPage = Rgb 250 250 250
$cText = Rgb 28 32 36
$cText2 = Rgb 96 100 108
$cMuted = Rgb 156 163 175
$cBorder = Rgb 229 229 229
$cAccent = Rgb 99 102 241
$cSuccess = Rgb 48 164 108
$cWarning = Rgb 247 107 21
$cError = Rgb 229 72 77
$cInfo = Rgb 0 144 255
$fontName = 'Microsoft YaHei UI'
function New-Font([double]$size, [Drawing.FontStyle]$style = 'Regular') { New-Object Drawing.Font($fontName, $size, $style) }

function New-Label([string]$text, [int]$x, [int]$y, [int]$w, [int]$h, $font, $color, $parent) {
    $l = New-Object Windows.Forms.Label
    $l.Text = $text
    $l.Location = New-Object Drawing.Point($x, $y)
    $l.Size = New-Object Drawing.Size($w, $h)
    $l.Font = $font
    $l.ForeColor = $color
    $l.BackColor = [Drawing.Color]::Transparent
    $l.AutoEllipsis = $true
    $parent.Controls.Add($l)
    $l
}

$W = Px 480
$H = Px 568
$pad = Px 24
$form = New-Object YuPanel.PanelForm
$form.Text = 'MinIO Yu 控制面板'
$form.FormBorderStyle = 'None'
$form.StartPosition = 'CenterScreen'
$form.AutoScaleMode = 'None'
$form.ClientSize = New-Object Drawing.Size($W, $H)
$form.BackColor = $cPage
$form.Font = New-Font 10.5
$form.KeyPreview = $true
if (Test-Path -LiteralPath $IconFile) { $form.Icon = New-Object Drawing.Icon($IconFile) }
$form.Add_Paint({
        param($s, $e)
        $e.Graphics.SmoothingMode = 'AntiAlias'
        $path = [YuPanel.Geo]::RoundRect(0.5, 0.5, $s.ClientSize.Width - 1.5, $s.ClientSize.Height - 1.5, (Px 12))
        $pen = New-Object Drawing.Pen($cBorder)
        $e.Graphics.DrawPath($pen, $path)
        $pen.Dispose(); $path.Dispose()
    })
$setRegion = { $form.Region = New-Object Drawing.Region([YuPanel.Geo]::RoundRect(0, 0, $form.ClientSize.Width, $form.ClientSize.Height, (Px 12))) }
$form.Add_Shown($setRegion)
$form.Add_KeyDown({ param($s, $e) if ($e.KeyCode -eq 'Escape') { $form.Close() } })

# ── 标题栏 ──
if (Test-Path -LiteralPath $IconFile) {
    $logo = New-Object Windows.Forms.PictureBox
    $logo.Image = (New-Object Drawing.Icon($IconFile, (Px 32), (Px 32))).ToBitmap()
    $logo.SizeMode = 'Zoom'
    $logo.Location = New-Object Drawing.Point($pad, (Px 22))
    $logo.Size = New-Object Drawing.Size((Px 32), (Px 32))
    $form.Controls.Add($logo)
}
$title = New-Label 'MinIO Yu' ($pad + (Px 42)) (Px 18) (Px 240) (Px 26) (New-Font 15 'Bold') $cText $form
$subtitle = New-Label '文件存储 · 控制面板' ($pad + (Px 43)) (Px 44) (Px 240) (Px 20) (New-Font 9.5) $cText2 $form
$close = New-Label '×' ($W - (Px 46)) (Px 12) (Px 32) (Px 32) (New-Object Drawing.Font('Segoe UI', 15)) $cMuted $form
$close.TextAlign = 'MiddleCenter'
$close.Cursor = 'Hand'
$close.Add_Click({ $form.Close() })
$close.Add_MouseEnter({ $close.ForeColor = $cError })
$close.Add_MouseLeave({ $close.ForeColor = $cMuted })
$minimize = New-Label '–' ($W - (Px 80)) (Px 12) (Px 32) (Px 32) (New-Object Drawing.Font('Segoe UI', 13)) $cMuted $form
$minimize.TextAlign = 'MiddleCenter'
$minimize.Cursor = 'Hand'
$minimize.Add_Click({ $form.WindowState = 'Minimized' })
$minimize.Add_MouseEnter({ $minimize.ForeColor = $cText })
$minimize.Add_MouseLeave({ $minimize.ForeColor = $cMuted })
foreach ($c in @($form, $title, $subtitle)) { $c.Add_MouseDown({ [YuPanel.Native]::Drag($form.Handle) }) }

# ── 状态卡片 ──
$card = New-Object YuPanel.Card
$card.Location = New-Object Drawing.Point($pad, (Px 80))
$card.Size = New-Object Drawing.Size(($W - 2 * $pad), (Px 128))
$form.Controls.Add($card)
$dot = New-Label '●' (Px 16) (Px 14) (Px 22) (Px 26) (New-Font 13) $cMuted $card
$stateText = New-Label '检测中…' (Px 40) (Px 14) (Px 300) (Px 26) (New-Font 12.5 'Bold') $cText $card
$urlLink = New-Object Windows.Forms.LinkLabel
$urlLink.Location = New-Object Drawing.Point((Px 40), (Px 44))
$urlLink.Size = New-Object Drawing.Size(($card.Width - (Px 56)), (Px 22))
$urlLink.Font = New-Font 10
$urlLink.LinkColor = $cAccent
$urlLink.ActiveLinkColor = Rgb 67 56 202
$urlLink.LinkBehavior = 'HoverUnderline'
$urlLink.BackColor = [Drawing.Color]::Transparent
$card.Controls.Add($urlLink)
$detailText = New-Label '' (Px 40) (Px 72) ($card.Width - (Px 56)) (Px 22) (New-Font 9.5) $cText2 $card
$serviceText = New-Label '' (Px 40) (Px 96) ($card.Width - (Px 56)) (Px 22) (New-Font 9.5) $cText2 $card

# ── 按钮 ──
$btnW = [int](($W - 2 * $pad - (Px 12)) / 2)
$btnH = Px 48
$btnTop = Px 228
$buttons = @{}
$specs = @(
    @{ Key = 'start'; Text = '启动服务'; Primary = $true },
    @{ Key = 'stop'; Text = '停止服务' },
    @{ Key = 'restart'; Text = '重启服务' },
    @{ Key = 'open'; Text = '打开控制台' },
    @{ Key = 'buildrun'; Text = '构建并运行' },
    @{ Key = 'menu'; Text = '打开完整菜单' }
)
for ($i = 0; $i -lt $specs.Count; $i++) {
    $s = $specs[$i]
    $b = New-Object YuPanel.FlatButton
    $b.Text = $s.Text
    $b.Primary = [bool]$s.Primary
    $b.Radius = Px 8
    $b.Font = New-Font 11
    $b.Size = New-Object Drawing.Size($btnW, $btnH)
    $b.Location = New-Object Drawing.Point(($pad + ($i % 2) * ($btnW + (Px 12))), ($btnTop + [math]::Floor($i / 2) * ($btnH + (Px 12))))
    $b.Tag = $s.Key
    $form.Controls.Add($b)
    $buttons[$s.Key] = $b
}

# ── 结果提示 ──
$toast = New-Object YuPanel.Card
$toast.Location = New-Object Drawing.Point($pad, (Px 420))
$toast.Size = New-Object Drawing.Size(($W - 2 * $pad), (Px 92))
$toast.Visible = $false
$form.Controls.Add($toast)
$toastIcon = New-Label '' (Px 12) (Px 16) (Px 40) (Px 40) (New-Object Drawing.Font('Segoe UI Symbol', 18, [Drawing.FontStyle]::Bold)) $cAccent $toast
$toastIcon.TextAlign = 'MiddleCenter'
$toastTitle = New-Label '' (Px 58) (Px 14) ($toast.Width - (Px 150)) (Px 24) (New-Font 11 'Bold') $cText $toast
$toastDetail = New-Label '' (Px 58) (Px 40) ($toast.Width - (Px 72)) (Px 42) (New-Font 9.5) $cText2 $toast
$toastLog = New-Object Windows.Forms.LinkLabel
$toastLog.Text = '查看日志'
$toastLog.Font = New-Font 9.5
$toastLog.AutoSize = $true
$toastLog.LinkColor = $cAccent
$toastLog.BackColor = [Drawing.Color]::Transparent
$toastLog.Location = New-Object Drawing.Point(($toast.Width - (Px 84)), (Px 17))
$toastLog.Visible = $false
$toast.Controls.Add($toastLog)
$toastLog.Add_LinkClicked({ if ($toastLog.Tag -and (Test-Path -LiteralPath $toastLog.Tag)) { Start-Process notepad.exe -ArgumentList "`"$($toastLog.Tag)`"" } })

$footer = New-Label "运行目录  $HomeDir" $pad ($H - (Px 40)) ($W - 2 * $pad) (Px 20) (New-Font 9) $cMuted $form

# ── 状态刷新 ──
function Update-Status {
    $url = Get-ConfiguredUrl
    $info = Get-InstanceInfo $url 800
    $urlLink.Text = $url
    if (-not $info) {
        $dot.ForeColor = $cMuted
        $stateText.Text = '未运行'
        $detailText.Text = if (Test-Path -LiteralPath (Join-Path $HomeDir 'config.env')) { '可以点「构建并运行」或「启动服务」' } else { '首次使用：点「构建并运行」后在浏览器里初始化' }
    } elseif (-not $info.initialized) {
        $dot.ForeColor = $cInfo
        $stateText.Text = '等待初始化'
        $detailText.Text = '点「打开控制台」在浏览器里完成初始化'
    } else {
        $dot.ForeColor, $stateText.Text = switch ($info.minio) {
            'running' { $cSuccess, '运行中' }
            'starting' { $cWarning, '正在启动' }
            'stopping' { $cWarning, '正在停止' }
            'failed' { $cError, '文件存储启动失败' }
            default { $cMuted, '文件存储已停止' }
        }
        $detailText.Text = "运行方式：$(Format-Mode $info.mode)"
    }
    $serviceText.Text = "系统服务：$(Format-ServiceState (Get-ServiceState))"
    $script:Running = [bool]$info
}
$urlLink.Add_LinkClicked({ if ($script:Running) { Start-Process "$($urlLink.Text)/" } })

$hideTimer = New-Object Windows.Forms.Timer
$hideTimer.Interval = 6000
$hideTimer.Add_Tick({ $hideTimer.Stop(); $toast.Visible = $false })

function Show-Toast([string]$Kind, [string]$Title, [string]$Detail, [string]$Log) {
    $toastIcon.Text = @{ ok = '✓'; fail = '✗'; busy = '…' }[$Kind]
    $toastIcon.ForeColor = @{ ok = $cSuccess; fail = $cError; busy = $cAccent }[$Kind]
    $toastTitle.Text = $Title
    $toastDetail.Text = $Detail
    $toastLog.Tag = $Log
    $toastLog.Visible = [bool]$Log
    $toast.Visible = $true
    $toast.BringToFront()
    $hideTimer.Stop()
    if ($Kind -eq 'ok') { $hideTimer.Start() }
    $form.Refresh()
}

function Set-Busy([bool]$Busy) {
    foreach ($k in 'start', 'stop', 'restart', 'open', 'buildrun') { $buttons[$k].Enabled = -not $Busy }
}

# Get-LogReason 取日志里最后一条错误提示，显示在失败提示里。
function Get-LogReason([string]$Log) {
    if (-not (Test-Path -LiteralPath $Log)) { return '' }
    $lines = @([IO.File]::ReadAllLines($Log) | Where-Object { $_ -match '^\s*(\[!\]|错误)' })
    if ($lines.Count) { ($lines[-1] -replace '^\s*(\[!\]\s*|错误:\s*)', '').Trim() } else { '' }
}

# Get-LogSummary 取日志里最后一条成功提示（跳过「用时」），显示在完成提示里。
function Get-LogSummary([string]$Log) {
    if (-not (Test-Path -LiteralPath $Log)) { return '' }
    $lines = @([IO.File]::ReadAllLines($Log) | Where-Object { $_ -match '^\s*\[OK\]' -and $_ -notmatch '\[OK\]\s*用时' })
    if ($lines.Count) { ($lines[-1] -replace '^\s*\[OK\]\s*', '').Trim() } else { '' }
}

# ── 动作执行：依次运行 yu.ps1 -Run <动作>，轮询结束 ──
$script:Job = $null
$pollTimer = New-Object Windows.Forms.Timer
$pollTimer.Interval = 400

function Start-NextStep {
    $job = $script:Job
    $action = $job.Steps[$job.Index]
    $argLine = "-NoProfile -ExecutionPolicy Bypass -File `"$yuScript`" -Run $action -HomeDir `"$HomeDir`" -Exe `"$Exe`" -Ui panel -LogFile `"$($job.Log)`""
    try {
        if ($job.Elevated) {
            $p = Start-Process -FilePath $psExe -ArgumentList $argLine -Verb RunAs -WindowStyle Hidden -PassThru -ErrorAction Stop
        } else {
            $p = Start-Process -FilePath $psExe -ArgumentList $argLine -WindowStyle Hidden -PassThru -ErrorAction Stop
        }
        [void]$p.Handle
    } catch {
        Complete-Job 1223 '没有获得管理员授权，操作未执行'
        return
    }
    $job.Proc = $p
    $pollTimer.Start()
}

function Start-PanelJob([string]$Title, [string[]]$Steps, [bool]$Elevated) {
    if ($script:Job) { return }
    New-Item -ItemType Directory -Force -Path $panelLogDir | Out-Null
    $log = Join-Path $panelLogDir ("panel-{0}.log" -f (Get-Date -Format 'yyyyMMdd-HHmmss'))
    $script:Job = @{ Title = $Title; Steps = $Steps; Index = 0; Elevated = $Elevated; Log = $log; Proc = $null }
    Set-Busy $true
    $hint = if ($Elevated) { '请在「用户账户控制」窗口中点「是」' } else { '请稍候' }
    Show-Toast busy "正在执行：$Title…" $hint ''
    Start-NextStep
}

function Complete-Job([int]$Code, [string]$Reason) {
    $job = $script:Job
    $script:Job = $null
    $pollTimer.Stop()
    Set-Busy $false
    if ($Code -eq 0) {
        $detail = Get-LogSummary $job.Log
        if ((Test-Path -LiteralPath $job.Log) -and (Select-String -LiteralPath $job.Log -Pattern '旧文件已改名' -Quiet)) {
            $detail = '程序正在运行旧版本，退出后重新运行即可使用新版本'
        }
        Show-Toast ok "$($job.Title)：完成" $detail $job.Log
    } else {
        if (-not $Reason) { $Reason = Get-LogReason $job.Log }
        $log = if (Test-Path -LiteralPath $job.Log) { $job.Log } else { '' }
        Show-Toast fail "$($job.Title)：失败（退出码 $Code）" $Reason $log
    }
    Update-Status
}

$pollTimer.Add_Tick({
        $job = $script:Job
        if (-not $job -or -not $job.Proc.HasExited) { return }
        $pollTimer.Stop()
        $code = $job.Proc.ExitCode
        $job.Index++
        if ($code -eq 0 -and $job.Index -lt $job.Steps.Count) { Start-NextStep; return }
        Complete-Job $code ''
    })

# Get-ServiceBlock 在提权之前排除注定失败或无需执行的情况；返回 @(种类, 说明) 或 $null。
function Get-ServiceBlock([string]$Action) {
    if (-not (Test-Path -LiteralPath $Exe)) { return 'fail', '还没有构建程序：先点「构建并运行」' }
    $svc = Get-ServiceState
    switch ($Action) {
        'ServiceStart' {
            if ($svc -and $svc.Running) { return 'ok', '系统服务已在运行' }
            if (-not (Test-Path -LiteralPath (Join-Path $HomeDir 'config.env'))) { return 'fail', '尚未初始化：先点「构建并运行」，在浏览器里完成初始化' }
            $info = Get-InstanceInfo (Get-ConfiguredUrl) 800
            if ($info -and $info.mode -ne 'service') { return 'fail', "$(Format-Mode $info.mode)正在运行，请先退出它（网页「服务管理」页可以退出）" }
        }
        'ServiceStop' {
            if (-not $svc) { return 'fail', '系统服务未安装' }
            if (-not $svc.Running) { return 'ok', '系统服务已是停止状态' }
        }
        'ServiceRestart' { if (-not $svc) { return 'fail', '系统服务未安装：先点「启动服务」' } }
    }
    $null
}

function Invoke-ServiceButton([string]$Title, [string]$Action) {
    $block = Get-ServiceBlock $Action
    if ($block) {
        $kind = $block[0]
        $verb = if ($kind -eq 'ok') { '无需操作' } else { '无法执行' }
        Show-Toast $kind "$Title：$verb" $block[1] ''
        return
    }
    Start-PanelJob $Title @($Action) (-not (Test-Admin))
}

$buttons['start'].Add_Click({ Invoke-ServiceButton '启动服务' 'ServiceStart' })
$buttons['stop'].Add_Click({ Invoke-ServiceButton '停止服务' 'ServiceStop' })
$buttons['restart'].Add_Click({ Invoke-ServiceButton '重启服务' 'ServiceRestart' })
$buttons['open'].Add_Click({ Start-PanelJob '打开控制台' @('Open') $false })
$buttons['buildrun'].Add_Click({ Start-PanelJob '构建并运行' @('BuildExe', 'Run') $false })
$buttons['menu'].Add_Click({
        Start-Process -FilePath $psExe -ArgumentList "-NoProfile -ExecutionPolicy Bypass -File `"$yuScript`" -HomeDir `"$HomeDir`""
    })

$statusTimer = New-Object Windows.Forms.Timer
$statusTimer.Interval = 3000
$statusTimer.Add_Tick({ if (-not $script:Job) { Update-Status } })

Update-Status

if ($Preview) {
    $form.Show()
    & $setRegion
    [Windows.Forms.Application]::DoEvents()
    $bmp = New-Object Drawing.Bitmap($form.Width, $form.Height)
    $form.DrawToBitmap($bmp, (New-Object Drawing.Rectangle(0, 0, $form.Width, $form.Height)))
    $bmp.Save((Resolve-FullPath $Preview), [Drawing.Imaging.ImageFormat]::Png)
    $bmp.Dispose()
    $form.Close()
    exit 0
}

$statusTimer.Start()
[void]$form.ShowDialog()
$statusTimer.Stop()
$form.Dispose()
