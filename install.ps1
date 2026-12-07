[CmdletBinding(SupportsShouldProcess=$true)]
param([string]$InstallDir = "$env:LOCALAPPDATA\arg-luna\bin", [switch]$Sync)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$go = Get-Command go -ErrorAction SilentlyContinue
if (-not $go) { throw 'Go is required; install Go 1.22+ before building arg-luna.' }
$version = (& go version)
if ($version -notmatch 'go1\.(2[2-9]|[3-9][0-9])') { throw "Unsupported Go version: $version" }
if ($PSCmdlet.ShouldProcess($InstallDir, 'build and install arg-luna')) {
  New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
  & go build -trimpath -ldflags '-s -w' -o (Join-Path $InstallDir 'arg-luna.exe') (Join-Path $root 'cmd\arg-luna')
  if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
  if ($Sync) { & (Join-Path $InstallDir 'arg-luna.exe') sync-antigravity; if ($LASTEXITCODE -ne 0) { throw 'Dry-run sync failed.' } }
  Write-Output "Installed $InstallDir\arg-luna.exe"
}
