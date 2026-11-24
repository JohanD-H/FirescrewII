#!/usr/bin/env python3
import argparse
import csv
import glob
import os
import time
import numpy as np
import onnxruntime as ort
from PIL import Image

def preprocess(img_path: str, input_size: int = 640) -> np.ndarray:
    img = Image.open(img_path).convert("RGB")
    w, h = img.size
    scale = min(input_size / w, input_size / h)
    nw, nh = int(w * scale), int(h * scale)
    img_resized = img.resize((nw, nh), Image.BILINEAR)

    canvas = Image.new("RGB", (input_size, input_size), (114, 114, 114))
    canvas.paste(img_resized, ((input_size - nw) // 2, (input_size - nh) // 2))

    arr = np.asarray(canvas, dtype=np.float32) / 255.0
    arr = np.transpose(arr, (2, 0, 1))[None, ...]  # NCHW [1, 3, 640, 640]
    return np.ascontiguousarray(arr)

def append_csv(out_file: str, device_id: int, models_dir: str, model_name: str, runs: int, times_ms: list[float]):
    if not out_file:
        return

    is_new = not os.path.exists(out_file) or os.path.getsize(out_file) == 0
    with open(out_file, "a", newline="", encoding="utf-8") as f:
        w = csv.writer(f)
        if is_new:
            w.writerow([
                "Timestamp", "Backend", "DeviceID", "ModelsDir", "Model", "Runs",
                "Avg_ms", "Min_ms", "Max_ms", "P50_ms", "P90_ms", "P99_ms"
            ])

        arr = np.array(times_ms, dtype=np.float64)
        w.writerow([
            time.strftime("%Y-%m-%d %H:%M:%S"),
            "WEBGPU",
            device_id,
            os.path.basename(os.path.normpath(models_dir)),
            model_name,
            runs,
            f"{np.mean(arr):.2f}",
            f"{np.min(arr):.2f}",
            f"{np.max(arr):.2f}",
            f"{np.percentile(arr, 50):.2f}",
            f"{np.percentile(arr, 90):.2f}",
            f"{np.percentile(arr, 99):.2f}",
        ])

def bench_model(model_path: str, input_tensor: np.ndarray, runs: int, out_file: str, models_dir: str, device_id: int):
    model_name = os.path.basename(model_path)
    print(f"\n=== Backend: WEBGPU (DeviceID: {device_id}) | Model: {model_name} | Dir: {models_dir} | Runs: {runs} ===")

    available = ort.get_available_providers()
    if "WebGpuExecutionProvider" not in available:
        print(f"[SKIP/ERROR] WebGpuExecutionProvider not available in {available} (install onnxruntime-webgpu)")
        return

    sess_opts = ort.SessionOptions()
    sess_opts.log_severity_level = 3

    try:
        provider_opts = {"deviceId": str(device_id)} if device_id >= 0 else {}
        providers = [("WebGpuExecutionProvider", provider_opts)] if provider_opts else ["WebGpuExecutionProvider"]
        session = ort.InferenceSession(model_path, sess_options=sess_opts, providers=providers)
    except Exception as e:
        print(f"[SKIP/ERROR] Cannot init WebGPU session for {model_name} (deviceId={device_id}): {e}")
        return

    input_name = session.get_inputs()[0].name

    try:
        # Warm-up pass (compiles WGSL shaders)
        session.run(None, {input_name: input_tensor})

        times_ms = []
        for _ in range(runs):
            t0 = time.perf_counter()
            session.run(None, {input_name: input_tensor})
            times_ms.append((time.perf_counter() - t0) * 1000.0)
    except Exception as e:
        print(f"[ERROR] Inference failed for {model_name}: {e}")
        return

    arr = np.array(times_ms, dtype=np.float64)
    print(f"Min: {np.min(arr):.2f}ms | Max: {np.max(arr):.2f}ms | Avg: {np.mean(arr):.2f}ms | "
          f"P50: {np.percentile(arr, 50):.2f}ms | P90: {np.percentile(arr, 90):.2f}ms | P99: {np.percentile(arr, 99):.2f}ms")

    append_csv(out_file, device_id, models_dir, model_name, runs, times_ms)

def main():
    parser = argparse.ArgumentParser(description="Benchmark ONNX models using WebGpuExecutionProvider")
    parser.add_argument("--models-dir", type=str, default="../models.v26")
    parser.add_argument("--model", type=str, default="")
    parser.add_argument("--image", type=str, default="a.jpg")
    parser.add_argument("--runs", type=int, default=50)
    parser.add_argument("--device-id", type=int, default=-1)
    parser.add_argument("--out-file", type=str, default="benchmark_results.csv")
    args = parser.parse_args()

    input_tensor = preprocess(args.image, 640)

    if args.model:
        models = [os.path.join(args.models_dir, args.model)]
    else:
        models = sorted(glob.glob(os.path.join(args.models_dir, "*.onnx")))

    for m in models:
        bench_model(m, input_tensor, args.runs, args.out_file, args.models_dir, args.device_id)

if __name__ == "__main__":
    main()
