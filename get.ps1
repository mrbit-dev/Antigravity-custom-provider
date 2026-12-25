[CmdletBinding(SupportsShouldProcess=$true)]
param(
  [string]$Version = $env:ARG_LUNA_VERSION,
  [string]$Repo = $(if ($env:ARG_LUNA_REPO) { $env:ARG_LUNA_REPO } else { 'mrbit-dev/Antigravity-custom-provider' }),
  [string]$InstallDir = "$env:LOCALAPPDATA\arg-luna\bin",
  [switch]$NoSync
)

$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "arg-luna-windows-$arch.exe"

if (-not $Version) {
  $headers = @{ 'Accept' = 'application/vnd.github+json'; 'User-Agent' = 'arg-luna-installer' }
  $rel = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers $headers
  if (-not $rel.tag_name) { throw "Could not determine latest release tag from $Repo." }
  $Version = [string]$rel.tag_name
}

$baseUrl = "https://github.com/$Repo/releases/download/$Version"
$tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("arg-luna-get-" + [System.Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

try {
  $binTmp = Join-Path $tmpDir $asset
  $sumsTmp = Join-Path $tmpDir 'SHA256SUMS.txt'

  Invoke-WebRequest -Uri "$baseUrl/$asset" -OutFile $binTmp -UseBasicParsing
  Invoke-WebRequest -Uri "$baseUrl/SHA256SUMS.txt" -OutFile $sumsTmp -UseBasicParsing

  $rawSums = Get-Content -Path $sumsTmp -Raw -Encoding UTF8
  $rawSums = $rawSums.TrimStart([char]0xFEFF)
  $expectedLine = ($rawSums -split "\r?\n") | Where-Object { $_ -match ("^([0-9a-fA-F]{64})\s+\*?" + [regex]::Escape($asset) + "$") } | Select-Object -First 1
  if (-not $expectedLine) {
    throw "Fail-closed: SHA256SUMS.txt does not contain an entry for $asset."
  }
  $expectedHash = ($expectedLine -split '\s+')[0].ToLowerInvariant()
  $actualHash = (Get-FileHash -Path $binTmp -Algorithm SHA256).Hash.ToLowerInvariant()
  if ($actualHash -ne $expectedHash) {
    throw "Fail-closed: SHA-256 mismatch for $asset (expected $expectedHash, got $actualHash)."
  }

  if (-not $PSCmdlet -or $PSCmdlet.ShouldProcess($InstallDir, "install $asset ($Version)")) {
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    $dest = Join-Path $InstallDir 'arg-luna.exe'
    $oldDest = "$dest.old"

    if (Test-Path $dest) {
      Get-CimInstance Win32_Process -Filter "Name='arg-luna.exe'" -ErrorAction SilentlyContinue |
        Where-Object { $_.CommandLine -match '\sserve(\s|$)' } |
        ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
      Start-Sleep -Milliseconds 200
      if (Test-Path $oldDest) { Remove-Item -Force $oldDest -ErrorAction SilentlyContinue }
      Move-Item -Force -Path $dest -Destination $oldDest -ErrorAction SilentlyContinue
    }
    Move-Item -Force -Path $binTmp -Destination $dest
    Remove-Item -Force $oldDest -ErrorAction SilentlyContinue

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $parts = @()
    if ($userPath) { $parts = $userPath -split ';' | Where-Object { $_ } }
    if ($parts -notcontains $InstallDir) {
      $newPath = if ($userPath) { "$userPath;$InstallDir" } else { $InstallDir }
      [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
      $env:Path = "$env:Path;$InstallDir"
    }

    Write-Output "Installed $dest ($Version, SHA-256 verified)"
    if (-not $NoSync) {
      & $dest install --sync
      if ($LASTEXITCODE -ne 0) { throw 'arg-luna install --sync failed.' }
      & $dest doctor
    }
  }
} finally {
  if (Test-Path $tmpDir) {
    Remove-Item -Recurse -Force -Path $tmpDir -ErrorAction SilentlyContinue
  }
}
