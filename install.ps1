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
  $dest = Join-Path $InstallDir 'arg-luna.exe'
  $buildVer = ''
  $git = Get-Command git -ErrorAction SilentlyContinue
  if ($git) {
    $tag = (& git -C $root describe --tags --abbrev=0 2>$null)
    if ($LASTEXITCODE -eq 0 -and $tag) {
      $buildVer = ($tag.Trim() -replace '^v', '')
    }
  }
  $ldflags = '-s -w'
  if ($buildVer) { $ldflags = "$ldflags -X arg-luna/internal/buildinfo.Version=$buildVer" }

  if (Test-Path $dest) {
    Get-CimInstance Win32_Process -Filter "Name='arg-luna.exe'" -ErrorAction SilentlyContinue |
      Where-Object { $_.CommandLine -match '\sserve(\s|$)' } |
      ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
    Start-Sleep -Milliseconds 200
  }

  & go build -trimpath -ldflags $ldflags -o $dest (Join-Path $root 'cmd\arg-luna')
  if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }

  $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
  if (($userPath -split ';') -notcontains $InstallDir) {
    [Environment]::SetEnvironmentVariable('Path', "$userPath;$InstallDir", 'User')
    $env:Path = "$env:Path;$InstallDir"
  }

  if ($Sync) {
    & $dest install --sync
    if ($LASTEXITCODE -ne 0) { throw 'arg-luna install --sync failed.' }
    & $dest doctor
  }
  Write-Output "Installed $dest"
}
