# VibeKey installer for Windows PowerShell
# Usage: irm https://raw.githubusercontent.com/Mercury0226/vibekey/main/install.ps1 | iex
$ErrorActionPreference = "Stop"

$Repo = "Mercury0226/vibekey"
$InstallDir = "$env:LOCALAPPDATA\vibekey"

# Detect architecture
$Arch = if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { "386" }

# Fetch latest release
Write-Host "Fetching latest release..."
$Release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
$Tag = $Release.tag_name
$Version = $Tag.TrimStart("v")

$Filename = "vibekey_${Version}_windows_${Arch}.zip"
$Url = "https://github.com/$Repo/releases/download/$Tag/$Filename"

Write-Host "Downloading vibekey $Version for windows/$Arch..."
$TmpDir = New-Item -ItemType Directory -Path (Join-Path $env:TEMP "vibekey-install-$(Get-Random)")
$ZipPath = Join-Path $TmpDir $Filename

Invoke-WebRequest -Uri $Url -OutFile $ZipPath
Expand-Archive -Path $ZipPath -DestinationPath $TmpDir -Force

# Install
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

Copy-Item (Join-Path $TmpDir "vibekey.exe") (Join-Path $InstallDir "vibekey.exe") -Force

# Add to PATH if not already there
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path = "$env:Path;$InstallDir"
    Write-Host "Added $InstallDir to PATH"
}

# Cleanup
Remove-Item -Recurse -Force $TmpDir

Write-Host ""
Write-Host "vibekey $Version installed to $InstallDir\vibekey.exe"
Write-Host ""
Write-Host "Get started:"
Write-Host "  vibekey init"
Write-Host "  vibekey set openai.api_key"
Write-Host "  vibekey install cursor"
