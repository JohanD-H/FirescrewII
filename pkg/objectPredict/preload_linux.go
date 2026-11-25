//go:build linux

package objectPredict

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>

static void preloadSo(const char* path) {
	dlopen(path, RTLD_NOW | RTLD_GLOBAL);
}
*/
import "C"
import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

func ensureLinuxLibPath(libDir string) {
	entries, err := os.ReadDir(libDir)
	if err != nil {
		return
	}

	// Dependency priority tiers (lower number loads first)
	priority := func(name string) int {
		lower := strings.ToLower(name)
		switch {
		case strings.HasPrefix(lower, "libcudart"):
			return 1
		case strings.HasPrefix(lower, "libnvjitlink"):
			return 2
		case strings.HasPrefix(lower, "libcublaslt"):
			return 3
		case strings.HasPrefix(lower, "libcublas"):
			return 4
		case strings.HasPrefix(lower, "libcufft") || strings.HasPrefix(lower, "libcurand") || strings.HasPrefix(lower, "libnvrtc"):
			return 5
		case strings.HasPrefix(lower, "libcudnn.so"):
			return 6
		case strings.HasPrefix(lower, "libcudnn_ops"):
			return 7
		case strings.HasPrefix(lower, "libcudnn_"):
			return 8
		default:
			return 9
		}
	}

	for tier := 1; tier <= 9; tier++ {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			lower := strings.ToLower(name)
			// Skip ONNX Runtime itself; preload all bundled CUDA/cuDNN dependencies
			if !strings.Contains(lower, ".so") || strings.HasPrefix(lower, "libonnxruntime") {
				continue
			}
			if priority(name) == tier {
				fullPath := filepath.Join(libDir, name)
				cPath := C.CString(fullPath)
				C.preloadSo(cPath)
				C.free(unsafe.Pointer(cPath))
			}
		}
	}
}
