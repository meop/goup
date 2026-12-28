[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$GoupRepo = 'meop/goup'
$GoupBin = "$env:USERPROFILE\.goup\bin"
$Releases = "https://github.com/$GoupRepo/releases"

$IsArm64 = [System.Runtime.InteropServices.RuntimeInformation]::ProcessArchitecture -eq `
  [System.Runtime.InteropServices.Architecture]::Arm64
$GoArch = if ($IsArm64) { 'arm64' } else { 'amd64' }

# curl.exe comes with Windows, and Windows PowerShell's own download commands cannot retry
function Fetch {
  curl.exe --fail --retry 3 --retry-max-time 30 --location --no-progress-meter @args
  if ($LASTEXITCODE -ne 0) { throw "download failed: $($args[-1])" }
}

# no GitHub API, so no rate limit and no token. the newest release is where the
# release page's "latest" address redirects to
Write-Host "Fetching latest goup release: github.com/$GoupRepo"
$resolved = Fetch --head --output NUL --write-out '%{url_effective}' --url "$Releases/latest"
$Tag = ([string]$resolved).TrimEnd('/').Split('/')[-1]
if ($Tag -notmatch '^v\d') {
  Write-Error "Could not read the latest release from $Releases/latest"
  exit 1
}
Write-Host "  version: $Tag"

$Asset = "goup-$($Tag.TrimStart('v'))-windows-$GoArch.zip"
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ([System.IO.Path]::GetRandomFileName())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
  Write-Host "  downloading $Releases/download/$Tag/$Asset"
  Fetch --output "$tmp\$Asset" --url "$Releases/download/$Tag/$Asset"
  Fetch --output "$tmp\SHA256SUMS" --url "$Releases/download/$Tag/SHA256SUMS"

  $want = (Get-Content "$tmp\SHA256SUMS" | Where-Object { $_ -match " $([regex]::Escape($Asset))$" } | Select-Object -First 1) -split '\s+' | Select-Object -First 1
  $got = (Get-FileHash -Algorithm SHA256 "$tmp\$Asset").Hash.ToLower()
  if (-not $want -or $want.ToLower() -ne $got) {
    Write-Error "$Asset does not match its checksum (want: $want, got: $got)"
    exit 1
  }

  Expand-Archive "$tmp\$Asset" -DestinationPath "$tmp\unpacked" -Force
  $exe = Get-ChildItem "$tmp\unpacked" -Recurse -Filter 'goup.exe' | Select-Object -First 1
  if (-not $exe) {
    Write-Error "goup.exe not found in $Asset"
    exit 1
  }
  New-Item -ItemType Directory -Path $GoupBin -Force | Out-Null
  Copy-Item $exe.FullName "$GoupBin\goup.exe" -Force
  Write-Host "  installed $GoupBin\goup.exe"
} finally {
  Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Host ''
Write-Host 'Refer to the project README for how to activate goup in your shell.'
