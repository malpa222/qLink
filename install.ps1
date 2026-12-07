[CmdletBinding(DefaultParameterSetName='Online')]
param(
    [Parameter(ParameterSetName='Online')]
    [ValidatePattern('^v[0-9]+\.[0-9]+\.[0-9]+$')]
    [string]$Version,
    [Parameter(Mandatory, ParameterSetName='Offline')]
    [string]$FromDir,
    [string]$InstallDir = "$env:LOCALAPPDATA\Programs\OpenADR"
)

$ErrorActionPreference = 'Stop'
$arch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
if ($arch -ne 'AMD64') { throw 'Open-ADR requires Windows x64.' }
$archive = 'open-adr-windows-amd64.zip'
$InstallDir = [IO.Path]::GetFullPath($InstallDir)
if (Test-Path -LiteralPath $InstallDir) {
    if (((Get-Item -LiteralPath $InstallDir).Attributes -band [IO.FileAttributes]::ReparsePoint) -or
        !(Test-Path -LiteralPath "$InstallDir/.installed" -PathType Leaf)) {
        throw "Refusing to replace unmanaged installation at $InstallDir"
    }
}
$work = Join-Path (Split-Path -Parent $InstallDir) ('.open-adr-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work -Force | Out-Null
try {
    $source = if ($Version) { "download/$Version" } else { 'latest/download' }
    foreach ($file in 'SHA256SUMS', $archive) {
        if ($FromDir) {
            Copy-Item -LiteralPath (Join-Path $FromDir $file) -Destination $work
        } else {
            Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/malpa222/open-adr/releases/$source/$file" -OutFile "$work/$file"
        }
    }
    $pattern = '^([a-fA-F0-9]{64})\s+\*?' + [regex]::Escape($archive) + '$'
    $checks = @(Select-String -LiteralPath "$work/SHA256SUMS" -Pattern $pattern)
    if ($checks.Count -ne 1 -or (Get-FileHash -LiteralPath "$work/$archive" -Algorithm SHA256).Hash -ne $checks[0].Matches[0].Groups[1].Value) {
        throw "Missing, ambiguous or incorrect checksum for $archive"
    }
    Expand-Archive -LiteralPath "$work/$archive" -DestinationPath "$work/new"
    foreach ($file in 'open-adr.exe', 'relate_ffi.dll') {
        if (!(Get-Item -LiteralPath "$work/new/$file").Length) { throw "Empty file: $file" }
    }
    New-Item -ItemType File -Path "$work/new/.installed" | Out-Null
    if (Test-Path -LiteralPath $InstallDir) { [IO.Directory]::Move($InstallDir, "$work/old") }
    [IO.Directory]::Move("$work/new", $InstallDir)
    Write-Output "Installed $InstallDir\open-adr.exe"
    Write-Output "Add $InstallDir to PATH or use the absolute path in your MCP client."
} finally {
    if ((Test-Path -LiteralPath "$work/old") -and !(Test-Path -LiteralPath $InstallDir)) {
        [IO.Directory]::Move("$work/old", $InstallDir)
    }
    Remove-Item -LiteralPath $work -Recurse -Force
}
