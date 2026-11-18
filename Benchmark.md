# Firescrew ONNX Inference Benchmarks

This document compares object detection inference latency across **CPU**, **OpenVINO (Intel iGPU)**, **CUDA (NVIDIA GPU)**, and **DirectML (Windows DX12)** using native Go ONNX Runtime sessions across **YOLOv8**, **YOLO11**, and **YOLO26** model sizes (`n`, `s`, `m`, `l`, `x`).

---

## Test Environment

* **CPU:** 11th Gen Intel® Core™ i7-1185G7 (4 cores / 8 threads)
* **RAM:** 16.0 GB
* **Integrated GPU:** Intel® Iris® Xe Graphics (tested via OpenVINO `AUTO:GPU,CPU`, `FP32` precision with `ov_cache`)
* **Discrete GPU:** NVIDIA T500 (4 GB VRAM, connected over Thunderbolt port replicator; tested via CUDA 12 / cuDNN 9 and DirectML)
* **OS:** Windows 11 (x64) Pro 26H2 (OS build: 26300.9974)
* **Methodology:** Each model runs in an isolated process with **1 warm-up pass** followed by **50 timed inference iterations** (`640x640` input resolution). All numbers below are in milliseconds (**ms**; lower is better).

---

## Summary Results (50-Run Average Latency)

| Model Family | Size | CPU (`Avg`) | OpenVINO Iris Xe (`Avg`) | CUDA T500 (`Avg`) | DirectML T500 (`Avg`) |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **YOLOv8** | `n` | 62.10 ms | 28.23 ms | 28.49 ms | **20.26 ms** |
| | `s` | 119.10 ms | 54.31 ms | 49.75 ms | **31.61 ms** |
| | `m` | 398.95 ms | 95.84 ms | 93.83 ms | **60.30 ms** |
| | `l` | 571.22 ms | 179.09 ms | 159.67 ms | **100.68 ms** |
| | `x` | 932.66 ms | 341.84 ms | 238.37 ms | **153.90 ms** |
| **YOLO11** | `n` | 55.18 ms | 23.99 ms | 22.61 ms | **21.05 ms** |
| | `s` | 107.88 ms | 41.38 ms | 36.20 ms | **32.07 ms** |
| | `m` | 270.64 ms | 111.63 ms | 71.24 ms | **60.63 ms** |
| | `l` | 420.40 ms | 134.97 ms | 122.05 ms | **74.71 ms** |
| | `x` | 730.61 ms | 326.19 ms | 155.62 ms | **135.53 ms** |
| **YOLO26** | `n` | 44.20 ms | 30.57 ms | 21.21 ms | **19.45 ms** |
| | `s` | 98.76 ms | 56.00 ms | 35.84 ms | **31.73 ms** |
| | `m` | 270.16 ms | 143.50 ms | 82.52 ms | **59.83 ms** |
| | `l` | 305.69 ms | 178.84 ms | 120.18 ms | **73.00 ms** |
| | `x` | 644.26 ms | 416.89 ms | 153.84 ms | **134.68 ms** |

---

## Detailed Breakdown (`Avg` / `Min` / `P90` in ms)

### YOLOv8 (`models.v8`)

| Model | CPU (`Avg` / `Min` / `P90`) | OpenVINO (`Avg` / `Min` / `P90`) | CUDA (`Avg` / `Min` / `P90`) | DirectML (`Avg` / `Min` / `P90`) |
| :--- | :---: | :---: | :---: | :---: |
| `yolov8n.onnx` | 62.10 / 44.57 / 69.20 | 28.23 / 25.98 / 30.14 | 28.49 / 27.87 / 29.14 | **20.26 / 19.58 / 20.76** |
| `yolov8s.onnx` | 119.10 / 102.25 / 133.20 | 54.31 / 42.81 / 58.54 | 49.75 / 48.90 / 50.23 | **31.61 / 29.43 / 32.93** |
| `yolov8m.onnx` | 398.95 / 262.31 / 425.24 | 95.84 / 86.37 / 117.30 | 93.83 / 92.55 / 94.50 | **60.30 / 57.50 / 61.75** |
| `yolov8l.onnx` | 571.22 / 403.76 / 795.85 | 179.09 / 173.42 / 183.96 | 159.67 / 157.75 / 160.74 | **100.68 / 96.72 / 102.35** |
| `yolov8x.onnx` | 932.66 / 783.62 / 1241.98 | 341.84 / 304.47 / 365.76 | 238.37 / 236.28 / 239.37 | **153.90 / 151.38 / 155.88** |

### YOLO11 (`models.v11`)

| Model | CPU (`Avg` / `Min` / `P90`) | OpenVINO (`Avg` / `Min` / `P90`) | CUDA (`Avg` / `Min` / `P90`) | DirectML (`Avg` / `Min` / `P90`) |
| :--- | :---: | :---: | :---: | :---: |
| `yolo11n_640.onnx` | 55.18 / 41.36 / 63.17 | 23.99 / 22.04 / 25.10 | 22.61 / 21.83 / 23.29 | **21.05 / 19.91 / 21.86** |
| `yolo11s_640.onnx` | 107.88 / 93.31 / 127.81 | 41.38 / 39.16 / 42.70 | 36.20 / 34.96 / 36.95 | **32.07 / 29.82 / 33.19** |
| `yolo11m_640.onnx` | 270.64 / 254.10 / 288.81 | 111.63 / 105.05 / 116.17 | 71.24 / 69.44 / 71.36 | **60.63 / 56.95 / 61.94** |
| `yolo11l_640.onnx` | 420.40 / 326.11 / 443.61 | 134.97 / 129.47 / 138.95 | 122.05 / 121.04 / 123.04 | **74.71 / 72.22 / 76.29** |
| `yolo11x_640.onnx` | 730.61 / 644.99 / 886.47 | 326.19 / 302.63 / 353.26 | 155.62 / 154.02 / 156.83 | **135.53 / 131.72 / 137.35** |

### YOLO26 (`models.v26`)

| Model | CPU (`Avg` / `Min` / `P90`) | OpenVINO (`Avg` / `Min` / `P90`) | CUDA (`Avg` / `Min` / `P90`) | DirectML (`Avg` / `Min` / `P90`) |
| :--- | :---: | :---: | :---: | :---: |
| `yolo26n.onnx` | 44.20 / 33.09 / 50.22 | 30.57 / 28.76 / 31.64 | 21.21 / 20.01 / 21.89 | **19.45 / 18.41 / 20.16** |
| `yolo26s.onnx` | 98.76 / 83.22 / 118.64 | 56.00 / 51.39 / 60.79 | 35.84 / 34.75 / 36.43 | **31.73 / 29.75 / 33.13** |
| `yolo26m.onnx` | 270.16 / 236.94 / 306.81 | 143.50 / 137.78 / 149.93 | 82.52 / 67.54 / 96.88 | **59.83 / 56.14 / 61.77** |
| `yolo26l.onnx` | 305.69 / 248.80 / 351.61 | 178.84 / 172.58 / 184.70 | 120.18 / 118.61 / 121.15 | **73.00 / 69.84 / 74.71** |
| `yolo26x.onnx` | 644.26 / 616.54 / 659.40 | 416.89 / 407.10 / 423.42 | 153.84 / 151.14 / 155.03 | **134.68 / 131.45 / 136.16** |

---

## Key Takeaways & Recommendations

1. **Best Model Size for Live NVR Streams (`n` vs `s` vs `m+`):**
   * Most IP camera sub-streams run at **10–15 FPS** (`66–100 ms` frame budget) at `640x480` or `640x360`.
   * **`s` models (`yolo26s`, `yolo11s`, `yolov8s`)** offer the best balance of detection accuracy and real-time throughput (**31–56 ms** on GPU/iGPU), comfortably keeping up with live motion without dropping frames.
   * **`n` models (`yolo26n`, `yolo11n`)** are ideal for **CPU-only systems** (`44–55 ms`) or high-camera-count setups.
2. **OpenVINO on Integrated Intel Graphics (`AUTO:GPU,CPU`):**
   * Delivers a **2x–4x speedup over CPU** on built-in Iris Xe / UHD graphics with ~14% iGPU load and minimal power draw—ideal for 24/7 Intel mini-PCs/NUCs on Windows or Linux without requiring a discrete GPU.
   * Enable `"onnxEnableOpenVINO": true` with `"onnxGPUDeviceId": -1` (prioritizes Intel GPU and falls back to CPU automatically).
3. **DirectML vs. CUDA on Windows:**
   * DirectML provides zero-dependency GPU acceleration across NVIDIA, AMD, and Intel GPUs on Windows and edged out CUDA in this test due to lower PCIe-over-Thunderbolt synchronization overhead.
   * Direct-slot PCIe desktop NVIDIA GPUs will typically see even lower CUDA latencies than the Thunderbolt-attached T500 tested here.
