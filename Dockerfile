ARG REGISTRY_HOST=mcr.microsoft
ARG REGISTRY_TLD=com

# --- Stage 1: Compile the Go binary ---
FROM golang:1.27-bookworm AS go-builder
ENV GOTOOLCHAIN=auto
WORKDIR /src

COPY go.mod go.su[m] ./
RUN if [ -f go.mod ]; then go mod download; fi

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /out/firescrew .

# --- Stage 2: Grab pre-installed PowerShell from Microsoft's registry ---
FROM ${REGISTRY_HOST}.${REGISTRY_TLD}/powershell:7.5-ubuntu-24.04 AS pwsh-source

# --- Stage 3: Final runtime with CUDA, cuDNN, Python 3.12, Bash, PowerShell, FFmpeg, and jq ---
FROM nvidia/cuda:12.8.1-cudnn-runtime-ubuntu24.04
ENV DEBIAN_FRONTEND=noninteractive
WORKDIR /app

# Install runtime dependencies (including tzdata + Vulkan for WebGPU)
RUN apt-get update && apt-get install -y --no-install-recommends \
    python3 \
    python3-pip \
    libicu74 \
    ffmpeg \
    jq \
    curl \
    ca-certificates \
    tzdata \
    sox \
    pulseaudio-utils \
    libasound2-plugins \
    libvulkan1 \
    mesa-vulkan-drivers \
    && ln -s /usr/bin/python3 /usr/local/bin/python \
    && rm -rf /var/lib/apt/lists/*

# Copy PowerShell directly from Stage 2
COPY --from=pwsh-source /opt/microsoft/powershell /opt/microsoft/powershell
RUN ln -s /opt/microsoft/powershell/7/pwsh /usr/local/bin/pwsh

# Install Python packages for YOLO, ONNX, OpenVINO EP, and WebGPU EP
COPY requirements.tx[t] ./
RUN pip3 install --no-cache-dir --break-system-packages \
    ultralytics onnx "onnxruntime>=1.24.0" onnxruntime-ep-openvino onnxruntime-ep-webgpu \
    && if [ -f requirements.txt ]; then pip3 install --no-cache-dir --break-system-packages -r requirements.txt; fi

# Copy the compiled Go binary into PATH and copy all project files/scripts
COPY --from=go-builder /out/firescrew /usr/local/bin/firescrew
COPY . .

# Fix Windows CRLF line endings on shell scripts and make them executable
RUN find /app -name "*.sh" -exec sed -i 's/\r$//' {} + -exec chmod +x {} +

# Create required recording directories (both relative /app/rec/hi and root /rec/hi)
RUN mkdir -p /app/rec/hi /rec/hi

# Launch the Go binary with config.json by default
ENTRYPOINT ["firescrew"]
CMD ["config.json"]
