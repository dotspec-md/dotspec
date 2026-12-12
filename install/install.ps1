# Run in Windows PowerShell or PowerShell 7.
& {
    $ErrorActionPreference = 'Stop'
    $tag = 'v0.1.0-alpha.6'
    $cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($cpu) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        default { throw "Unsupported Windows architecture: $cpu" }
    }
    $archive = "dotspec_$($tag.Substring(1))_windows_$arch.zip"
    $base = "https://github.com/dotspec-md/dotspec/releases/download/$tag"
    $bin = Join-Path $env:LOCALAPPDATA 'dotspec\bin'
    $stage = Join-Path $bin ([Guid]::NewGuid().ToString())
    $null = New-Item -ItemType Directory -Path $stage -Force
    try {
        foreach ($file in @('checksums.txt', $archive)) {
            $out = Join-Path $stage $file
            if ($env:DOTSPEC_RELEASE_DIR) {
                Copy-Item -LiteralPath (Join-Path $env:DOTSPEC_RELEASE_DIR $file) -Destination $out
            } else {
                Invoke-WebRequest -UseBasicParsing -Uri "$base/$file" -OutFile $out
            }
        }
        $lines = @(Get-Content (Join-Path $stage 'checksums.txt') | Where-Object { ($_ -split '\s+')[1] -eq $archive })
        $zip = Join-Path $stage $archive
        if ($lines.Count -ne 1 -or ($lines[0] -split '\s+')[0] -ne (Get-FileHash $zip -Algorithm SHA256).Hash) {
            throw "Checksum mismatch for $archive"
        }
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        $bundle = [IO.Compression.ZipFile]::OpenRead($zip)
        $exe = Join-Path $stage 'dotspec.exe'
        try {
            [IO.Compression.ZipFileExtensions]::ExtractToFile($bundle.GetEntry('dotspec.exe'), $exe)
        } finally { $bundle.Dispose() }
        & $exe --version
        if ($LASTEXITCODE -ne 0) { throw "Cannot run $exe" }
        $receipt = Join-Path $stage 'receipt'
        [IO.File]::WriteAllText($receipt, (Get-FileHash $exe -Algorithm SHA256).Hash)
        $dest = Join-Path $bin 'dotspec.exe'
        if (Test-Path -LiteralPath $dest) { [IO.File]::Replace($exe, $dest, (Join-Path $stage 'previous.exe')) }
        else { [IO.File]::Move($exe, $dest) }
        Move-Item -LiteralPath $receipt -Destination (Join-Path $bin '.dotspec.sha256') -Force
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        if ($bin -notin ($userPath -split ';')) {
            [Environment]::SetEnvironmentVariable('Path', "$bin;$userPath", 'User')
        }
        $env:Path = "$bin;" + (($env:Path -split ';' | Where-Object { $_ -ne $bin }) -join ';')
        Write-Output "Installed $dest"
    } finally { Remove-Item -LiteralPath $stage -Recurse -Force }
}
