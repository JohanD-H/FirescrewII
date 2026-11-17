#!/usr/bin/env python3
from PIL import Image
from pycoral.adapters import common
from pycoral.adapters import detect
from pycoral.utils.edgetpu import make_interpreter
import argparse
import io
import json
import numpy as np
import os
import socket
import sys
import threading

LOG_LEVELS = {
    "error": 1,
    "warning": 2,
    "event": 3,
    "notice": 4,
    "info": 5,
    "debug": 6,
}

parser = argparse.ArgumentParser(description="Google Coral EdgeTPU TCP Inference Server")
parser.add_argument("--model", type=str, default="mobilenet_ssd_v2_coco_quant_postprocess_edgetpu.tflite", help="EdgeTPU .tflite model path")
parser.add_argument("--device", type=str, default="cpu", help="Accepted for CLI compatibility with firescrew")
parser.add_argument("--device-id", type=int, default=0, help="EdgeTPU device index (0, 1, ...)")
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


# Resolve model path (check as given, then relative to script directory)
model_path = args.model
if not os.path.exists(model_path):
    script_dir_candidate = os.path.join(os.path.dirname(os.path.abspath(__file__)), args.model)
    if os.path.exists(script_dir_candidate):
        model_path = script_dir_candidate

# Bind specific EdgeTPU index if device-id > 0 (e.g., ":1")
tpu_device = f":{args.device_id}" if args.device_id > 0 else None
interpreter = make_interpreter(model_path, device=tpu_device) if tpu_device else make_interpreter(model_path)
interpreter.allocate_tensors()

# Read model's expected input dimensions dynamically (e.g., 300x300 or 320x320)
input_width, input_height = common.input_size(interpreter)
log("info", f"Loaded Coral EdgeTPU model '{model_path}' (input={input_width}x{input_height}, device={tpu_device or 'default'})")

class_labels = {
    0: 'person',
    1: 'bicycle',
    2: 'car',
    3: 'motorcycle',
    4: 'airplane',
    5: 'bus',
    6: 'train',
    7: 'truck',
    8: 'boat',
    9: 'traffic light',
    10: 'fire hydrant',
    12: 'stop sign',
    13: 'parking meter',
    14: 'bench',
    15: 'bird',
    16: 'cat',
    17: 'dog',
    18: 'horse',
    19: 'sheep',
    20: 'cow',
    21: 'elephant',
    22: 'bear',
    23: 'zebra',
    24: 'giraffe',
    26: 'backpack',
    27: 'umbrella',
    30: 'handbag',
    31: 'tie',
    32: 'suitcase',
    33: 'frisbee',
    34: 'skis',
    35: 'snowboard',
    36: 'sports ball',
    37: 'kite',
    38: 'baseball bat',
    39: 'baseball glove',
    40: 'skateboard',
    41: 'surfboard',
    42: 'tennis racket',
    43: 'bottle',
    45: 'wine glass',
    46: 'cup',
    47: 'fork',
    48: 'knife',
    49: 'spoon',
    50: 'bowl',
    51: 'banana',
    52: 'apple',
    53: 'sandwich',
    54: 'orange',
    55: 'broccoli',
    56: 'carrot',
    57: 'hot dog',
    58: 'pizza',
    59: 'donut',
    60: 'cake',
    61: 'chair',
    62: 'couch',
    63: 'potted plant',
    64: 'bed',
    66: 'dining table',
    69: 'toilet',
    71: 'tv',
    72: 'laptop',
    73: 'mouse',
    74: 'remote',
    75: 'keyboard',
    76: 'cell phone',
    77: 'microwave',
    78: 'oven',
    79: 'toaster',
    80: 'sink',
    81: 'refrigerator',
    83: 'book',
    84: 'clock',
    85: 'vase',
    86: 'scissors',
    87: 'teddy bear',
    88: 'hair drier',
    89: 'toothbrush',
}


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

            image = Image.open(io.BytesIO(frame_data)).convert("RGB")
            original_width, original_height = image.size

            image_resized = image.resize((input_width, input_height))
            input_data = np.asarray(image_resized)
            common.set_input(interpreter, input_data)

            interpreter.invoke()
            results = detect.get_objects(interpreter, score_threshold=0.5)

            scale_x = original_width / input_width
            scale_y = original_height / input_height

            predictions = []
            for result in results:
                if result.id in class_labels:
                    left, top, right, bottom = result.bbox
                    predictions.append({
                        'object': int(result.id) + 1,
                        'class_name': class_labels[result.id],
                        'box': [
                            int(left * scale_x),
                            int(top * scale_y),
                            int(right * scale_x),
                            int(bottom * scale_y),
                        ],
                        'confidence': float(result.score),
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
