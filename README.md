![logo](media/logo.svg)

# Firescrew

<div align="center">

[![](https://img.shields.io/static/v1?label=&message=Quick%20Start%20Demo&color=green)](#quick-start-demo)
[![Docs](https://img.shields.io/badge/Docs-View-blue)](https://github.com/JohanD-H/firescrew-main.git/doc/index.html)


<svg width="680" height="150" viewBox="0 0 680 150" xmlns="http://w3.org">
  <defs>
    <linearGradient id="bgGrad" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#0f172a"/>
      <stop offset="100%" stop-color="#1e293b"/>
    </linearGradient>
    <linearGradient id="flameGrad" x1="0%" y1="100%" x2="100%" y2="0%">
      <stop offset="0%" stop-color="#ea580c"/>
      <stop offset="55%" stop-color="#f97316"/>
      <stop offset="100%" stop-color="#facc15"/>
    </linearGradient>
    <linearGradient id="lensGrad" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#38bdf8"/>
      <stop offset="100%" stop-color="#0284c7"/>
    </linearGradient>
  </defs>
  <rect width="680" height="150" rx="16" fill="url(#bgGrad)" stroke="#334155" stroke-width="2"/>
  <circle cx="82" cy="75" r="44" fill="#0b1120" stroke="url(#flameGrad)" stroke-width="4"/>
  <path d="M82 39 C96 55, 106 66, 102 84 C99 97, 89 106, 82 108 C75 106, 65 97, 62 84 C58 66, 68 55, 82 39 Z" fill="url(#flameGrad)"/>
  <circle cx="82" cy="79" r="13" fill="#0f172a" stroke="url(#lensGrad)" stroke-width="3"/>
  <circle cx="82" cy="79" r="5" fill="#38bdf8"/>
  <text x="152" y="72" font-family="system-ui, -apple-system, Segoe UI, Roboto, sans-serif" font-size="44" font-weight="800" letter-spacing="2" fill="#f8fafc">FIRESCREW</text>
  <text x="154" y="102" font-family="system-ui, -apple-system, Segoe UI, Roboto, sans-serif" font-size="15" font-weight="500" letter-spacing="0.8" fill="#94a3b8">High-Speed Go NVR &amp; Multi-Backend ONNX AI Object Detection</text>
  <text x="183" y="128" text-anchor="middle" font-family="monospace" font-size="11" font-weight="bold" fill="#fdba74">CUDA 12</text>
  <text x="257" y="128" text-anchor="middle" font-family="monospace" font-size="11" font-weight="bold" fill="#7dd3fc">DirectML</text>
  <text x="340" y="128" text-anchor="middle" font-family="monospace" font-size="11" font-weight="bold" fill="#7dd3fc">OpenVINO</text>
  <text x="418" y="128" text-anchor="middle" font-family="monospace" font-size="11" font-weight="bold" fill="#d8b4fe">WebGPU</text>
  <text x="490" y="128" text-anchor="middle" font-family="monospace" font-size="11" font-weight="bold" fill="#86efac">CoreML</text>
  <text x="577" y="128" text-anchor="middle" font-family="monospace" font-size="11" font-weight="bold" fill="#fde047">YOLOv8/11/26</text>
</svg>

**Lightweight, cross-platform RTSP network video recorder (NVR) and real-time AI object detector written in Go.**

</div>

---

## Overview

**Firescrew** monitors dual-stream RTSP cameras (or local video files), filters out static background scenery using fast pixel-delta motion gating and polygon/box ignore zones, and runs real-time **YOLOv8, YOLO11, or YOLO26** object detection on active frames.

When a configured target object (`person`, `car`, `truck`, `dog`, etc.) enters or moves within the scene, Firescrew:
* Captures a **high-resolution prebuffered video clip** (`.ts` with optional zero-CPU `.mp4` remuxing)
* Saves annotated **high-resolution snapshots** and builds animated event GIFs
* Serves a built-in **WebUI** and live **MJPEG debug stream**
* Dispatches real-time JSON events to **MQTT**, **Webhooks (Home Assistant)**, **Slack**, **Pushover**, or custom **PowerShell / Bash scripts**

---

## Key Features

* **Dual-Stream Architecture:** Runs lightweight motion & AI inference on your camera's sub-stream (`deviceUrl`) while continuously prebuffering and recording full-resolution video from your main stream (`hiResDeviceUrl`).
* **Zero-Bloat Dynamic Runtime Loading:** Both ONNX models and ONNX Runtime native libraries are loaded dynamically from disk (`./models` and `./lib`)—keeping the compiled `firescrew` binary small and letting you switch hardware accelerators without recompiling.
* **Self-Contained Cross-Platform Library Fetchers:** Included `Fetch_Libraries.sh` (Linux/macOS) and `Fetch_Libraries.ps1` (Windows) scripts automatically download and assemble all 9 platform/accelerator runtime directories—including **self-contained CUDA 12 + cuDNN 9** libraries so end users only need an NVIDIA GPU driver installed.
* **Flexible Inference Modes:**
  * **Native Go ONNX Runtime (`onnxModel` set):** Zero-overhead in-process inference supporting **CPU**, **CUDA**, **DirectML**, **OpenVINO**, and **CoreML**.
  * **Embedded or Remote Python Detector (`embeddedObjectScript` / `networkObjectDetectServer`):** Supports **WebGPU** (`onnxruntime-ep-webgpu`), Coral EdgeTPU, or offloading AI inference over TCP to a dedicated GPU server on your LAN.
* **Smart False-Positive Suppression:**
  * **Ignore Zones (`ignoreAreasClasses`):** Class-specific or global bounding boxes with live visual overlay (`streamDrawIgnoredAreas`).
  * **Stationary Object Memory:** Remembers parked vehicles and stationary objects (`objectCenterMovementThreshold` / `objectAreaThreshold`) so swaying trees or shadows do not trigger repeated alerts.
  * **Glitch / IR Cut Filter Protection:** Automatically skips corrupted frames or day/night IR transitions where >45% of pixels change simultaneously.
* **Automated Storage Retention & Telemetry:** Built-in cross-platform scheduler (`purge`) automatically removes expired recordings (`clip_*`, `meta_*`, `snap_*`) on a configurable daily/weekly/monthly/yearly schedule—or hands off cleanup to custom PowerShell/Bash routines—while periodic statistics can be exported to external scripts (`statisticsScript`) for CSV or database logging.

---

## Quick Start

### 1. Prerequisites
* **Go 1.22+** (to build from source)
* **FFmpeg & FFprobe** installed and available in your system `PATH`
* *(Optional, only for WebGPU / Python script mode)* **Python 3.10–3.13** with `ultralytics`, `onnx`, `onnxruntime`, and `onnxruntime-ep-webgpu`

### 2. Fetch ONNX Runtime Libraries (`./lib`)
Run the library fetcher for your operating system from the repository root. This creates the `./lib` directory with all supported CPU and GPU execution providers:

* **Linux / macOS:**
  ```bash
  chmod +x Fetch_Libraries.sh
  ./Fetch_Libraries.sh
  ```
* **Windows (PowerShell):**
  ```powershell
  .\Fetch_Libraries.ps1
  ```
  *(Pass `-ForceBundleDirectML` on Windows if packaging a portable release for older Windows 10 systems that lack inbox `DirectML.dll`.)*

### 3. Build Firescrew
```bash
go build -o firescrew .
```

### 4. Generate a Config & Run
```bash
# Generate a starter configuration file
./firescrew -t > config.json

# Edit config.json with your camera RTSP URLs, model, and preferred accelerator, then run:
./firescrew config.json
```

---

## Hardware Acceleration Backends

Firescrew dynamically loads the matching runtime library from `onnxLibDir` (`./lib`) based on your OS, architecture, and `motion` flags in `config.json`:

| Backend | OS / Arch | `lib/` Subdirectory | `config.json` Setting | Notes |
| :--- | :--- | :--- | :--- | :--- |
| **CUDA 12** | Linux x64 / Win x64 | `linux_amd64_gpu_cuda`<br>`windows_amd64_gpu_cuda` | `"onnxEnableCuda": true`<br>`"onnxGPUDeviceID": 0` | Bundled CUDA 12 + cuDNN 9; requires NVIDIA GPU driver only |
| **DirectML** | Windows x64 | `windows_amd64_gpu_dml` | `"onnxEnableDirectML": true`<br>`"onnxGPUDeviceID": 0` | Works on NVIDIA, AMD, and Intel DX12 GPUs |
| **OpenVINO** | Linux x64 / Win x64 | `linux_amd64_openvino`<br>`windows_amd64_openvino` | `"onnxEnableOpenVINO": true`<br>`"onnxGPUDeviceID": -1` | `-1` = `AUTO:GPU,CPU`, `0` = `GPU.0`, `-2` = `CPU` |
| **CoreML** | macOS ARM64 | `osx_arm64` | `"onnxEnableCoreMl": true` | Apple Silicon M1/M2/M3/M4 acceleration |
| **WebGPU** | Linux / Windows | *(Python Plugin EP)* | `"onnxModel": ""`<br>`"EmbeddedObjectScript": "./assets/objectDetectServerYolo.py"`<br>`"onnxEnableWebGPU": true` | Cross-vendor Vulkan/DX12 acceleration via `onnxruntime-ep-webgpu` |
| **CPU** | Linux x64/ARM64,<br>Win x64, macOS | `linux_amd64_cpu`<br>`linux_arm64_cpu`<br>`windows_amd64_cpu`<br>`osx_arm64` | All `onnxEnable*` flags `false` | Default fallback; runs on any hardware |

---

## Performance Benchmarks

Full 50-iteration latency benchmarks (`640x640` input) across **YOLOv8**, **YOLO11**, and **YOLO26** (`n`, `s`, `m`, `l`, `x`) are available in [benchmark.md](benchmark.md).

### Summary Highlights (`yolo26n` / `yolo26s` Average Inference Latency)

| Hardware Platform | CPU | OpenVINO (iGPU) | WebGPU | CUDA | DirectML |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Intel Core i7-1185G7 + Iris Xe + NVIDIA T500** *(Win 11)* | 44.2 / 98.8 ms | 30.6 / 56.0 ms | 20.0 / 45.0 ms | 21.2 / 35.8 ms | **19.5 / 31.7 ms** |
| **AMD FX-9800P + Radeon R7 APU** *(Win 11)* | 261.6 / 738.8 ms | — | **97.3** / 216.1 ms | — | 107.4 / **181.7 ms** |
| **Intel Celeron B820 @ 1.70 GHz** *(Ubuntu 26.04, no AVX2)* | **630.3 / 1,990.5 ms** | — | 5,930 / 15,939 ms *(llvmpipe)* | — | — |

### Tuning Recommendations
* **10–15 FPS Camera Sub-Streams (`66–100 ms` budget):** Use **`yolo26s.onnx`** on CUDA, DirectML, OpenVINO, or WebGPU (`31–56 ms` average).
* **CPU-Only & Older Integrated GPUs:** Use **`yolo26n.onnx`** (`44 ms` on modern CPUs, `97 ms` on older AMD APUs) and adjust `loStreamFrameDivisor` (`2`–`5`) or `everyNthFrame` (`2`–`5`) to match your CPU budget.
* **Legacy Pre-Vulkan Hardware:** Keep `"onnxEnableWebGPU": false` so Firescrew uses native CPU execution rather than software Vulkan (`llvmpipe`).

---
## Configuration Reference (`template.json`)

| Section | Key | Description |
| :--- | :--- | :--- |
| **Camera** | `cameraName` | Identifier included in all event payloads, logs, and metadata files. |
| | `deviceUrl` | Low-resolution RTSP stream URL (or local video file path) for motion & AI detection. |
| | `hiResDeviceUrl` | High-resolution RTSP stream URL for prebuffered event recording. |
| | `loStreamParamBypass` / `hiStreamParamBypass` | Manual `{"width", "height", "fps"}` override if `ffprobe` cannot detect stream parameters. |
| **Video & UI** | `video.hiResPath` | Directory where `.ts`/`.mp4` recordings, `.jpg` snapshots, and `meta_*.json` files are saved. |
| | `video.recodeTsToMp4` / `onlyRemuxMp4` | Converts `.ts` clips to browser-compatible `.mp4` after each event (`onlyRemuxMp4: true` copies video without re-encoding). |
| | `video.loStreamFrameDivisor` | Decodes every *N*th frame from the low-res stream (`2` = half frame rate, cutting FFmpeg + motion CPU in half). |
| | `video.enableWebUI` / `webUIAddr` / `webUIDir` | Built-in web dashboard for browsing recorded events and clips (default `:8080`). |
| | `enableOutputStream` / `outputStreamAddr` | Live annotated MJPEG stream showing bounding boxes and ignore zones (default `:8040`). |
| **Motion & AI** | `motion.onnxModel` / `onnxModelsDir` | Model filename (`yolo26s`, `yolo11n_640`, `yolov8s`) and directory (`./Models/models.v26`). |
| | `motion.onnxLibDir` | Path to the fetched ONNX Runtime libraries (`./lib`). |
| | `motion.lookForClasses` | COCO class names to trigger events on (e.g., `["car", "truck", "person", "dog"]`). |
| | `motion.confidenceMinThreshold` | Minimum detection confidence (`0.55`–`0.75` recommended). |
| | `motion.prebufferSeconds` / `eventGap` | Seconds of video kept before motion starts (`5`) and quiet seconds before ending an event (`15`). |
| | `ignoreAreasClasses` | List of `{"class": [...], "name": "...", "coordinates": "Top,Bottom,Left,Right"}` exclusion boxes. |
| **Events** | `events.webhookUrl` | HTTP POST endpoint (e.g., Home Assistant webhook) receiving JSON event payloads. |
| | `events.scriptPath` | Local script receiving JSON on `stdin` (`.xx` auto-resolves to `.ps1` on Windows and `.sh` on Linux/macOS). |
| | `events.mqtt` / `events.slack` | Optional MQTT broker (`host`, `port`, `user`, `password`, `topic`) and Slack webhook integration. |
| | `notifications` | Optional Pushover alerts (`enablePushoverAlerts`, `pushoverAppToken`, `pushoverUserKey`) with snapshot/GIF attachments. |
| **Telemetry & Purge** | `printDebug` | Minimum log level to display: `error`, `warning`, `event`, `notice`, `info`, or `debug` (default: `error`). |
| | `statisticsInterval` | Interval in minutes for console statistics summaries and `inferencing_avg` telemetry events (default: `1`). |
| | `statisticsScript` | Optional external script receiving periodic JSON metrics on `stdin` for CSV/database logging (`.xx` auto-resolves to `.ps1`/`.sh`). |
| | `purge.isActive` | Enables or disables the scheduled storage cleanup worker (default: `true`). |
| | `purge.repeatEvery` / `purgeDay` | Schedule cadence (`day`, `week`, `month`, `year`; default: `week`) and weekday (`sunday`–`saturday`; default: `sunday`). |
| | `purge.repeatTime` | 24-hour local time (`HH:MM`) to trigger cleanup (default: `00:15`). |
| | `purge.retentionDays` | Number of days to keep recordings before deletion (default: `7`). |
| | `purge.targetFolder` | Directory to purge (defaults to `video.hiResPath`). |
| | `purge.purgeRoutine` | Optional external `.ps1`/`.sh` script to handle cleanup instead of Go's built-in purge (supports `[PURGED_COUNT] <N>` stdout reporting). |

---

## CLI Flags

```text
Usage: firescrew [configfile]
  -t, --template, t          Prints the template config to stdout
  -h, --help, h              Prints this help message
  -s, --serve, s             Starts the standalone WebUI server: firescrew -s [path] [addr] [optional: configfile]
  -v, --version, v           Prints the version
  -update, --update, update  Updates firescrew to the latest version
```

---

## License

See [LICENSE](LICENSE) for details.

Usage: firescrew [configfile]
  -t, --template, t          Prints the template config to stdout
  -h, --help, h              Prints this help message
  -s, --serve, s             Starts the standalone WebUI server: firescrew -s [path] [addr] [optional: configfile]
  -v, --version, v           Prints the version
  -update, --update, update  Updates firescrew to the latest version