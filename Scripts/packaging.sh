mkdir -p dist/releases

package_release() {
  local name="$1"
  local bin="$2"
  shift 2
  local stage="dist/stage_${name}"

  rm -rf "$stage"
  mkdir -p "$stage/lib"
  cp "$bin" "$stage/"
  for libdir in "$@"; do
    if [[ -d "lib/$libdir" ]]; then
      cp -r "lib/$libdir" "$stage/lib/"
    else
      echo "Warning: lib/$libdir not found, skipping"
    fi
  done

  if [[ "$bin" == *.exe ]]; then
    (cd "$stage" && zip -rq "../releases/${name}.zip" .)
  else
    tar -czf "dist/releases/${name}.tar.gz" -C "$stage" .
  fi
  rm -rf "$stage"
}

package_release "firescrew-linux-amd64"   "dist/firescrew.linux.amd64"       linux_amd64_cpu linux_amd64_gpu_cuda linux_amd64_openvino
package_release "firescrew-linux-arm64"   "dist/firescrew.linux.arm64"       linux_arm64_cpu
package_release "firescrew-windows-amd64" "dist/firescrew.windows.amd64.exe" windows_amd64_cpu windows_amd64_gpu_cuda windows_amd64_gpu_dml windows_amd64_openvino
package_release "firescrew-windows-arm64" "dist/firescrew.windows.arm64.exe" windows_arm64_cpu
package_release "firescrew-darwin"        "dist/firescrew.darwin.universal"  osx_arm64
