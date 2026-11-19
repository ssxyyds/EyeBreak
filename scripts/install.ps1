param([ValidateSet('amd64', 'arm64')][string]$Architecture = 'amd64')

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$filename = if ($Architecture -eq 'arm64') { 'EyeBreak-arm64.exe' } else { 'EyeBreak.exe' }
$source = Join-Path (Join-Path $root 'dist') $filename
if (!(Test-Path -LiteralPath $source -PathType Leaf)) {
    throw "Build EyeBreak first: .\scripts\build.ps1 -Architecture $Architecture"
}

$dir = Join-Path $env:LOCALAPPDATA 'Programs\EyeBreak'
$target = Join-Path $dir 'EyeBreak.exe'
New-Item -Path $dir -ItemType Directory -Force | Out-Null
Copy-Item -LiteralPath $source -Destination $target
Write-Output $target
