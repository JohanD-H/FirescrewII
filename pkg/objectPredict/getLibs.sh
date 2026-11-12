#!/usr/bin/env bash
set -euo pipefail

ORT_VERSION="1.30.1"
GH_HOST="https://github.com"
GH_PATH="microsoft/onnxruntime/releases/download"
BASE_URL="${GH_HOST}/${GH_PATH}/v${ORT_VERSION}"

# Helper to download, extract lib/ contents safely via a temp folder, and flatten symlinks
fetch_and_flatten() {
    local archiveName="$1"
    local dstDir="$2"
    local tmpDir

    tmpDir=$(mktemp -d)
    trap 'rm -rf "$tmpDir"' RETURN

    echo "Fetching ${archiveName} -> lib/${dstDir}..."
    rm -rf "${dstDir}"
    mkdir -p "${dstDir}"

    curl -fL -o "${tmpDir}/${archiveName}" "${BASE_URL}/${archiveName}"

    if [[ "${archiveName}" == *.tgz || "${archiveName}" == *.tar.gz ]]; then
        tar -xzf "${tmpDir}/${archiveName}" -C "${tmpDir}"
    elif [[ "${archiveName}" == *.zip ]]; then
        unzip -q "${tmpDir}/${archiveName}" -d "${tmpDir}"
        # If the zip contained a nested .tar archive, unpack it too
        local nestedTar
        nestedTar=$(find "${tmpDir}" -maxdepth 2 -type f -name "*.tar" | head -n 1)
        if [[ -n "${nestedTar}" ]]; then
            tar -xf "${nestedTar}" -C "${tmpDir}"
        fi
    else
        echo "Unsupported archive format: ${archiveName}"
        exit 1
    fi

    # Locate the extracted lib/ directory
    local extractedLibDir
    extractedLibDir=$(find "${tmpDir}" -maxdepth 4 -type d -name "lib" | head -n 1)
    if [[ -z "${extractedLibDir}" ]]; then
        echo "ERROR: Could not find lib/ directory inside ${archiveName}"
        exit 1
    fi

    # Copy only shared library files (skip cmake/ and pkgconfig/ folders)
    find "${extractedLibDir}" -maxdepth 1 \( -type f -o -type l \) \
        \( -name "*.so*" -o -name "*.dylib*" -o -name "*.dll" \) \
        -exec cp -a {} "${dstDir}/" \;

    # Flatten EVERY symlink in dstDir into a real file so Go's //go:embed packs all of them
    (
        cd "${dstDir}"
        find . -maxdepth 1 -type l | while read -r link; do
            target=$(readlink -f "$link")
            rm -f "$link"
            if [[ -f "$target" ]]; then
                cp -a "$target" "$link"
            fi
        done

        # Remove duplicate versioned copies (e.g., libonnxruntime.so.1.15.1) now that libonnxruntime.so is a real file
        rm -f libonnxruntime.so.* libonnxruntime.*.dylib
    )
}

# If lib folder exists and is not empty, give error
if [ -d "lib" ] && [ "$(ls -A lib)" ]; then
    echo "ERROR: lib folder exists and is not empty"
    exit 1
fi

mkdir -p lib
cd lib

fetch_and_flatten "onnxruntime-linux-x64-${ORT_VERSION}.tgz"            "linux_amd64_cpu"
fetch_and_flatten "onnxruntime-linux-x64-gpu_cuda12-${ORT_VERSION}.tgz" "linux_amd64_gpu"
fetch_and_flatten "onnxruntime-linux-aarch64-${ORT_VERSION}.tgz"        "linux_arm64_cpu"
fetch_and_flatten "onnxruntime-osx-arm64-${ORT_VERSION}.tgz"            "osx_arm64"
fetch_and_flatten "onnxruntime-win-x64-${ORT_VERSION}.zip"              "windows_amd64_cpu"

echo "Done! All ONNX Runtime v${ORT_VERSION} libraries are ready in lib/."
