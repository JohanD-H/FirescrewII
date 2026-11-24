# Firescrew ONNX Inference Benchmarks

This document compares object detection inference latency across **CPU**, **OpenVINO (Intel iGPU)**, **WebGPU (Dawn DX12/Vulkan)**, **CUDA (NVIDIA GPU)**, and **DirectML (Windows DX12)** across **YOLOv8**, **YOLO11**, and **YOLO26** model sizes (`n`, `s`, `m`, `l`, `x`).

---

## Methodology

* Each model runs in an isolated process with **1 warm-up pass** followed by **50 timed inference iterations** (`640x640` input resolution).
* All numbers below are in milliseconds (**ms**; lower is better).

---

## Benchmark 1: Modern Intel Laptop + Thunderbolt eGPU (Windows 11 Pro 26H2)

### Test Environment

* **CPU:** 11th Gen Intel® Core™ i7-1185G7 @ 3.00 GHz (4 cores / 8 threads)
* **RAM:** 16.0 GB
* **Integrated GPU:** Intel® Iris® Xe Graphics (tested via OpenVINO `AUTO:GPU,CPU`, `FP32` precision with `ov_cache`)
* **Discrete GPU:** NVIDIA T500 (4 GB VRAM, connected over Thunderbolt port replicator; tested via DirectML, CUDA 12 / cuDNN 9, and WebGPU `deviceId: 1`)
* **OS:** Windows 11 Pro 26H2 (Build 26300.9974, x64)

### Summary Results (50-Run Average Latency)

| Model Family | Size | CPU (`Avg`) | OpenVINO Iris Xe (`Avg`) | WebGPU T500 (`Avg`) | CUDA T500 (`Avg`) | DirectML T500 (`Avg`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **YOLOv8** | `n` | 62.10 ms | 28.23 ms | 22.59 ms | 28.49 ms | **20.26 ms** |
| | `s` | 119.10 ms | 54.31 ms | 49.20 ms | 49.75 ms | **31.61 ms** |
| | `m` | 398.95 ms | 95.84 ms | 119.42 ms | 93.83 ms | **60.30 ms** |
| | `l` | 571.22 ms | 179.09 ms | 223.49 ms | 159.67 ms | **100.68 ms** |
| | `x` | 932.66 ms | 341.84 ms | 356.85 ms | 238.37 ms | **153.90 ms** |
| **YOLO11** | `n` | 55.18 ms | 23.99 ms | **20.42 ms** | 22.61 ms | 21.05 ms |
| | `s` | 107.88 ms | 41.38 ms | 43.54 ms | 36.20 ms | **32.07 ms** |
| | `m` | 270.64 ms | 111.63 ms | 109.77 ms | 71.24 ms | **60.63 ms** |
| | `l` | 420.40 ms | 134.97 ms | 137.86 ms | 122.05 ms | **74.71 ms** |
| | `x` | 730.61 ms | 326.19 ms | 287.66 ms | 155.62 ms | **135.53 ms** |
| **YOLO26** | `n` | 44.20 ms | 30.57 ms | 20.03 ms | 21.21 ms | **19.45 ms** |
| | `s` | 98.76 ms | 56.00 ms | 44.96 ms | 35.84 ms | **31.73 ms** |
| | `m` | 270.16 ms | 143.50 ms | 110.94 ms | 82.52 ms | **59.83 ms** |
| | `l` | 305.69 ms | 178.84 ms | 137.48 ms | 120.18 ms | **73.00 ms** |
| | `x` | 644.26 ms | 416.89 ms | 286.72 ms | 153.84 ms | **134.68 ms** |

### Detailed Breakdown (`Avg` / `Min` / `P90` in ms)

#### YOLOv8 (`models.v8`)

| Model | CPU (`Avg` / `Min` / `P90`) | OpenVINO (`Avg` / `Min` / `P90`) | WebGPU (`Avg` / `Min` / `P90`) | CUDA (`Avg` / `Min` / `P90`) | DirectML (`Avg` / `Min` / `P90`) |
| :--- | :---: | :---: | :---: | :---: | :---: |
| `yolov8n.onnx` | 62.10 / 44.57 / 69.20 | 28.23 / 25.98 / 30.14 | 22.59 / 20.62 / 27.27 | 28.49 / 27.87 / 29.14 | **20.26 / 19.58 / 20.76** |
| `yolov8s.onnx` | 119.10 / 102.25 / 133.20 | 54.31 / 42.81 / 58.54 | 49.20 / 47.19 / 48.73 | 49.75 / 48.90 / 50.23 | **31.61 / 29.43 / 32.93** |
| `yolov8m.onnx` | 398.95 / 262.31 / 425.24 | 95.84 / 86.37 / 117.30 | 119.42 / 117.82 / 119.99 | 93.83 / 92.55 / 94.50 | **60.30 / 57.50 / 61.75** |
| `yolov8l.onnx` | 571.22 / 403.76 / 795.85 | 179.09 / 173.42 / 183.96 | 223.49 / 218.81 / 224.45 | 159.67 / 157.75 / 160.74 | **100.68 / 96.72 / 102.35** |
| `yolov8x.onnx` | 932.66 / 783.62 / 1241.98 | 341.84 / 304.47 / 365.76 | 356.85 / 353.66 / 357.92 | 238.37 / 236.28 / 239.37 | **153.90 / 151.38 / 155.88** |

#### YOLO11 (`models.v11`)

| Model | CPU (`Avg` / `Min` / `P90`) | OpenVINO (`Avg` / `Min` / `P90`) | WebGPU (`Avg` / `Min` / `P90`) | CUDA (`Avg` / `Min` / `P90`) | DirectML (`Avg` / `Min` / `P90`) |
| :--- | :---: | :---: | :---: | :---: | :---: |
| `yolo11n_640.onnx` | 55.18 / 41.36 / 63.17 | 23.99 / 22.04 / 25.10 | **20.42 / 18.93 / 24.27** | 22.61 / 21.83 / 23.29 | 21.05 / 19.91 / 21.86 |
| `yolo11s_640.onnx` | 107.88 / 93.31 / 127.81 | 41.38 / 39.16 / 42.70 | 43.54 / 41.83 / 44.13 | 36.20 / 34.96 / 36.95 | **32.07 / 29.82 / 33.19** |
| `yolo11m_640.onnx` | 270.64 / 254.10 / 288.81 | 111.63 / 105.05 / 116.17 | 109.77 / 107.91 / 109.82 | 71.24 / 69.44 / 71.36 | **60.63 / 56.95 / 61.94** |
| `yolo11l_640.onnx` | 420.40 / 326.11 / 443.61 | 134.97 / 129.47 / 138.95 | 137.86 / 136.32 / 138.27 | 122.05 / 121.04 / 123.04 | **74.71 / 72.22 / 76.29** |
| `yolo11x_640.onnx` | 730.61 / 644.99 / 886.47 | 326.19 / 302.63 / 353.26 | 287.66 / 285.99 / 288.51 | 155.62 / 154.02 / 156.83 | **135.53 / 131.72 / 137.35** |

#### YOLO26 (`models.v26`)

| Model | CPU (`Avg` / `Min` / `P90`) | OpenVINO (`Avg` / `Min` / `P90`) | WebGPU (`Avg` / `Min` / `P90`) | CUDA (`Avg` / `Min` / `P90`) | DirectML (`Avg` / `Min` / `P90`) |
| :--- | :---: | :---: | :---: | :---: | :---: |
| `yolo26n.onnx` | 44.20 / 33.09 / 50.22 | 30.57 / 28.76 / 31.64 | 20.03 / 18.84 / 24.45 | 21.21 / 20.01 / 21.89 | **19.45 / 18.41 / 20.16** |
| `yolo26s.onnx` | 98.76 / 83.22 / 118.64 | 56.00 / 51.39 / 60.79 | 44.96 / 41.67 / 46.78 | 35.84 / 34.75 / 36.43 | **31.73 / 29.75 / 33.13** |
| `yolo26m.onnx` | 270.16 / 236.94 / 306.81 | 143.50 / 137.78 / 149.93 | 110.94 / 107.64 / 112.29 | 82.52 / 67.54 / 96.88 | **59.83 / 56.14 / 61.77** |
| `yolo26l.onnx` | 305.69 / 248.80 / 351.61 | 178.84 / 172.58 / 184.70 | 137.48 / 133.86 / 138.20 | 120.18 / 118.61 / 121.15 | **73.00 / 69.84 / 74.71** |
| `yolo26x.onnx` | 644.26 / 616.54 / 659.40 | 416.89 / 407.10 / 423.42 | 286.72 / 283.09 / 287.98 | 153.84 / 151.14 / 155.03 | **134.68 / 131.45 / 136.16** |

---

---

## Benchmark 2: AMD APU Laptop (Windows 11 Pro 26H2)

### Test Environment

* **CPU:** AMD FX-9800P RADEON R7, 12 COMPUTE CORES 4C+8G @ 2.70 GHz (Excavator, 4 cores)
* **RAM:** 16.0 GB
* **Integrated GPU:** AMD Radeon™ R7 Graphics (486 MB dedicated, GCN 3rd Gen; tested via DirectML and WebGPU `deviceId: 0`)
* **OS:** Windows 11 Pro 26H2 (Build 26300.9974, x64)

### Summary & Detailed Results (50-Run Latency)

| Model Family | Size | CPU (`Avg` / `Min` / `P90`) | WebGPU Radeon R7 (`Avg` / `Min` / `P90`) | DirectML Radeon R7 (`Avg` / `Min` / `P90`) |
| :--- | :---: | :---: | :---: | :---: |
| **YOLOv8** | `n` | 308.67 / 290.89 / 349.21 ms | 107.73 / 105.00 / 109.09 ms | **99.59 / 91.25 / 108.73 ms** |
| | `s` | 795.14 / 767.49 / 847.21 ms | 243.86 / 237.41 / 247.55 ms | **162.21 / 153.18 / 168.36 ms** |
| | `m` | 1,877.40 / 1,803.89 / 1,935.28 ms | 591.27 / 582.19 / 597.51 ms | **310.96 / 297.32 / 319.34 ms** |
| | `l` | 3,359.31 / 3,252.15 / 3,468.81 ms | 1,123.85 / 1,114.17 / 1,133.18 ms | **516.80 / 502.07 / 522.45 ms** |
| | `x` | 5,716.50 / 5,483.56 / 5,865.37 ms | 1,861.61 / 1,795.59 / 1,897.56 ms | **761.69 / 730.22 / 771.40 ms** |
| **YOLO11** | `n` | 292.62 / 275.59 / 315.48 ms | **93.89 / 91.17 / 95.71 ms** | 111.06 / 89.64 / 118.51 ms |
| | `s` | 751.78 / 722.84 / 795.97 ms | 203.79 / 200.06 / 206.81 ms | **181.51 / 172.81 / 188.31 ms** |
| | `m` | 2,186.84 / 2,133.72 / 2,243.39 ms | 548.43 / 511.18 / 588.48 ms | **410.87 / 397.09 / 417.20 ms** |
| | `l` | 2,712.57 / 2,647.14 / 2,757.04 ms | 693.03 / 653.53 / 733.60 ms | **475.37 / 460.14 / 483.82 ms** |
| | `x` | 5,839.55 / 5,701.01 / 5,944.54 ms | 1,506.18 / 1,380.37 / 1,583.91 ms | **923.35 / 906.27 / 937.50 ms** |
| **YOLO26** | `n` | 261.59 / 231.85 / 284.78 ms | **97.27 / 92.95 / 99.92 ms** | 107.35 / 88.97 / 117.11 ms |
| | `s` | 738.78 / 700.65 / 776.91 ms | 216.14 / 208.01 / 224.09 ms | **181.72 / 173.21 / 188.39 ms** |
| | `m` | 2,166.89 / 2,114.58 / 2,224.01 ms | 554.65 / 524.75 / 601.73 ms | **410.18 / 395.49 / 418.44 ms** |
| | `l` | 2,693.51 / 2,626.60 / 2,752.17 ms | 688.03 / 651.16 / 723.95 ms | **473.36 / 455.19 / 478.21 ms** |
| | `x` | 5,810.42 / 5,673.93 / 5,892.34 ms | 1,489.10 / 1,381.66 / 1,546.56 ms | **964.03 / 877.30 / 957.49 ms** |

---

## Benchmark 3: Legacy Dual-Core CPU & Software Vulkan Fallback (Ubuntu 26.04.1 LTS)

### Test Environment

* **CPU:** Intel® Celeron® B820 @ 1.70 GHz (2 cores / 2 threads, Sandy Bridge, SSE4.2 — no AVX/AVX2)
* **RAM:** 4.0 GiB
* **Integrated GPU:** Intel® HD Graphics 2000 (SNB GT1 — legacy OpenGL 3.1 only; unsupported by OpenVINO and lacks hardware Vulkan/DX12)
* **OS:** Ubuntu 26.04.1 LTS (x86_64)
* **Backends:** Native Go ONNX Runtime CPU (`lib/linux_amd64_cpu`) vs. WebGPU (`onnxruntime-webgpu` falling back to Mesa `llvmpipe` CPU software Vulkan emulation)

### Summary & Detailed Results (50-Run Latency)

| Model Family | Size | Native CPU (`Avg` / `Min` / `P90`) | WebGPU Software Fallback (`Avg` / `Min` / `P90`) | Native CPU Advantage |
| :--- | :---: | :---: | :---: | :---: |
| **YOLOv8** | `n` | **884.19 / 865.54 / 902.89 ms** | 7,664.10 / 7,565.90 / 7,737.16 ms | **8.7x faster** |
| | `s` | **2,545.82 / 2,529.77 / 2,567.19 ms** | 19,590.35 / 19,419.52 / 19,753.40 ms | **7.7x faster** |
| | `m` | **6,701.82 / 6,679.65 / 6,715.90 ms** | 52,533.46 / 52,215.85 / 52,726.14 ms | **7.8x faster** |
| | `l` | **13,842.43 / 13,758.85 / 13,962.47 ms** | 103,579.64 / 102,892.85 / 103,565.89 ms | **7.5x faster** |
| | `x` | **21,236.34 / 21,197.71 / 21,260.40 ms** | 165,423.68 / 164,627.89 / 165,553.14 ms | **7.8x faster** |
| **YOLO11** | `n` | **731.21 / 709.55 / 747.33 ms** | 6,410.52 / 6,330.57 / 6,481.08 ms | **8.8x faster** |
| | `s` | **2,047.97 / 2,028.04 / 2,070.40 ms** | 16,149.42 / 16,052.24 / 16,253.25 ms | **7.9x faster** |
| | `m` | **6,082.57 / 6,054.54 / 6,101.10 ms** | 45,891.40 / 45,657.39 / 46,079.72 ms | **7.5x faster** |
| | `l` | **7,736.28 / 7,709.77 / 7,756.05 ms** | 57,970.40 / 57,715.00 / 58,137.68 ms | **7.5x faster** |
| | `x` | **16,876.93 / 16,832.75 / 16,895.71 ms** | 128,560.47 / 127,876.81 / 128,669.15 ms | **7.6x faster** |
| **YOLO26** | `n` | **630.32 / 611.27 / 646.34 ms** | 5,930.17 / 5,831.40 / 6,014.69 ms | **9.4x faster** |
| | `s` | **1,990.53 / 1,971.11 / 2,009.34 ms** | 15,938.99 / 15,781.58 / 16,063.34 ms | **8.0x faster** |
| | `m` | **6,098.20 / 6,069.01 / 6,122.65 ms** | 46,573.82 / 45,736.41 / 46,837.34 ms | **7.6x faster** |
| | `l` | **7,718.14 / 7,697.04 / 7,743.26 ms** | 57,540.48 / 57,226.03 / 57,691.87 ms | **7.5x faster** |
| | `x` | **16,793.54 / 16,758.42 / 16,822.58 ms** | 129,834.11 / 128,898.64 / 129,964.78 ms | **7.7x faster** |

---

## Key Takeaways & Hardware Recommendations

1. **Choosing the Right Model Size (`n` vs `s` vs `m+`):**
   * Most IP camera sub-streams run at **10–15 FPS** (`66–100 ms` frame budget) at `640x480` or `640x360`.
   * **`s` models (`yolo26s`, `yolo11s`, `yolov8s`)** offer the best balance of detection accuracy and real-time throughput (**31–56 ms** on modern GPU/iGPU), comfortably keeping up with live motion without dropping frames.
   * **`n` models (`yolo26n`, `yolo11n`)** are the clear choice for **CPU-only systems** (`44–55 ms` on modern Core CPUs) and **older integrated GPUs** (`93–107 ms` on AMD Radeon R7 via WebGPU/DirectML).
2. **OpenVINO on Intel Integrated Graphics (`AUTO:GPU,CPU`):**
   * Requires **6th Gen Intel Core (Skylake) or newer** with AVX2 + OpenCL/Level-Zero support.
   * Delivers a **2x–4x speedup over CPU** on built-in Iris Xe / UHD graphics with ~14% iGPU load and minimal power draw—ideal for 24/7 Intel mini-PCs/NUCs on Windows or Linux without requiring a discrete GPU.
   * Enable `"onnxEnableOpenVINO": true` with `"onnxGPUDeviceId": -1` (prioritizes Intel GPU and falls back to CPU automatically).
3. **AMD APUs & Cross-Vendor GPUs (DirectML & WebGPU):**
   * On AMD APUs with hardware DX12/Vulkan support (such as the **FX-9800P / Radeon R7**), **DirectML** (native Go on Windows) and **WebGPU** (Python script mode via `onnxruntime-webgpu`) turn an unusable `261–308 ms` CPU workload into a responsive **~94–107 ms** (~10 FPS) real-time detector on Nano models—a **2.7x–3.1x speedup**, scaling up to **6x–7.5x faster** on larger models.
   * **Warning for legacy GPUs without Vulkan/DX12 (e.g., Intel HD 2000/3000/4000):** Do **not** enable WebGPU on pre-Vulkan GPUs—Dawn silently falls back to CPU software rasterization (`llvmpipe` / `WARP`), running **7.5x–9.4x slower** than native ONNX Runtime CPU (`5,930 ms` vs. `630 ms` on `yolo26n`).
4. **Optimizing Legacy / Low-Power Hardware (e.g., Celeron B820):**
   * Use standard **ONNX Runtime CPU** (`"onnxEnableOpenVINO": false`, `"onnxEnableWebGPU": false`) with **`yolo26n.onnx`**, which is ~29% faster than `yolov8n.onnx` on non-AVX2 CPUs and runs reliably in under 4 GiB RAM.
   * Set `"everyNthFrame": 5` (or `10`) and configure `"pixelMotionAreaThreshold"` so inference only runs when actual pixel motion occurs.
   * Alternatively, use `"networkObjectDetectServer"` to keep RTSP recording and the WebUI on the low-wattage machine while offloading AI inference over the LAN to a faster GPU host.
