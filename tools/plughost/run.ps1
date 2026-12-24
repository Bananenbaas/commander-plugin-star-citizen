param(
    [string]$Commander,
    [string]$Revision = 'HEAD'
)

$ErrorActionPreference = 'Stop'

$repo = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$managerFile = 'screen\internal\plugin\manager.go'

function Stop-Run([string]$Message) {
    Write-Host $Message -ForegroundColor Red
    exit 1
}

function Assert-Success([string]$Step) {
    if ($LASTEXITCODE -ne 0) {
        Stop-Run "$Step failed."
    }
}

function Assert-OnPath([string]$Command) {
    if (-not (Get-Command $Command -CommandType Application -ErrorAction SilentlyContinue)) {
        Stop-Run "$Command is not on PATH. Install it, open a new PowerShell window and run this again."
    }
}

function Test-Commander([string]$Folder) {
    return Test-Path -LiteralPath (Join-Path $Folder $managerFile) -PathType Leaf
}

function Find-Commander {
    $found = @(Get-ChildItem -LiteralPath (Split-Path -Parent $repo) -Directory | Where-Object { Test-Commander $_.FullName })
    if ($found.Count -ne 1) {
        Stop-Run "Found $($found.Count) folders with Commander's source beside this repo. Name the right one with -Commander."
    }
    return $found[0].FullName
}

function Resolve-Commander([string]$Folder) {
    if (-not (Test-Commander $Folder)) {
        Stop-Run "'$Folder' holds no $managerFile, so it is not Commander's source."
    }
    return (Resolve-Path -LiteralPath $Folder).ProviderPath
}

function New-TemporaryFolder {
    $folder = Join-Path ([IO.Path]::GetTempPath()) "plughost-$([Guid]::NewGuid())"
    New-Item -ItemType Directory -Path $folder | Out-Null
    return $folder
}

function Copy-CommanderSource([string]$From, [string]$Commit, [string]$Target) {
    $archive = Join-Path $Target 'screen.zip'
    git -C $From archive --format=zip "--output=$archive" $Commit screen
    Assert-Success 'git archive'
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::ExtractToDirectory($archive, $Target)
    return Join-Path $Target 'screen'
}

function Build-TestHost([string]$Source, [string]$Program) {
    $package = Join-Path $Source 'cmd\plughost'
    New-Item -ItemType Directory -Path $package | Out-Null
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'main.go') -Destination $package
    go build -C $Source -o $Program ./cmd/plughost
    Assert-Success 'go build'
}

Assert-OnPath 'go'
Assert-OnPath 'git'
if ($Commander) {
    $source = Resolve-Commander $Commander
}
else {
    $source = Find-Commander
}
$commit = git -C $source rev-parse --verify --short "$Revision^{commit}"
Assert-Success 'git rev-parse'

$previous = @{ SC_PLUGHOST = $env:SC_PLUGHOST; GOWORK = $env:GOWORK }
$temporary = New-TemporaryFolder
try {
    $env:GOWORK = 'off'
    $program = Join-Path $temporary 'plughost.exe'
    $copy = Copy-CommanderSource $source $commit $temporary
    Build-TestHost $copy $program

    Write-Host "Testing the plugin against Commander $commit."
    $env:SC_PLUGHOST = $program
    go -C $repo test -count=1 -v ./internal/e2e
    Assert-Success 'The test'
}
finally {
    foreach ($name in $previous.Keys) {
        [Environment]::SetEnvironmentVariable($name, $previous[$name])
    }
    Remove-Item -LiteralPath $temporary -Recurse -Force
}
