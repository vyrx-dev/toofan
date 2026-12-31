& {
    $ErrorActionPreference = 'Stop'

    $Repo = "vyrx-dev/toofan"
    $InstallDir = Join-Path $env:USERPROFILE ".local\bin"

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

    $base = "https://github.com/$Repo/releases/download/v$version"
    $tarName = "toofan_${version}_windows_${arch}.tar.gz"
    $tmp = Join-Path ([System.IO.Path]::GetTempPath()) ([System.IO.Path]::GetRandomFileName())
    New-Item -ItemType Directory -Path $tmp | Out-Null

    try {
        $archive = Join-Path $tmp $tarName
        Invoke-WebRequest -Uri "$base/$tarName" -OutFile $archive -UseBasicParsing
        tar -xzf $archive -C $tmp
        if ($LASTEXITCODE -ne 0) {
            throw "Failed to extract $tarName."
        }

        $exe = Join-Path $tmp "toofan.exe"
        if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
            throw "toofan.exe not found in the downloaded archive."
        }

        New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
        Copy-Item -Force -LiteralPath $exe -Destination (Join-Path $InstallDir "toofan.exe")
        Write-Host "Installed to $(Join-Path $InstallDir 'toofan.exe')"
    } finally {
        Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not $userPath) { $userPath = '' }
    $pathParts = @($userPath -split ';' | Where-Object { $_ -ne '' })
    if ($pathParts -notcontains $InstallDir) {
        $pathParts += $InstallDir
        [Environment]::SetEnvironmentVariable('Path', ($pathParts -join ';'), 'User')
        Write-Host "Added $InstallDir to your user PATH. Restart your terminal for other sessions to pick it up."
    }
    if (($env:Path -split ';') -notcontains $InstallDir) {
        $env:Path = $env:Path.TrimEnd(';') + ';' + $InstallDir
    }

    & (Join-Path $InstallDir "toofan.exe")
}
