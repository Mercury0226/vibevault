# VibeVault installer for Windows PowerShell
# Usage: irm https://raw.githubusercontent.com/Mercury0226/vibevault/main/install.ps1 | iex
$ErrorActionPreference = "Stop"

$Repo = "Mercury0226/vibevault"
$InstallDir = "$env:LOCALAPPDATA\vibevault"

# Detect architecture
$Arch = switch ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture) {
    "Arm64" { "arm64" }
    "X64" { "amd64" }
    "X86" { "386" }
    default { throw "Unsupported architecture: $([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture)" }
}

# Fetch latest release
Write-Host "Fetching latest release..."
$Release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
$Tag = $Release.tag_name
$Version = $Tag.TrimStart("v")

$Filename = "vibevault_${Version}_windows_${Arch}.zip"
$Url = "https://github.com/$Repo/releases/download/$Tag/$Filename"
$ChecksumsUrl = "https://github.com/$Repo/releases/download/$Tag/checksums.txt"

Write-Host "Downloading vibevault $Version for windows/$Arch..."
$TmpDir = New-Item -ItemType Directory -Path (Join-Path $env:TEMP "vibevault-install-$(Get-Random)")
$ZipPath = Join-Path $TmpDir $Filename

Invoke-WebRequest -Uri $Url -OutFile $ZipPath
$ChecksumsPath = Join-Path $TmpDir "checksums.txt"
Invoke-WebRequest -Uri $ChecksumsUrl -OutFile $ChecksumsPath

$ExpectedLine = Select-String -Path $ChecksumsPath -Pattern " $Filename$" | Select-Object -First 1
if (-not $ExpectedLine) {
    throw "Checksum not found for $Filename"
}
$ExpectedHash = ($ExpectedLine.Line -split "\s+")[0].ToLower()
$ActualHash = (Get-FileHash -Algorithm SHA256 $ZipPath).Hash.ToLower()
if ($ExpectedHash -ne $ActualHash) {
    throw "Checksum mismatch for $Filename"
}
Expand-Archive -Path $ZipPath -DestinationPath $TmpDir -Force

# Install
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

Copy-Item (Join-Path $TmpDir "vibevault.exe") (Join-Path $InstallDir "vibevault.exe") -Force

# Copy as vibekey.exe for backward compatibility
Copy-Item (Join-Path $InstallDir "vibevault.exe") (Join-Path $InstallDir "vibekey.exe") -Force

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
Write-Host "vibevault $Version installed to $InstallDir\vibevault.exe"
Write-Host ""
Write-Host "Get started:"
Write-Host "  vibevault add openai.api_key      # Add a key (auto-init, auto-profile, auto-link)"
Write-Host "  vibevault install cursor           # Set up MCP in your AI tool"
Write-Host "  vibevault run -- npm run dev       # Run with secrets injected"
