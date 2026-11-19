param([ValidateSet('amd64', 'arm64')][string]$Architecture = 'amd64')

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$go = (Get-Command go -CommandType Application).Source
$original = @($env:GOOS, $env:GOARCH, $env:CGO_ENABLED)
$filename = if ($Architecture -eq 'arm64') { 'EyeBreak-arm64.exe' } else { 'EyeBreak.exe' }
$out = Join-Path (Join-Path $root 'dist') $filename

Push-Location -LiteralPath $root
try {
    $env:GOOS = 'windows'
    $env:GOARCH = $Architecture
    $env:CGO_ENABLED = '0'
    & $go build -mod=readonly -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o $out ./cmd/eyebreak
    if ($LASTEXITCODE -ne 0) { throw "EyeBreak build failed (go exit $LASTEXITCODE)." }
    Write-Output $out
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $original
    Pop-Location
}
