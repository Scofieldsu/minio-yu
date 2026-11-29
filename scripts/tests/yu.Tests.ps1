# Pester 3.4：Invoke-Pester scripts\tests\yu.Tests.ps1
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$yu = Join-Path $here '..\yu.ps1'
. $yu

Describe 'Read-EnvFile' {
    It 'follows the minio-yu parsing rules' {
        $path = "$TestDrive\config.env"
        $text = "# 注释`r`n`r`nMINIO_ROOT_USER=admin`r`n  YU_WEB_ADDRESS = 0.0.0.0:9251  `r`nexport MINIO_VOLUMES=`"D:\data dir`"`r`nA='x y'`r`nB=`"unclosed`r`nNOEQUALS`r`n=novalue`r`n"
        [IO.File]::WriteAllText($path, $text, (New-Object Text.UTF8Encoding $true))
        $v = Read-EnvFile $path
        $v['MINIO_ROOT_USER'] | Should Be 'admin'
        $v['YU_WEB_ADDRESS'] | Should Be '0.0.0.0:9251'
        $v['MINIO_VOLUMES'] | Should Be 'D:\data dir'
        $v['A'] | Should Be 'x y'
        $v['B'] | Should Be '"unclosed'
        $v.Count | Should Be 5
    }

    It 'returns an empty table when the file is missing' {
        (Read-EnvFile "$TestDrive\missing.env").Count | Should Be 0
    }
}

Describe 'Get-LocalUrl' {
    $cases = @{
        '0.0.0.0:9001'     = 'http://127.0.0.1:9001'
        ':9251'            = 'http://127.0.0.1:9251'
        'localhost:9100'   = 'http://127.0.0.1:9100'
        '127.0.0.2:9100'   = 'http://127.0.0.1:9100'
        '[::]:9001'        = 'http://127.0.0.1:9001'
        '[::1]:9001'       = 'http://127.0.0.1:9001'
        '192.168.1.5:9001' = 'http://192.168.1.5:9001'
        '[fe80::1]:9001'   = 'http://[fe80::1]:9001'
        ''                 = 'http://127.0.0.1:9001'
        'garbage'          = 'http://127.0.0.1:9001'
    }
    foreach ($k in $cases.Keys) {
        It "maps '$k' to $($cases[$k])" {
            Get-LocalUrl $k | Should Be $cases[$k]
        }
    }
}

Describe 'menu and action names' {
    It 'maps menu keys to actions' {
        Resolve-MenuAction '1' | Should Be 'CheckEnv'
        Resolve-MenuAction ' 13 ' | Should Be 'Shortcut'
        Resolve-MenuAction '0' | Should Be $null
        Resolve-MenuAction 'x' | Should Be $null
        Resolve-MenuAction 's' -Service | Should Be 'ServiceStart'
        Resolve-MenuAction 'A' -Service | Should Be 'AutostartToggle'
    }

    It 'resolves -Run names case-insensitively' {
        Resolve-RunAction 'buildexe' | Should Be 'BuildExe'
        Resolve-RunAction 'Nope' | Should Be $null
    }

    It 'has a function for every action and every menu key points to an action' {
        foreach ($a in $ActionTable.Keys) { Get-Command "Invoke-Yu$a" -ErrorAction SilentlyContinue | Should Not Be $null }
        foreach ($a in $MenuKeys.Values) { $ActionTable.Contains($a) | Should Be $true }
        foreach ($a in $ServiceKeys.Values) { ($a -eq 'AutostartToggle' -or $ActionTable.Contains($a)) | Should Be $true }
        $ActionTable.Count | Should Be 21
    }
}

Describe 'Get-Hint' {
    It 'names menu keys in the menu and panel buttons in the panel' {
        $Ui = 'menu'
        Get-Hint 'Run' | Should Be '菜单 6'
        Get-Hint 'ServiceStart' | Should Be 'S → s'
        Get-Hint 'AutostartToggle' | Should Be 'S → a'
        $Ui = 'panel'
        Get-Hint 'Run' | Should Be '「构建并运行」'
        Get-Hint 'ServiceRestart' | Should Be '「重启服务」'
        Get-Hint 'InstallDeps' | Should Be '完整菜单 2'
        Get-Hint 'AutostartToggle' | Should Be '完整菜单 S → a'
    }
}

Describe 'Test-MinVersion' {
    It 'compares tool versions' {
        Test-MinVersion '1.26.4' '1.24' | Should Be $true
        Test-MinVersion '1.24' '1.24' | Should Be $true
        Test-MinVersion '18.11.0' '18.12' | Should Be $false
        Test-MinVersion '9.0.4' '9.0.2' | Should Be $true
        Test-MinVersion '' '1.0' | Should Be $false
    }
}

Describe 'Get-ElevatedArguments' {
    It 'quotes paths and drops trailing backslashes' {
        $HomeDir = 'C:\my home\'
        $Exe = 'C:\a b\minio-yu.exe'
        $Ui = 'panel'
        $a = Get-ElevatedArguments 'ServiceStart' 'C:\logs dir\x.log'
        $a | Should Match '-File "[^"]+\\yu\.ps1" -Run ServiceStart'
        $a | Should Match ' -Ui panel '
        $a | Should Match '-HomeDir "C:\\my home" '
        $a | Should Match '-Exe "C:\\a b\\minio-yu\.exe" '
        $a | Should Match '-LogFile "C:\\logs dir\\x\.log"$'
    }
}

Describe 'Get-InstanceInfo' {
    function Start-FakeServer([string]$Body) {
        $listener = New-Object Net.Sockets.TcpListener([Net.IPAddress]::Loopback, 0)
        $listener.Start()
        $ps = [PowerShell]::Create()
        [void]$ps.AddScript({
                param($l, $body)
                $c = $l.AcceptTcpClient()
                $s = $c.GetStream()
                $r = New-Object IO.StreamReader($s)
                while ($r.ReadLine()) { }
                $b = [Text.Encoding]::UTF8.GetBytes($body)
                $h = [Text.Encoding]::ASCII.GetBytes("HTTP/1.1 200 OK`r`nContent-Type: application/json`r`nContent-Length: $($b.Length)`r`nConnection: close`r`n`r`n")
                $s.Write($h, 0, $h.Length)
                $s.Write($b, 0, $b.Length)
                $s.Flush()
                $c.Close()
            }).AddArgument($listener).AddArgument($Body)
        $handle = $ps.BeginInvoke()
        @{ Listener = $listener; PS = $ps; Handle = $handle; Url = "http://127.0.0.1:$($listener.LocalEndpoint.Port)" }
    }
    function Stop-FakeServer($s) {
        [void]$s.Handle.AsyncWaitHandle.WaitOne(3000)
        $s.Listener.Stop()
        $s.PS.Dispose()
    }

    It 'returns ping fields from a minio-yu instance' {
        $s = Start-FakeServer '{"app":"minio-yu","initialized":true,"mode":"desktop","minio":"running"}'
        try { $info = Get-InstanceInfo $s.Url } finally { Stop-FakeServer $s }
        $info.mode | Should Be 'desktop'
        $info.initialized | Should Be $true
    }

    It 'ignores other programs on the port' {
        $s = Start-FakeServer '{"app":"other"}'
        try { $info = Get-InstanceInfo $s.Url } finally { Stop-FakeServer $s }
        $info | Should Be $null
    }

    It 'returns null when nothing listens' {
        $l = New-Object Net.Sockets.TcpListener([Net.IPAddress]::Loopback, 0)
        $l.Start()
        $port = $l.LocalEndpoint.Port
        $l.Stop()
        Get-InstanceInfo "http://127.0.0.1:$port" | Should Be $null
    }
}

Describe 'script entry' {
    It 'only defines functions when dot-sourced' {
        $out = & "$PSHOME\powershell.exe" -NoProfile -ExecutionPolicy Bypass -Command ". '$yu'; 'loaded'; exit 0" 2>&1
        $LASTEXITCODE | Should Be 0
        ($out | Select-Object -Last 1) | Should Be 'loaded'
    }

    It 'rejects an unknown -Run action with exit code 2' {
        $log = "$TestDrive\unknown.log"
        & "$PSHOME\powershell.exe" -NoProfile -ExecutionPolicy Bypass -File $yu -Run Nope -LogFile $log *> $null
        $LASTEXITCODE | Should Be 2
        Test-Path $log | Should Be $true
    }

    It 'accepts -Home as an alias of -HomeDir' {
        $log = "$TestDrive\backup.log"
        New-Item -ItemType Directory "$TestDrive\h" | Out-Null
        [IO.File]::WriteAllText("$TestDrive\h\config.env", "MINIO_ROOT_USER=admin`n")
        & "$PSHOME\powershell.exe" -NoProfile -ExecutionPolicy Bypass -File $yu -Run Backup -Home "$TestDrive\h" -LogFile $log *> $null
        $LASTEXITCODE | Should Be 0
        @(Get-ChildItem "$TestDrive\h\backup" -Filter 'config-*.env').Count | Should Be 1
    }
}
