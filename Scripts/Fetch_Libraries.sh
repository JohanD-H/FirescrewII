#!/usr/bin/env bash
set -euo pipefail

FORCE_BUNDLE_DIRECTML=false
for arg in "$@"; do
    case "$arg" in
        --force-bundle-directml|-ForceBundleDirectML)
            FORCE_BUNDLE_DIRECTML=true
            ;;
        *)
            echo "Unknown argument: $arg"
            echo "Usage: $0 [--force-bundle-directml]"
            exit 1
            ;;
    esac
done

ORT_VERSION="1.24.4"
DML_ORT_VERSION="1.23.2" # Last full binary DirectML package on NuGet
OV_EP_VERSION="1.8.1"
DML_RUNTIME_VERSION="1.15.4"

# Build base URLs from components so copy-paste sanitizers cannot rewrite them
PROTO="https"
NUGET_BASE_URL="${PROTO}://api.nuget.org/v3-flatcontainer"
PYPI_JSON_URL="${PROTO}://pypi.org/pypi"

for tool in curl unzip python3; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        echo "ERROR: Required tool '$tool' is not installed."
        exit 1
    fi
done

# If lib folder exists and is not empty, give error
if [ -d "lib" ] && [ "$(ls -A lib)" ]; then
    echo "ERROR: lib folder exists and is not empty"
    exit 1
fi

# Use local disk instead of /tmp (Fedora /tmp is RAM-backed tmpfs and can fill up)
TMP_DIR="$(pwd)/.tmp_ort_fetch_$$"
mkdir -p "$TMP_DIR"
trap 'rm -rf "$TMP_DIR"' EXIT

get_latest_nuget_version() {
    local packageId="$1"
    local lowerId="${packageId,,}"
    local indexUrl="${NUGET_BASE_URL}/${lowerId}/index.json"

    curl -fL -sS "$indexUrl" | python3 -c '
import json, sys
data = json.load(sys.stdin)
stable = [v for v in data.get("versions", []) if "-" not in v]
print(stable[-1] if stable else data["versions"][-1])
'
}

# Download and unpack a NuGet package into TMP_DIR
get_nuget_extracted() {
    local packageId="$1"
    local version="$2"
    if [ "$version" = "latest" ]; then
        version=$(get_latest_nuget_version "$packageId")
    fi
    local lowerId="${packageId,,}"
    local lowerVer="${version,,}"
    local nupkgUrl="${NUGET_BASE_URL}/${lowerId}/${lowerVer}/${lowerId}.${lowerVer}.nupkg"
    local zipPath="${TMP_DIR}/${lowerId}-${lowerVer}.zip"
    local extractDir="${TMP_DIR}/${lowerId}-${lowerVer}"

    echo "Downloading NuGet ${packageId} v${version}..." >&2
    curl -fL -sS -o "$zipPath" "$nupkgUrl"
    mkdir -p "$extractDir"
    unzip -q "$zipPath" -d "$extractDir"
    rm -f "$zipPath"

    echo "$extractDir"
}

install_nuget_runtime() {
    local extractedRoot="$1"
    local rid="$2"
    local dstDir="$3"
    local nativeDir="${extractedRoot}/runtimes/${rid}/native"

    if [ ! -d "$nativeDir" ] && [ "$rid" = "win-x64" ]; then
        for alt in "${extractedRoot}/bin/x64-win" "${extractedRoot}/runtimes/win10-x64/native"; do
            if [ -d "$alt" ]; then
                nativeDir="$alt"
                break
            fi
        done
    fi

    echo "Extracting ${rid} -> lib/${dstDir}..."
    if [ ! -d "$nativeDir" ]; then
        echo "ERROR: Could not find native directory for ${rid} inside extracted package"
        find "$extractedRoot" -maxdepth 4 -type f >&2
        exit 1
    fi

    mkdir -p "$dstDir"

    find "$nativeDir" -maxdepth 1 \( -type f -o -type l \) \
        \( -name "*.dll" -o -name "*.so*" -o -name "*.dylib*" -o -name "plugins.xml" \) \
        ! -name "*_debug.dll" \
        ! -name "*_paddle_*" \
        ! -name "*_pytorch_*" \
        ! -name "*_tensorflow_*" \
        -exec cp -a {} "${dstDir}/" \;

    (
        cd "$dstDir"
        find . -maxdepth 1 -type l | while read -r link; do
            target=$(readlink -f "$link")
            rm -f "$link"
            if [ -f "$target" ]; then
                cp -a "$target" "$link"
            fi
        done

        find . -maxdepth 1 -type f -size -256c | while read -r ptr; do
            targetName=$(tr -d '[:space:]' < "$ptr")
            baseTarget=$(basename "$targetName")
            if [ -n "$baseTarget" ] && [ -f "$baseTarget" ] && [ "$ptr" != "./$baseTarget" ]; then
                rm -f "$ptr"
                cp -a "$baseTarget" "$ptr"
            fi
        done

        rm -f libonnxruntime.so.* libonnxruntime.*.dylib
    )
}

# Download an NVIDIA PyPI manylinux x86_64 wheel and extract its .so* libraries into dstDir
install_pypi_cuda_wheel() {
    local packageName="$1"
    local majorPrefix="$2"
    local dstDir="$3"
    local wheelPlatform="${4:-manylinux}"

    mkdir -p "$dstDir"

    echo "Resolving PyPI wheel for ${packageName} (${majorPrefix}*, ${wheelPlatform})..."
    local jsonFile="${TMP_DIR}/${packageName}.json"
    curl -fL -sS -o "$jsonFile" "${PYPI_JSON_URL}/${packageName}/json"

    local resolved
    resolved=$(python3 - "$jsonFile" "$majorPrefix" "$wheelPlatform" <<'PY'
import json, re, sys

_, json_path, prefix, plat = sys.argv
with open(json_path, "r", encoding="utf-8") as f:
    data = json.load(f)

clean_re = re.compile(r"^\d+(\.\d+)+$")
candidates = []
for ver, files in data.get("releases", {}).items():
    if not ver.startswith(prefix) or not clean_re.match(ver):
        continue
    wheel_url = None
    for item in files:
        fn = item.get("filename", "")
        if item.get("packagetype") == "bdist_wheel" and plat in fn and fn.endswith("64.whl"):
            wheel_url = item.get("url")
            break
    if wheel_url:
        candidates.append((tuple(int(p) for p in ver.split(".")), ver, wheel_url))

if not candidates:
    sys.exit(1)

candidates.sort(key=lambda x: x)
_, best_ver, best_url = candidates[-1]
print(f"{best_ver}|{best_url}")
PY
)
    rm -f "$jsonFile"

    if [ -z "$resolved" ]; then
        echo "ERROR: Could not find matching ${wheelPlatform} wheel (${majorPrefix}*) for ${packageName}"
        exit 1
    fi

    local matchedVer="${resolved%%|*}"
    local wheelUrl="${resolved#*|}"
    local zipPath="${TMP_DIR}/${packageName}-${matchedVer}-${wheelPlatform}.whl"
    local extractDir="${TMP_DIR}/${packageName}-${matchedVer}-${wheelPlatform}"

    echo "Downloading ${packageName} v${matchedVer} (${wheelPlatform}) -> lib/${dstDir}..."
    curl -fL -sS -o "$zipPath" "$wheelUrl"
    mkdir -p "$extractDir"
    unzip -q "$zipPath" -d "$extractDir"
    rm -f "$zipPath"

    local count=0
    while IFS= read -r -d '' libFile; do
        cp -L "$libFile" "${dstDir}/"
        count=$((count + 1))
    done < <(find "$extractDir" \( -type f -o -type l \) \( -name "*.so*" -o -name "*.dll" -o -name "plugins.xml" \) -print0)

    rm -rf "$extractDir"

    if [ "$count" -eq 0 ]; then
        echo "ERROR: No library files found inside ${packageName} ${matchedVer}"
        exit 1
    fi
    echo "  Copied ${count} library file(s) from ${packageName}."
}


mkdir -p lib
cd lib

# 1. Core multi-platform CPU package (4 folders)
ORT_CPU_ROOT=$(get_nuget_extracted "Microsoft.ML.OnnxRuntime" "$ORT_VERSION")
install_nuget_runtime "$ORT_CPU_ROOT" "linux-x64"   "linux_amd64_cpu"
install_nuget_runtime "$ORT_CPU_ROOT" "linux-arm64" "linux_arm64_cpu"
install_nuget_runtime "$ORT_CPU_ROOT" "osx-arm64"   "osx_arm64"
install_nuget_runtime "$ORT_CPU_ROOT" "win-x64"     "windows_amd64_cpu"
rm -rf "$ORT_CPU_ROOT"

# 2. Linux x64 GPU CUDA (1 folder: ORT CUDA 12 + all 7 NVIDIA CUDA 12 & cuDNN 9 wheels)
ORT_LINUX_GPU_ROOT=$(get_nuget_extracted "Microsoft.ML.OnnxRuntime.Gpu.Linux" "$ORT_VERSION")
install_nuget_runtime "$ORT_LINUX_GPU_ROOT" "linux-x64" "linux_amd64_gpu_cuda"
rm -rf "$ORT_LINUX_GPU_ROOT"

install_pypi_cuda_wheel "nvidia-cuda-runtime-cu12" "12." "linux_amd64_gpu_cuda"
install_pypi_cuda_wheel "nvidia-cublas-cu12"       "12." "linux_amd64_gpu_cuda"
install_pypi_cuda_wheel "nvidia-cufft-cu12"        "11." "linux_amd64_gpu_cuda"
install_pypi_cuda_wheel "nvidia-curand-cu12"       "10." "linux_amd64_gpu_cuda"
install_pypi_cuda_wheel "nvidia-cuda-nvrtc-cu12"   "12." "linux_amd64_gpu_cuda"
install_pypi_cuda_wheel "nvidia-nvjitlink-cu12"    "12." "linux_amd64_gpu_cuda"
install_pypi_cuda_wheel "nvidia-cudnn-cu12"        "9."  "linux_amd64_gpu_cuda"

# 3. Windows x64 GPU CUDA (1 folder: ORT CUDA 12 + all 7 NVIDIA CUDA 12 & cuDNN 9 win_amd64 wheels)
ORT_WIN_GPU_ROOT=$(get_nuget_extracted "Microsoft.ML.OnnxRuntime.Gpu.Windows" "$ORT_VERSION")
install_nuget_runtime "$ORT_WIN_GPU_ROOT" "win-x64" "windows_amd64_gpu_cuda"
rm -rf "$ORT_WIN_GPU_ROOT"

install_pypi_cuda_wheel "nvidia-cuda-runtime-cu12" "12." "windows_amd64_gpu_cuda" "win_amd64"
install_pypi_cuda_wheel "nvidia-cublas-cu12"       "12." "windows_amd64_gpu_cuda" "win_amd64"
install_pypi_cuda_wheel "nvidia-cufft-cu12"        "11." "windows_amd64_gpu_cuda" "win_amd64"
install_pypi_cuda_wheel "nvidia-curand-cu12"       "10." "windows_amd64_gpu_cuda" "win_amd64"
install_pypi_cuda_wheel "nvidia-cuda-nvrtc-cu12"   "12." "windows_amd64_gpu_cuda" "win_amd64"
install_pypi_cuda_wheel "nvidia-nvjitlink-cu12"    "12." "windows_amd64_gpu_cuda" "win_amd64"
install_pypi_cuda_wheel "nvidia-cudnn-cu12"        "9."  "windows_amd64_gpu_cuda" "win_amd64"

# 4. Windows x64 DirectML (1 folder)
ORT_DML_ROOT=$(get_nuget_extracted "Microsoft.ML.OnnxRuntime.DirectML" "latest")
install_nuget_runtime "$ORT_DML_ROOT" "win-x64" "windows_amd64_gpu_dml"
rm -rf "$ORT_DML_ROOT"

if [ "$FORCE_BUNDLE_DIRECTML" = true ] || [ "$(uname -s)" != "MINGW"* ]; then
    echo "Bundling redistributable DirectML.dll into windows_amd64_gpu_dml..."
    DML_RUNTIME_ROOT=$(get_nuget_extracted "Microsoft.AI.DirectML" "latest")
    install_nuget_runtime "$DML_RUNTIME_ROOT" "win-x64" "windows_amd64_gpu_dml"
    rm -rf "$DML_RUNTIME_ROOT"
fi

# 5a. Windows x64 OpenVINO (from NuGet Intel.ML.OnnxRuntime.OpenVino - Windows-only package)
ORT_OV_WIN_ROOT=$(get_nuget_extracted "Intel.ML.OnnxRuntime.OpenVino" "latest")
install_nuget_runtime "$ORT_OV_WIN_ROOT" "win-x64" "windows_amd64_openvino"
rm -rf "$ORT_OV_WIN_ROOT"

# 5b. Linux x64 OpenVINO (from PyPI onnxruntime-openvino manylinux wheel)
install_pypi_cuda_wheel "onnxruntime-openvino" "1." "linux_amd64_openvino"
# Rename versioned libonnxruntime.so.* to libonnxruntime.so and copy plugins.xml if present
(
    cd linux_amd64_openvino
    verSo=$(ls -1 libonnxruntime.so.* 2>/dev/null | head -n 1)
    if [ -n "$verSo" ] && [ ! -f "libonnxruntime.so" ]; then
        mv "$verSo" "libonnxruntime.so"
    fi
)

echo "Done! All 9 ONNX Runtime v${ORT_VERSION} library folders are ready in lib/."
