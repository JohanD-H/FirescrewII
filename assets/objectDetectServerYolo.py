#!/usr/bin/env python3
from ultralytics import YOLO
from PIL import Image
import os
import argparse
import io
import numpy as np
import socket
import json
import sys
import threading
import contextlib

@contextlib.contextmanager
def suppress_native_stderr():
    """Temporarily redirects C-level fd 2 (stderr) to /dev/null to silence Dawn/Vulkan startup warnings."""
    devnull = os.open(os.devnull, os.O_WRONLY)
    old_stderr = os.dup(2)
    try:
        os.dup2(devnull, 2)
        yield
    finally:
        os.dup2(old_stderr, 2)
        os.close(devnull)
        os.close(old_stderr)
LOG_LEVELS = {
    "error": 1,
    "warning": 2,
    "event": 3,
    "notice": 4,
    "info": 5,
    "debug": 6,
}

parser = argparse.ArgumentParser(description="YOLO TCP Inference Server")
parser.add_argument("--model", type=str, default="yolo26n.onnx", help="Model weights (.pt or .onnx)")
parser.add_argument("--device", type=str, default="cpu", help="Backend: cpu, cuda, dml, openvino, mps, webgpu")
parser.add_argument("--device-id", type=int, default=0, help="GPU/accelerator device ID (-1 for auto, -2 for CPU)")
parser.add_argument("--log-level", type=str, default="info", help="Log threshold: error, warning, event, notice, info, debug")
parser.add_argument("--host", type=str, default="0.0.0.0", help="TCP bind address (default: 0.0.0.0)")
parser.add_argument("--port", type=int, default=8555, help="TCP bind port (default: 8555)")

args = parser.parse_args()

CURRENT_THRESHOLD = LOG_LEVELS.get(args.log_level.lower().strip(), LOG_LEVELS["error"])

def log(level: str, msg: str):
    lvl = level.lower()
    priority = LOG_LEVELS.get(lvl, 0)
    if priority > CURRENT_THRESHOLD:
        return

    if lvl == "error":
        print(msg, file=sys.stderr, flush=True)
    else:
        print(msg, flush=True)


is_onnx = args.model.lower().endswith(".onnx")

# Resolve Ultralytics device string
if args.device == "cuda":
    target_device = f"cuda:{args.device_id}"
elif args.device == "mps" and not is_onnx:
    target_device = "mps"
else:
    # For 'cpu', 'dml', 'openvino', and 'mps' with .onnx via ONNX Runtime, Ultralytics expects 'cpu'
    target_device = "cpu"

model = YOLO(args.model, task="detect") if is_onnx else YOLO(args.model)


def configure_ort_provider(provider_name: str, provider_options=None):
    """Attempts to bind an ONNX Runtime execution provider with graceful fallback to CPU."""
    if not is_onnx:
        log("warning", f"{provider_name} requires an .onnx model (got {args.model}). Falling back to CPU.")
        return

    try:
        import onnxruntime as ort

        # Handle Plugin Execution Providers (such as WebGpuExecutionProvider) via OrtEpDevice API
        if provider_name == "WebGpuExecutionProvider":
            with suppress_native_stderr():
                try:
                    import onnxruntime_ep_webgpu
                    ep_path = onnxruntime_ep_webgpu.get_library_path()
                    ort.register_execution_provider_library(provider_name, ep_path)
                except Exception as reg_err:
                    log("warning", f"WebGPU plugin registration failed: {reg_err}. Falling back to CPU.")
                    return

                webgpu_devices = [d for d in ort.get_ep_devices() if d.ep_name == provider_name]
                if not webgpu_devices:
                    log("warning", f"{provider_name} registered, but no WebGPU devices were found. Falling back to CPU.")
                    return

                # Warm up once so Ultralytics initializes predictor.model.session
                dummy = np.zeros((640, 640, 3), dtype=np.uint8)
                model(dummy, device="cpu", verbose=False)

                if hasattr(model.predictor, "model") and hasattr(model.predictor.model, "session"):
                    target_idx = args.device_id if 0 <= args.device_id < len(webgpu_devices) else 0
                    sess_opts = ort.SessionOptions()
                    sess_opts.log_severity_level = 3
                    sess_opts.add_provider_for_devices([webgpu_devices[target_idx]], provider_options or {})
                    model.predictor.model.session = ort.InferenceSession(args.model, sess_options=sess_opts)

            log("info", f"Active ONNX Plugin provider: {provider_name} (device index={target_idx})")
            return

        # Standard built-in execution providers (DML, OpenVINO, CoreML)
        available = ort.get_available_providers()
        if provider_name not in available:
            log("warning", f"{provider_name} not available in ONNX Runtime {available}. Falling back to CPU.")
            return

        # Warm up once so Ultralytics initializes predictor.model.session
        dummy = np.zeros((640, 640, 3), dtype=np.uint8)
        model(dummy, device="cpu", verbose=False)

        if hasattr(model.predictor, "model") and hasattr(model.predictor.model, "session"):
            entry = (provider_name, provider_options) if provider_options else provider_name
            model.predictor.model.session.set_providers([entry, "CPUExecutionProvider"])
            log("info", f"Active ONNX provider: {provider_name} (options={provider_options})")
    except Exception as e:
        log("warning", f"Failed to enable {provider_name}: {e}. Falling back to CPU.")

if args.device == "dml":
    configure_ort_provider("DmlExecutionProvider", {"device_id": args.device_id})
elif args.device == "openvino":
    if sys.platform.startswith("linux") and not os.path.exists("/dev/dri/renderD128") and args.device_id == -1:
        ov_device = "CPU"
    else:
        ov_device = "CPU" if args.device_id == -2 else ("AUTO:GPU,CPU" if args.device_id < 0 else f"GPU.{args.device_id}")
    ov_cache = os.path.join(os.path.dirname(os.path.abspath(args.model)), "ov_cache")
    os.makedirs(ov_cache, exist_ok=True)
    configure_ort_provider("OpenVINOExecutionProvider", {
        "device_type": ov_device,
        "precision": "FP32",
        "cache_dir": ov_cache,
    })
elif args.device == "mps" and is_onnx:
    configure_ort_provider("CoreMLExecutionProvider")
elif args.device == "webgpu":
    """opts = {"deviceId": str(args.device_id)} if args.device_id >= 0 else {}
    configure_ort_provider("WebGpuExecutionProvider", opts)"""
    configure_ort_provider("WebGpuExecutionProvider")
else:
    log("info", f"Using device: {target_device}")

def recvall(sock, count):
    buf = b''
    while count:
        newbuf = sock.recv(count)
        if not newbuf:
            return None
        buf += newbuf
        count -= len(newbuf)
    return buf


def handle_client(conn, addr):
    try:
        while True:
            frame_len_bytes = conn.recv(4)
            if not frame_len_bytes:
                log("debug", f"Client {addr} closed connection.")
                break

            frame_len = int.from_bytes(frame_len_bytes, 'big')
            frame_data = recvall(conn, frame_len)
            if frame_data is None:
                log("debug", f"Client {addr} closed connection.")
                break

            image = Image.open(io.BytesIO(frame_data))
            image_np = np.array(image)

            results, = model(image_np, device=target_device, verbose=False)

            predictions = []
            for idx, (box, conf, cls) in enumerate(zip(results.boxes.xyxy, results.boxes.conf, results.boxes.cls)):
                class_name = results.names[int(cls)]
                predictions.append({
                    'object': idx + 1,
                    'class_name': class_name,
                    'box': box.tolist(),
                    'confidence': float(conf)
                })

            predictions_json = json.dumps(predictions)
            conn.sendall((predictions_json + '\n').encode())
    except Exception as e:
        log("error", f"Exception handling client {addr}: {e}")
    finally:
        log("debug", f"Closing connection from {addr}")
        conn.close()

def main():
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 65536)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 65536)

    s.bind((args.host, args.port))
    s.listen(5)
    log("info", f"Server listening on {args.host}:{args.port} using {args.model} ({args.device}:{args.device_id})")

    while True:
        conn, addr = s.accept()
        log("debug", f"Got connection from {addr}")
        thread = threading.Thread(target=handle_client, args=(conn, addr), daemon=True)
        thread.start()


if __name__ == "__main__":
    main()
