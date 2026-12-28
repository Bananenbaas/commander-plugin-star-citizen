param(
    [string]$Install
)

$ErrorActionPreference = 'Stop'

$repo = $PSScriptRoot
$dist = Join-Path $repo 'dist\star-citizen'
$programName = 'sc-plugin.exe'

function Stop-Build([string]$Message) {
    Write-Host $Message -ForegroundColor Red
    exit 1
}

function Assert-Success([string]$Step) {
    if ($LASTEXITCODE -ne 0) {
        Stop-Build "$Step failed."
    }
}

function Assert-OnPath([string]$Command) {
    if (-not (Get-Command $Command -CommandType Application -ErrorAction SilentlyContinue)) {
        Stop-Build "$Command is not on PATH. Install it, open a new PowerShell window and run this again."
    }
}

function Test-Link([IO.FileSystemInfo]$Item) {
    return [bool]($Item.Attributes -band [IO.FileAttributes]::ReparsePoint)
}

function Assert-NoLink([string]$Folder) {
    $item = Get-Item -LiteralPath $Folder -Force -ErrorAction SilentlyContinue
    if ($item -and (Test-Link $item)) {
        Stop-Build "'$Folder' is a link to another folder. Remove the link and run this again."
    }
}

function Resolve-ConfigurationFolder([string]$Folder) {
    if ([string]::IsNullOrWhiteSpace($Folder) -or -not (Test-Path -LiteralPath $Folder -PathType Container)) {
        Stop-Build "There is no folder '$Folder'."
    }
    $full = (Resolve-Path -LiteralPath $Folder).ProviderPath
    if (-not (Test-Path -LiteralPath (Join-Path $full 'settings.toml') -PathType Leaf)) {
        Stop-Build "'$Folder' holds no settings.toml, so it is not Commander's configuration folder."
    }
    return $full
}

function Get-GoFolder([string]$Name) {
    $value = go env -C $repo $Name
    Assert-Success "go env $Name"
    return $value
}

function Get-Version {
    $version = git -C $repo describe --tags --always --dirty
    Assert-Success 'git describe'
    return $version
}

function Build-Program([string]$Target, [string]$Version) {
    $previous = @{ GOOS = $env:GOOS; GOARCH = $env:GOARCH; CGO_ENABLED = $env:CGO_ENABLED }
    try {
        $env:GOOS = 'windows'
        $env:GOARCH = 'amd64'
        $env:CGO_ENABLED = '0'
        go build -C $repo -trimpath -ldflags "-s -w -X main.version=$Version" -o $Target ./cmd/sc-plugin
        Assert-Success 'go build'
    }
    finally {
        foreach ($name in $previous.Keys) {
            [Environment]::SetEnvironmentVariable($name, $previous[$name])
        }
    }
}

function Find-LocalPath([string]$Program) {
    $byteForByte = [Text.Encoding]::GetEncoding(28591)
    $content = $byteForByte.GetString([IO.File]::ReadAllBytes($Program))
    $folders = @($env:USERPROFILE, $repo, (Get-GoFolder 'GOROOT')) + ((Get-GoFolder 'GOPATH') -split ';')
    foreach ($folder in $folders) {
        if (-not $folder) {
            continue
        }
        $trimmed = $folder.TrimEnd('\', '/')
        foreach ($spelling in $trimmed.Replace('/', '\'), $trimmed.Replace('\', '/')) {
            $sought = $byteForByte.GetString([Text.Encoding]::UTF8.GetBytes($spelling))
            if ($content.IndexOf($sought, [StringComparison]::OrdinalIgnoreCase) -ge 0) {
                return $spelling
            }
        }
    }
}

function Write-ReleaseInfo {
    go run -C $repo ./tools/release -describe $dist
    Assert-Success 'Asking the program for its version'
}

function Get-FilesWithoutFollowingLinks([string]$Folder) {
    foreach ($item in Get-ChildItem -LiteralPath $Folder -Force) {
        if (-not $item.PSIsContainer) {
            $item
        }
        elseif (-not (Test-Link $item)) {
            Get-FilesWithoutFollowingLinks $item.FullName
        }
    }
}

function Get-RelativePath([string]$Folder, [string]$Path) {
    return $Path.Substring($Folder.TrimEnd('\').Length + 1)
}

function Get-TrackedFiles([string]$Folder) {
    $names = git -C $Folder -c core.quotepath=off ls-files
    Assert-Success 'git ls-files'
    foreach ($name in $names) {
        Get-Item -LiteralPath (Join-Path $Folder $name) -Force
    }
}

function Copy-Tree([string]$Source, [string]$Target, [string[]]$Extensions) {
    New-Item -ItemType Directory -Force -Path $Target | Out-Null
    foreach ($file in Get-TrackedFiles $Source) {
        if ($Extensions -notcontains $file.Extension) {
            continue
        }
        $copy = Join-Path $Target (Get-RelativePath $Source $file.FullName)
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $copy) | Out-Null
        Copy-Item -LiteralPath $file.FullName -Destination $copy
    }
}

function Copy-UsedDrawings([string]$Kind, [string]$Ready) {
    $buttons = Get-Content -Raw -LiteralPath (Join-Path $Ready 'devices\displaypad\profiles\star-citizen.toml')
    $target = Join-Path $Ready "media\$Kind\star-citizen"
    New-Item -ItemType Directory -Force -Path $target | Out-Null
    foreach ($file in Get-TrackedFiles (Join-Path $repo "assets\$Kind")) {
        if ($buttons.Contains("media/$Kind/star-citizen/$($file.Name)")) {
            Copy-Item -LiteralPath $file.FullName -Destination $target
        }
    }
}

function New-DistFolder {
    Assert-NoLink (Split-Path -Parent $dist)
    Assert-NoLink $dist
    if (Test-Path -LiteralPath $dist) {
        Remove-Item -LiteralPath $dist -Recurse -Force
    }
    New-Item -ItemType Directory -Force -Path $dist, (Join-Path $dist 'data') | Out-Null

    $program = Join-Path $dist $programName
    Build-Program $program (Get-Version)
    $leaked = Find-LocalPath $program
    if ($leaked) {
        Remove-Item -LiteralPath $program -Force
        Stop-Build "$programName holds a path of this PC, so it was deleted: $leaked"
    }
    Write-ReleaseInfo

    $copies = @{
        'dist-files\plugin.toml'    = 'plugin.toml'
        'dist-files\README.txt'     = 'README.txt'
        'LICENSE'                   = 'LICENSE.txt'
        'third_party\cig\LICENSE'   = 'LICENSE-CIG.txt'
        'third_party\cig\NOTICE'    = 'NOTICE-CIG.txt'
        'THIRD-PARTY-NOTICES.txt'   = 'THIRD-PARTY-NOTICES.txt'
    }
    foreach ($source in $copies.Keys) {
        Copy-Item -LiteralPath (Join-Path $repo $source) -Destination (Join-Path $dist $copies[$source])
    }
    Copy-Tree (Join-Path $repo 'templates') (Join-Path $dist 'templates') '.toml', '.md'
    foreach ($kind in 'pictures', 'symbols') {
        $drawings = Join-Path $repo "assets\$kind"
        Copy-Tree $drawings (Join-Path $dist $kind) '.png'
        Copy-UsedDrawings $kind (Join-Path $dist 'templates\ready')
    }
}

function Test-ProgramNotRunning([string]$Program) {
    if (-not (Test-Path -LiteralPath $Program)) {
        return $true
    }
    try {
        [IO.File]::Open($Program, 'Open', 'Write', 'None').Close()
        return $true
    }
    catch {
        return $false
    }
}

function Install-Plugin([string]$ConfigurationFolder) {
    foreach ($needed in 'plugin.toml', $programName) {
        if (-not (Test-Path -LiteralPath (Join-Path $dist $needed) -PathType Leaf)) {
            Stop-Build "The built folder holds no $needed."
        }
    }
    $target = Join-Path $ConfigurationFolder 'plugins\star-citizen'
    Assert-NoLink $target
    if (-not (Test-ProgramNotRunning (Join-Path $target $programName))) {
        Stop-Build "Switch the plugin off in Commander's Settings first, then run this again."
    }

    New-Item -ItemType Directory -Force -Path $target, (Join-Path $target 'data') | Out-Null
    $built = @{}
    foreach ($file in Get-FilesWithoutFollowingLinks $dist) {
        $relative = Get-RelativePath $dist $file.FullName
        $built[$relative] = $true
        $copy = Join-Path $target $relative
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $copy) | Out-Null
        Copy-Item -LiteralPath $file.FullName -Destination $copy -Force
    }
    foreach ($file in @(Get-FilesWithoutFollowingLinks $target)) {
        $relative = Get-RelativePath $target $file.FullName
        if ($relative -notlike 'data\*' -and -not $built.ContainsKey($relative)) {
            Remove-Item -LiteralPath $file.FullName -Force
        }
    }
    Write-Host "Switch the plugin on in Commander's Settings. After an update Commander asks for your consent again."
}

$installing = $PSBoundParameters.ContainsKey('Install')
if ($installing) {
    $configurationFolder = Resolve-ConfigurationFolder $Install
}
Assert-OnPath 'go'
Assert-OnPath 'git'
New-DistFolder
Write-Host 'Built dist\star-citizen.'
if ($installing) {
    Install-Plugin $configurationFolder
}
