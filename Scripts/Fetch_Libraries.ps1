param (
    [switch]$ForceBundleDirectML
)

$ErrorActionPreference = "Stop"

$ORT_VERSION = "1.24.4"
$DML_RUNTIME_VERSION = "1.15.4"
$NUGET_BASE_URL = "{0}://{1}.{2}.{3}/{4}" -f "https", "api", "nuget", "org", "v3-flatcontainer"
$PYPI_JSON_URL  = "{0}://{1}.{2}/{3}"     -f "https", "pypi", "org", "pypi"

function Get-LatestNuGetVersion([string]$PackageId) {
    $resp = Invoke-RestMethod -Uri "$NUGET_BASE_URL/$($PackageId.ToLower())/index.json"
    $stable = $resp.versions | Where-Object { $_ -notlike "*-*" } | Select-Object -Last 1
    if ($stable) { return $stable } else { return ($resp.versions | Select-Object -Last 1) }
}

function Get-NuGetExtracted([string]$PackageId, [string]$Version, [string]$WorkDir) {
    if (-not $Version -or $Version -eq "latest") { $Version = Get-LatestNuGetVersion $PackageId }
    $id = $PackageId.ToLower(); $ver = $Version.ToLower()
    $zip = Join-Path $WorkDir "$id-$ver.zip"; $dir = Join-Path $WorkDir "$id-$ver"
    Write-Host "Downloading NuGet $PackageId v$Version..."
    Invoke-WebRequest -Uri "$NUGET_BASE_URL/$id/$ver/$id.$ver.nupkg" -OutFile $zip
    Expand-Archive -Path $zip -DestinationPath $dir -Force
    Remove-Item -Path $zip -Force -ErrorAction SilentlyContinue
    return $dir
}

function Install-PyPiCudaWheel([string]$PackageName, [string]$VersionFilter, [string]$DstDir, [string]$WorkDir, [string]$WheelFilter = "*manylinux*x86_64.whl") {
    New-Item -ItemType Directory -Path $DstDir -Force | Out-Null
    Write-Host "Resolving PyPI wheel for $PackageName ($VersionFilter, $WheelFilter)..."
    $meta = Invoke-RestMethod -Uri "$PYPI_JSON_URL/$PackageName/json"

    # Find the latest clean numeric version that actually has a wheel matching $WheelFilter
    $validVersions = $meta.releases.PSObject.Properties.Name |
        Where-Object {
            $_ -like $VersionFilter -and
            $_ -match '^\d+(\.\d+)+$' -and
            ($meta.releases.$_ | Where-Object { $_.packagetype -eq "bdist_wheel" -and $_.filename -like $WheelFilter })
        } |
        Sort-Object { [version]$_ }

    $ver = $validVersions | Select-Object -Last 1
    if (-not $ver) { throw "ERROR: No matching wheel ($WheelFilter) found in any $VersionFilter release of $PackageName" }
    $whl = $meta.releases.$ver | Where-Object { $_.packagetype -eq "bdist_wheel" -and $_.filename -like $WheelFilter } | Select-Object -First 1

    $tag = $WheelFilter -replace '[^a-zA-Z0-9]', ''
    $zip = Join-Path $WorkDir "$PackageName-$ver-$tag.zip"; $dir = Join-Path $WorkDir "$PackageName-$ver-$tag"
    Write-Host "Downloading $PackageName v$ver -> lib/$DstDir..."
    Invoke-WebRequest -Uri $whl.url -OutFile $zip
    Expand-Archive -Path $zip -DestinationPath $dir -Force
    Remove-Item -Path $zip -Force -ErrorAction SilentlyContinue

    $files = Get-ChildItem -Path $dir -Recurse -File | Where-Object { $_.Name -like "*.dll" -or $_.Name -like "*.so*" -or $_.Name -eq "plugins.xml" }
    if (-not $files) { throw "ERROR: No library files found inside $PackageName $ver" }
    $files | Copy-Item -Destination $DstDir -Force
    Write-Host "  Copied $($files.Count) file(s)."
    Remove-Item -Recurse -Force $dir -ErrorAction SilentlyContinue
}

function Install-NuGetRuntime([string]$ExtractedRoot, [string]$Rid, [string]$DstDir) {
    $native = Join-Path $ExtractedRoot "runtimes\$Rid\native"
    if (-not (Test-Path $native) -and $Rid -eq "win-x64") {
        foreach ($alt in @("bin\x64-win", "runtimes\win10-x64\native")) {
            $c = Join-Path $ExtractedRoot $alt; if (Test-Path $c) { $native = $c; break }
        }
    }
    if (-not (Test-Path $native)) { throw "ERROR: Native directory for $Rid not found" }

    Write-Host "Extracting $Rid -> lib/$DstDir..."
    New-Item -ItemType Directory -Path $DstDir -Force | Out-Null
    Get-ChildItem -Path $native -File | Where-Object {
        ($_.Name -like "*.dll" -or $_.Name -like "*.so*" -or $_.Name -like "*.dylib*" -or $_.Name -eq "plugins.xml") -and
        $_.Name -notlike "*_debug.dll" -and
        $_.Name -notlike "*_paddle_*" -and
        $_.Name -notlike "*_pytorch_*" -and
        $_.Name -notlike "*_tensorflow_*"
    } | Copy-Item -Destination $DstDir -Force

    # Resolve any Unix symlinks (NTFS reparse points or zip plain-text pointers)
    Get-ChildItem -Path $DstDir -File | ForEach-Object {
        $f = $_
        if ($f.Attributes -band [System.IO.FileAttributes]::ReparsePoint) {
            $t = Join-Path $DstDir (Split-Path ($f.Target | Select-Object -First 1) -Leaf)
            Remove-Item $f.FullName -Force; if (Test-Path $t) { Copy-Item $t $f.FullName -Force }
        } elseif ($f.Length -gt 0 -and $f.Length -lt 256) {
            $tName = (Get-Content $f.FullName -Raw).Trim()
            $t = Join-Path $DstDir (Split-Path $tName -Leaf)
            if ($tName -and (Test-Path $t)) { Remove-Item $f.FullName -Force; Copy-Item $t $f.FullName -Force }
        }
    }
    Get-ChildItem -Path $DstDir -File | Where-Object { $_.Name -like "libonnxruntime.so.*" -or $_.Name -like "libonnxruntime.*.dylib" } | Remove-Item -Force
}

if ((Test-Path "lib") -and (Get-ChildItem "lib" -Force | Select-Object -First 1)) {
    Write-Error "ERROR: lib folder exists and is not empty"; exit 1
}

New-Item -ItemType Directory -Path "lib" -Force | Out-Null
$tmpDir = Join-Path (Get-Location) ".tmp_ort_fetch_$PID"
New-Item -ItemType Directory -Path $tmpDir | Out-Null
Push-Location "lib"

try {
    # 1. Core multi-platform CPU (4 folders)
    $cpu = Get-NuGetExtracted "Microsoft.ML.OnnxRuntime" $ORT_VERSION $tmpDir
    Install-NuGetRuntime $cpu "linux-x64" "linux_amd64_cpu"
    Install-NuGetRuntime $cpu "linux-arm64" "linux_arm64_cpu"
    Install-NuGetRuntime $cpu "osx-arm64" "osx_arm64"
    Install-NuGetRuntime $cpu "win-x64" "windows_amd64_cpu"
    Remove-Item -Recurse -Force $cpu -ErrorAction SilentlyContinue

    # 2 & 3. Linux & Windows x64 GPU CUDA + all 7 NVIDIA CUDA 12 / cuDNN 9 wheels
        $cudaWheels = @(
        @{ Pkg = "nvidia-cuda-runtime-cu12"; Ver = "12.*" },
        @{ Pkg = "nvidia-cublas-cu12";       Ver = "12.*" },
        @{ Pkg = "nvidia-cufft-cu12";        Ver = "11.*" },
        @{ Pkg = "nvidia-curand-cu12";       Ver = "10.*" },
        @{ Pkg = "nvidia-cuda-nvrtc-cu12";   Ver = "12.*" },
        @{ Pkg = "nvidia-nvjitlink-cu12";    Ver = "12.*" },
        @{ Pkg = "nvidia-cudnn-cu12";        Ver = "9.*"  }
    )

    $linGpu = Get-NuGetExtracted "Microsoft.ML.OnnxRuntime.Gpu.Linux" $ORT_VERSION $tmpDir
    Install-NuGetRuntime $linGpu "linux-x64" "linux_amd64_gpu_cuda"
    Remove-Item -Recurse -Force $linGpu -ErrorAction SilentlyContinue
    foreach ($w in $cudaWheels) { Install-PyPiCudaWheel $w.Pkg $w.Ver "linux_amd64_gpu_cuda" $tmpDir "*manylinux*x86_64.whl" }

    $winGpu = Get-NuGetExtracted "Microsoft.ML.OnnxRuntime.Gpu.Windows" $ORT_VERSION $tmpDir
    Install-NuGetRuntime $winGpu "win-x64" "windows_amd64_gpu_cuda"
    Remove-Item -Recurse -Force $winGpu -ErrorAction SilentlyContinue
    foreach ($w in $cudaWheels) { Install-PyPiCudaWheel $w.Pkg $w.Ver "windows_amd64_gpu_cuda" $tmpDir "*win_amd64.whl" }

    # 4. Windows x64 DirectML
    $dml = Get-NuGetExtracted "Microsoft.ML.OnnxRuntime.DirectML" "latest" $tmpDir
    Install-NuGetRuntime $dml "win-x64" "windows_amd64_gpu_dml"
    Remove-Item -Recurse -Force $dml -ErrorAction SilentlyContinue

    $sysDml = Join-Path $env:SystemRoot "System32\DirectML.dll"
    if ($ForceBundleDirectML -or -not ((Test-Path $sysDml) -and ([System.Environment]::OSVersion.Version.Build -ge 22621))) {
        $dmlRt = Get-NuGetExtracted "Microsoft.AI.DirectML" $DML_RUNTIME_VERSION $tmpDir
        Install-NuGetRuntime $dmlRt "win-x64" "windows_amd64_gpu_dml"
        Remove-Item -Recurse -Force $dmlRt -ErrorAction SilentlyContinue
    }

    # 5. Windows & Linux x64 OpenVINO
    $ovWin = Get-NuGetExtracted "Intel.ML.OnnxRuntime.OpenVino" "latest" $tmpDir
    Install-NuGetRuntime $ovWin "win-x64" "windows_amd64_openvino"
    Remove-Item -Recurse -Force $ovWin -ErrorAction SilentlyContinue

    Install-PyPiCudaWheel "onnxruntime-openvino" "1.*" "linux_amd64_openvino" $tmpDir "*manylinux*x86_64.whl"
    $verSo = Get-ChildItem "linux_amd64_openvino" -File -Filter "libonnxruntime.so.*" | Select-Object -First 1
    if ($verSo -and -not (Test-Path "linux_amd64_openvino\libonnxruntime.so")) { Rename-Item $verSo.FullName "libonnxruntime.so" }

    Write-Host "Done! All 9 ONNX Runtime v$ORT_VERSION library folders are ready in lib/."
}
finally {
    Pop-Location
    Remove-Item -Recurse -Force $tmpDir -ErrorAction SilentlyContinue
}
