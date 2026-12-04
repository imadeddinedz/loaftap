$ErrorActionPreference = "Stop"

$Repo = if ($env:LOAFTAP_REPO) { $env:LOAFTAP_REPO } else { "imadeddinedz/loaftap" }
$Version = if ($env:LOAFTAP_VERSION) { $env:LOAFTAP_VERSION } else { "latest" }
$InstallDir = if ($env:LOAFTAP_INSTALL_DIR) { $env:LOAFTAP_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "loaftap\bin" }

$Arch = if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { throw "Unsupported 32-bit Windows architecture" }

if ($Version -eq "latest") {
    $Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
    $Tag = $Release.tag_name
} else {
    $Tag = $Version
}

$VerNoV = $Tag.TrimStart("v")
$Archive = "loaftap_${VerNoV}_windows_${Arch}.zip"
$BaseUrl = "https://github.com/$Repo/releases/download/$Tag"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("loaftap-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
    $ArchivePath = Join-Path $TmpDir $Archive
    $ChecksumPath = Join-Path $TmpDir "checksums.txt"

    Write-Host "Downloading $BaseUrl/$Archive..."
    Invoke-WebRequest -Uri "$BaseUrl/$Archive" -OutFile $ArchivePath
    Invoke-WebRequest -Uri "$BaseUrl/checksums.txt" -OutFile $ChecksumPath

    $ExpectedLine = Get-Content $ChecksumPath | Where-Object { $_ -match "\s+$Archive$" } | Select-Object -First 1
    if ($ExpectedLine) {
        $ExpectedHash = ($ExpectedLine -split "\s+")[0].ToLowerInvariant()
        $ActualHash = (Get-FileHash -Path $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($ExpectedHash -ne $ActualHash) {
            throw "Checksum mismatch for $Archive (expected $ExpectedHash, got $ActualHash)"
        }
    }

    Expand-Archive -Path $ArchivePath -DestinationPath $TmpDir -Force
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item -Path (Join-Path $TmpDir "loaftap.exe") -Destination (Join-Path $InstallDir "loaftap.exe") -Force

    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($UserPath -notlike "*$InstallDir*") {
        [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
        Write-Host "Added $InstallDir to User PATH. Restart your terminal to use loaftap."
    }

    Write-Host "Installed loaftap $Tag to $InstallDir\loaftap.exe"
} finally {
    Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
