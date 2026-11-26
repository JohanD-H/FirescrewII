#!/usr/bin/env bash

python3 -c "
import onnxruntime as ort, onnxruntime_ep_webgpu as w
ort.register_execution_provider_library('WebGpuExecutionProvider', w.get_library_path())
for i, d in enumerate(ort.get_ep_devices()):
    if d.ep_name == 'WebGpuExecutionProvider':
        print(i, d.device.metadata)
"
