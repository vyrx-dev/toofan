$ErrorActionPreference = 'Stop'

$Repo = "vyrx-dev/toofan"
$InstallDir = Join-Path $env:USERPROFILE ".local\bin"
$LegacyBin = Join-Path $env:LOCALAPPDATA "toofan\bin"

function Get-Arch {
    $arch = $null
    try {
        $arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLower()
    } catch {
        $arch = $env:PROCESSOR_ARCHITECTURE.ToLower()
    }
    switch ($arch) {
        'x64'   { return 'amd64' }
        'amd64' { return 'amd64' }
        'arm64' { return 'arm64' }
        default { throw "Unsupported architecture: $arch" }
    }
}

function Get-LatestVersion {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ 'User-Agent' = 'toofan-installer' } -UseBasicParsing
    $tag = $release.tag_name
    if (-not $tag) { throw "Could not determine latest release tag." }
    return $tag.TrimStart('v')
}

$arch = Get-Arch
Write-Host "Fetching latest toofan..."
$version = Get-LatestVersion

$base = "https://github.com/$Repo/releases/latest/download"
$tarName = "toofan_${version}_windows_${arch}.tar.gz"
$zipName = "toofan_${version}_windows_${arch}.zip"
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) "toofan-install"
if (Test-Path $tmp) { Remove-Item -Recurse -Force $tmp }
New-Item -ItemType Directory -Path $tmp | Out-Null

$archive = $null
foreach ($name in @($tarName, $zipName)) {
    $url = "$base/$name"
    $dest = Join-Path $tmp $name
    try {
        Invoke-WebRequest -Uri $url -OutFile $dest -UseBasicParsing
        $archive = $dest
        break
    } catch {
        if (Test-Path $dest) { Remove-Item -Force $dest }
    }
}
if (-not $archive) {
    throw "Release asset not found for windows/$arch (tried $tarName, $zipName)."
}

if ($archive.EndsWith('.zip')) {
    Expand-Archive -Path $archive -DestinationPath $tmp -Force
} else {
    tar -xzf $archive -C $tmp
}

$exe = Join-Path $tmp "toofan.exe"
if (-not (Test-Path $exe)) {
    throw "toofan.exe not found in the downloaded archive."
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item -Force $exe (Join-Path $InstallDir "toofan.exe")
Write-Host "Installed to $(Join-Path $InstallDir 'toofan.exe')"

$legacyExe = Join-Path $LegacyBin "toofan.exe"
if (Test-Path $legacyExe) {
    Remove-Item -Force $legacyExe
}

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (-not $userPath) { $userPath = '' }
$pathParts = @($userPath -split ';' | Where-Object { $_ -ne '' -and $_ -ne $LegacyBin })
if ($pathParts -notcontains $InstallDir) {
    $pathParts += $InstallDir
    [Environment]::SetEnvironmentVariable('Path', ($pathParts -join ';'), 'User')
    $env:Path = $env:Path.TrimEnd(';') + ';' + $InstallDir
    Write-Host "Added $InstallDir to your user PATH. Restart your terminal for other sessions to pick it up."
}

Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue

& (Join-Path $InstallDir "toofan.exe")