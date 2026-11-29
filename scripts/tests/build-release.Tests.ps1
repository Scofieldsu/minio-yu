# Pester 3.4：Invoke-Pester scripts\tests\build-release.Tests.ps1
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
. (Join-Path $here '..\build-release.ps1')

function New-WebTree([string]$Root) {
    foreach ($d in 'src\views', 'node_modules\pkg', 'dist\assets', 'src\node_modules') {
        New-Item -ItemType Directory -Force (Join-Path $Root $d) | Out-Null
    }
    [IO.File]::WriteAllText((Join-Path $Root 'package.json'), '{"name":"web"}')
    [IO.File]::WriteAllText((Join-Path $Root 'src\main.ts'), "console.log(1)`n")
    [IO.File]::WriteAllText((Join-Path $Root 'src\views\a.vue'), "<template />`n")
    [IO.File]::WriteAllText((Join-Path $Root 'node_modules\pkg\index.js'), 'x')
    [IO.File]::WriteAllText((Join-Path $Root 'src\node_modules\b.js'), 'y')
    [IO.File]::WriteAllText((Join-Path $Root 'dist\index.html'), '<html>')
}

function Get-Sha256Hex([byte[]]$Bytes) {
    $sha = [Security.Cryptography.SHA256]::Create()
    ([BitConverter]::ToString($sha.ComputeHash($Bytes)) -replace '-', '').ToLowerInvariant()
}

Describe 'Get-WebSourceHash' {
    It 'is stable for the same tree' {
        New-WebTree "$TestDrive\stable"
        Get-WebSourceHash -WebDir "$TestDrive\stable" | Should Be (Get-WebSourceHash -WebDir "$TestDrive\stable")
    }

    It 'changes when a source file changes' {
        New-WebTree "$TestDrive\edit"
        $before = Get-WebSourceHash -WebDir "$TestDrive\edit"
        [IO.File]::WriteAllText("$TestDrive\edit\src\main.ts", "console.log(2)`n")
        Get-WebSourceHash -WebDir "$TestDrive\edit" | Should Not Be $before
    }

    It 'ignores node_modules and dist at any depth' {
        New-WebTree "$TestDrive\ignored"
        $before = Get-WebSourceHash -WebDir "$TestDrive\ignored"
        [IO.File]::WriteAllText("$TestDrive\ignored\node_modules\pkg\index.js", 'changed')
        [IO.File]::WriteAllText("$TestDrive\ignored\src\node_modules\b.js", 'changed')
        [IO.File]::WriteAllText("$TestDrive\ignored\dist\assets\new.js", 'new')
        Get-WebSourceHash -WebDir "$TestDrive\ignored" | Should Be $before
    }

    It 'follows the documented algorithm shared with build-release.sh' {
        New-WebTree "$TestDrive\algo"
        $lines = foreach ($rel in 'package.json', 'src/main.ts', 'src/views/a.vue') {
            $hex = Get-Sha256Hex ([IO.File]::ReadAllBytes((Join-Path "$TestDrive\algo" $rel)))
            "$hex  $rel`n"
        }
        $expected = Get-Sha256Hex ([Text.Encoding]::UTF8.GetBytes(-join $lines))
        Get-WebSourceHash -WebDir "$TestDrive\algo" | Should Be $expected
    }

    It 'uses git to skip ignored files and gives the same hash for the same file set' {
        New-WebTree "$TestDrive\git"
        [IO.File]::WriteAllText("$TestDrive\git\.gitignore", "*.local`n")
        $walk = Get-WebSourceHash -WebDir "$TestDrive\git"
        & git init -q "$TestDrive\git" 2>$null
        $LASTEXITCODE | Should Be 0
        [IO.File]::WriteAllText("$TestDrive\git\.env.local", 'secret')
        Get-WebSourceHash -WebDir "$TestDrive\git" | Should Be $walk
        [IO.File]::WriteAllText("$TestDrive\git\src\new.ts", 'n')
        Get-WebSourceHash -WebDir "$TestDrive\git" | Should Not Be $walk
    }
}

Describe 'Move-LockedFile' {
    It 'does nothing when the file is missing' {
        { Move-LockedFile -Path "$TestDrive\missing.exe" } | Should Not Throw
    }

    It 'deletes a file that is not in use' {
        [IO.File]::WriteAllText("$TestDrive\free.exe", 'x')
        Move-LockedFile -Path "$TestDrive\free.exe"
        Test-Path "$TestDrive\free.exe" | Should Be $false
        Test-Path "$TestDrive\free.exe.old" | Should Be $false
    }

    It 'renames a running exe out of the way' {
        $exe = "$TestDrive\running.exe"
        Copy-Item "$env:SystemRoot\System32\ping.exe" $exe
        $psi = New-Object Diagnostics.ProcessStartInfo $exe, '-n 30 127.0.0.1'
        $psi.UseShellExecute = $false
        $psi.CreateNoWindow = $true
        $psi.RedirectStandardOutput = $true
        $p = [Diagnostics.Process]::Start($psi)
        try {
            Start-Sleep -Milliseconds 300
            { [IO.File]::Delete($exe) } | Should Throw
            Move-LockedFile -Path $exe
            Test-Path $exe | Should Be $false
            Test-Path "$exe.old" | Should Be $true
            [IO.File]::WriteAllText($exe, 'new build')
            Get-Content $exe | Should Be 'new build'
        } finally {
            $p.Kill()
            $p.WaitForExit()
        }
    }
}

Describe 'New-TarGz' {
    It 'writes an archive that tar can list and extract, keeping the exec bit' {
        $src = "$TestDrive\bin"
        [IO.File]::WriteAllBytes($src, [byte[]](0..255))
        $tgz = "$TestDrive\out.tar.gz"
        New-TarGz -Path $tgz -Entries @(
            @{ Name = 'pkg/'; Directory = $true },
            @{ Name = 'pkg/minio-yu'; Source = $src; Mode = 493 },
            @{ Name = 'pkg/README.md'; Bytes = [Text.Encoding]::UTF8.GetBytes("说明`n"); Mode = 420 }
        )
        $listing = @(& tar -tvzf $tgz)
        $LASTEXITCODE | Should Be 0
        $listing.Count | Should Be 3
        ($listing | Where-Object { $_ -match '^-rwxr-xr-x .*pkg/minio-yu$' }).Count | Should Be 1
        ($listing | Where-Object { $_ -match '^-rw-r--r-- .*pkg/README\.md$' }).Count | Should Be 1

        New-Item -ItemType Directory "$TestDrive\x" | Out-Null
        & tar -xzf $tgz -C "$TestDrive\x"
        $LASTEXITCODE | Should Be 0
        (Get-FileHash "$TestDrive\x\pkg\minio-yu").Hash | Should Be (Get-FileHash $src).Hash
        [IO.File]::ReadAllText("$TestDrive\x\pkg\README.md") | Should Be "说明`n"
    }
}

Describe 'Write-Sha256Sums' {
    It 'writes sha256sum-compatible lines sorted by name' {
        $dir = "$TestDrive\sums"
        New-Item -ItemType Directory $dir | Out-Null
        [IO.File]::WriteAllText("$dir\b.tar.gz", 'b')
        [IO.File]::WriteAllText("$dir\a.exe", 'a')
        Write-Sha256Sums -Dir $dir -Files @('b.tar.gz', 'a.exe')
        $a = Get-Sha256Hex ([Text.Encoding]::ASCII.GetBytes('a'))
        $b = Get-Sha256Hex ([Text.Encoding]::ASCII.GetBytes('b'))
        [IO.File]::ReadAllText("$dir\SHA256SUMS.txt") | Should Be "$a  a.exe`n$b  b.tar.gz`n"
    }
}

Describe 'Get-DefaultVersion' {
    It 'is dev-<short commit> with an optional -dirty suffix' {
        Get-DefaultVersion | Should Match '^dev-[0-9a-f]{7,}(-dirty)?$'
    }
}
