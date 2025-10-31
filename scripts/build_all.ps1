<#
.SYNOPSIS
  Build multi-platform Go binaries and zip them into an output folder.

.PARAMETER ProjectDir
  Root directory of the Go project (where go.mod is). Default = parent folder of this script.

.PARAMETER OutDir
  Output folder for binaries and zips. Default = _build inside ProjectDir.

.PARAMETER PackagePath
  Package path to build relative to ProjectDir (default "." meaning ProjectDir). Use "./cmd/portscan" if your main is in cmd/portscan.

.EXAMPLE
  .\build_all.ps1
  .\build_all.ps1 -ProjectDir "..\.." -OutDir "..\_build" -PackagePath "./cmd/portscan"
#>

[CmdletBinding()]
param(
    [string] $ProjectDir = "",
    [string] $OutDir = "",
    [string] $PackagePath = "."
)

$ErrorActionPreference = "Stop"

# Detect script directory and default project dir to parent of the script when not provided
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
if ([string]::IsNullOrWhiteSpace($ProjectDir)) {
    $ProjectDir = (Resolve-Path (Join-Path $scriptDir "..")).Path
} else {
    $ProjectDir = (Resolve-Path $ProjectDir).Path
}

# Default output dir inside project dir
if ([string]::IsNullOrWhiteSpace($OutDir)) {
    $OutDir = Join-Path $ProjectDir "_build"
} else {
    # If relative path given, resolve relative to current working directory
    if (-not [System.IO.Path]::IsPathRooted($OutDir)) {
        $OutDir = Resolve-Path $OutDir -ErrorAction SilentlyContinue
        if ($null -eq $OutDir) {
            $OutDir = Join-Path $ProjectDir $OutDir
        } else {
            $OutDir = $OutDir.Path
        }
    }
}

# Ensure output folder exists
if (-not (Test-Path $OutDir)) {
    New-Item -ItemType Directory -Path $OutDir | Out-Null
}

Write-Host "ProjectDir: $ProjectDir"
Write-Host "OutDir: $OutDir"
Write-Host "PackagePath: $PackagePath"

# Targets to build (add/remove as you like)
$targets = @(
    @{GOOS="linux";   GOARCH="amd64"},
    @{GOOS="linux";   GOARCH="arm64"},
    @{GOOS="linux";   GOARCH="386"},
    @{GOOS="windows"; GOARCH="amd64"},
    @{GOOS="windows"; GOARCH="386"},
    @{GOOS="darwin";  GOARCH="amd64"},
    @{GOOS="darwin";  GOARCH="arm64"}
)

$BaseName = "portscan"

# Change to project dir so `go build` compiles the correct package
Push-Location -Path $ProjectDir
try {
    # quick check for go.mod to warn if project root seems wrong
    if (-not (Test-Path (Join-Path $ProjectDir "go.mod"))) {
        Write-Warning "go.mod not found in $ProjectDir. Ensure ProjectDir points to your module root or set -PackagePath to the folder with main.go"
    }

    foreach ($t in $targets) {
        $goos = $t.GOOS
        $goarch = $t.GOARCH

        $binName = "$BaseName-$goos-$goarch"
        $ext = ""
        if ($goos -eq "windows") { $ext = ".exe" }

        $outBinPath = Join-Path $OutDir ($binName + $ext)

        Write-Host "=> Building $goos/$goarch -> $outBinPath"

        # set env vars only for the child process
        $env:GOOS = $goos
        $env:GOARCH = $goarch

        # run go build for the requested package
        # Use -trimpath and -ldflags para reduzir tamanho se quiser (opcional)
        $buildCmd = @("build", "-o", $outBinPath, $PackagePath)
        $proc = Start-Process -FilePath "go" -ArgumentList $buildCmd -NoNewWindow -Wait -PassThru -RedirectStandardError "$OutDir\go-build-error.txt"
        if ($proc.ExitCode -ne 0) {
            Write-Warning "go build failed for $goos/$goarch (exit code $($proc.ExitCode)). See $OutDir\go-build-error.txt"
            # cleanup env and continue to next target
            Remove-Item Env:GOOS -ErrorAction SilentlyContinue
            Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
            continue
        }

        # cleanup env vars
        Remove-Item Env:GOOS -ErrorAction SilentlyContinue
        Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

        if (-not (Test-Path $outBinPath)) {
            Write-Warning "Build did not produce the expected file: $outBinPath. Skipping zip."
            continue
        }

        # Resolve absolute paths
        $fullBinPath = (Resolve-Path $outBinPath).Path
        $zipPath = Join-Path (Resolve-Path $OutDir).Path ($binName + ".zip")

        if (Test-Path $zipPath) { Remove-Item $zipPath -Force }

        Write-Host "   Zipping -> $zipPath"
        Compress-Archive -Path $fullBinPath -DestinationPath $zipPath -Force
    }
}
finally {
    Pop-Location
}

Write-Host "All builds finished. Files in ${OutDir}"
Get-ChildItem -Path $OutDir | Sort-Object Name
