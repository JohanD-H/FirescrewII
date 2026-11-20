#!/usr/bin/env bash
set -u

RUNS=${1:-50}
IMAGE=${2:-"./a.jpg"}
WEBGPUSCRIPT=${3:-"./bench_webgpu.py"}
LIB_DIR=${4:-"../../../lib"}
OUTFILE=${5:-"../../../bench_results.csv"}
MODEL_DIRS=("../../../models.v8" "../../../models.v11" "../../../models.v26")

echo "[*] Building Linux benchmark binary..."
CGO_ENABLED=1 go build -o bench . || { echo "Build failed"; exit 1; }

#BACKENDS=("cpu:0" "openvino:-1" "cuda:0" "webgpu:-1")
BACKENDS=("webgpu:-1")

for dir in "${MODEL_DIRS[@]}"; do
    if [ ! -d "$dir" ]; then
        echo "[!] Skipping missing directory: $dir"
        continue
    fi

    echo ""
    echo "##################################################"
    echo "MODEL DIRECTORY: $dir"
    echo "##################################################"

    for entry in "${BACKENDS[@]}"; do
        backend="${entry%%:*}"
        device_id="${entry##*:}"

        echo ""
        echo ">>> Backend: ${backend^^} (DeviceID: $device_id) <<<"

        for model_path in "$dir"/*.onnx; do
            [ -e "$model_path" ] || continue
            model_name="$(basename "$model_path")"

            case "$backend" in
                openvino)
                    LD_LIBRARY_PATH="$LIB_DIR/linux_amd64_openvino" ./bench \
                        -backend "$backend" -device-id "$device_id" \
                        -models-dir "$dir" -model "$model_name" -lib-dir "$LIB_DIR" \
                        -image "$IMAGE" -runs "$RUNS" -out-file "$OUTFILE"
                    ;;
                cuda)
                    LD_LIBRARY_PATH="$LIB_DIR/linux_amd64_gpu_cuda" ./bench \
                        -backend "$backend" -device-id "$device_id" \
                        -models-dir "$dir" -model "$model_name" -lib-dir "$LIB_DIR" \
                        -image "$IMAGE" -runs "$RUNS" -out-file "$OUTFILE"
                    ;;
                webgpu)
                    if [ "$device_id" -ne -1 ]; then
                        python3 ./bench_webgpu.py \
                            --models-dir "$dir" \
                            --device-id "$device_id" \
			    --model "$model_name" \
                            --image "$IMAGE" \
                            --runs "$RUNS" \
                            --out-file "$OUTFILE"
                    else
                        python3 ./bench_webgpu.py \
                            --models-dir "$dir" \
                            --model "$model_name" \
                            --image "$IMAGE" \
                            --runs "$RUNS" \
                            --out-file "$OUTFILE"
                    fi
                    ;;
                *)
                    ./bench \
                        -backend "$backend" -device-id "$device_id" \
                        -models-dir "$dir" -model "$model_name" -lib-dir "$LIB_DIR" \
                        -image "$IMAGE" -runs "$RUNS" -out-file "$OUTFILE"
                    ;;
            esac
        done
   done
done

echo ""
echo "[*] All benchmarks complete!"
