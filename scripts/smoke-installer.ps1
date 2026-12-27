# Installs the Windows build silently in its default folder, checks what
# it left and uninstalls it, the way a user would. Refuses to run when
# pdfutils is already installed, and cleans up after a failed check.
#
# Usage: scripts/smoke-installer.ps1   (after scripts/build-windows.sh)
$ErrorActionPreference = 'Stop'

$root = Split-Path $PSScriptRoot
$setup = Join-Path $root 'build\bin\pdfutils-windows-amd64-setup.exe'
$version = (Get-Content (Join-Path $root 'wails.json') -Raw | ConvertFrom-Json).info.productVersion
$key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Mfarro1522pdfutils'
$dir = Join-Path $env:LOCALAPPDATA 'Programs\pdfutils'
$exe = Join-Path $dir 'pdfutils.exe'
$links = 'Programs', 'Desktop' | ForEach-Object { Join-Path ([Environment]::GetFolderPath($_)) 'pdfutils.lnk' }

function Assert-That($condition, $message) {
    if (-not $condition) { throw "FAIL: $message" }
}

foreach ($path in @($key, $dir) + $links) {
    Assert-That (-not (Test-Path $path)) "$path already exists; uninstall pdfutils first"
}

try {
    $p = Start-Process $setup -ArgumentList '/S' -Wait -PassThru
    Assert-That ($p.ExitCode -eq 0) "the installer exited with $($p.ExitCode)"
    Assert-That (Test-Path $exe) "$exe was not installed"
    Assert-That ((Get-Item $exe).VersionInfo.ProductVersion -eq $version) "the executable version is not $version"
    Assert-That ((Get-ItemProperty $key).DisplayVersion -eq $version) "the registered version is not $version"
    foreach ($link in $links) { Assert-That (Test-Path $link) "$link was not created" }

    # A file of the user in the same folder must survive the uninstaller.
    $mine = Join-Path $dir 'mine.txt'
    Set-Content $mine 'keep me'
    # The uninstaller hands over to a copy of itself, so poll for the end.
    Start-Process (Join-Path $dir 'uninstall.exe') -ArgumentList '/S' -Wait
    $deadline = (Get-Date).AddSeconds(30)
    while ((Test-Path $key) -and (Get-Date) -lt $deadline) { Start-Sleep -Milliseconds 200 }
    foreach ($path in @($key, $exe) + $links) {
        Assert-That (-not (Test-Path $path)) "$path was left behind"
    }
    Assert-That (Test-Path $mine) 'the uninstaller deleted a file that is not its own'
} finally {
    # Everything here was created by this run: see the check above.
    foreach ($path in @($key, $dir) + $links) {
        if (Test-Path $path) { Remove-Item $path -Recurse -Force }
    }
}
Write-Output "installer $version OK"
