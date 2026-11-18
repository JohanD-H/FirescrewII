package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

    "github.com/8ff/firescrew/pkg/objectPredict"
	"github.com/8ff/prettyTimer"
)

func listModels(modelsDir string) ([]string, error) {
	entries, err := os.ReadDir(modelsDir)
	if err != nil {
		return nil, err
	}

	var models []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".onnx") {
			models = append(models, entry.Name())
		}
	}
	sort.Strings(models)
	return models, nil
}

func buildConfig(backend, model, modelsDir, libDir string, deviceID int) (objectPredict.Config, error) {
	cfg := objectPredict.Config{
		Model:           model,
		ModelsDir:       modelsDir,
		LibDir:          libDir,
		OnnxGPUDeviceID: deviceID,
	}

	switch strings.ToLower(backend) {
	case "cpu":
		// All acceleration flags false
	case "dml", "directml":
		cfg.EnableDirectML = true
	case "vino", "openvino":
		cfg.EnableOpenVINO = true
	case "cuda":
		cfg.EnableCuda = true
	case "coreml":
		cfg.EnableCoreMl = true
	default:
		return cfg, fmt.Errorf("unknown backend %q (must be cpu, dml, openvino, cuda, or coreml)", backend)
	}

	return cfg, nil
}

func appendCSVResult(outFile, backend string, config objectPredict.Config, num int, s prettyTimer.Stats) error {
	if outFile == "" {
		return nil
	}

	isNew := false
	if info, err := os.Stat(outFile); os.IsNotExist(err) || (err == nil && info.Size() == 0) {
		isNew = true
	}

	f, err := os.OpenFile(outFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if isNew {
		header := []string{
			"Timestamp", "Backend", "DeviceID", "ModelsDir", "Model", "Runs",
			"Avg_ms", "Min_ms", "Max_ms", "P50_ms", "P90_ms", "P99_ms",
		}
		if err := w.Write(header); err != nil {
			return err
		}
	}

	toMs := func(d time.Duration) string {
		return fmt.Sprintf("%.2f", float64(d.Microseconds())/1000.0)
	}

	row := []string{
		time.Now().Format("2006-01-02 15:04:05"),
		strings.ToUpper(backend),
		strconv.Itoa(config.OnnxGPUDeviceID),
		filepath.Base(config.ModelsDir),
		config.Model,
		strconv.Itoa(num),
		toMs(s.AvgTime),
		toMs(s.MinTime),
		toMs(s.MaxTime),
		toMs(s.Percent50),
		toMs(s.Percent90),
		toMs(s.Percent99),
	}
	return w.Write(row)
}

func benchOne(backend string, config objectPredict.Config, img image.Image, num int, outFile string) {
	fmt.Printf("\n=== Backend: %s | Model: %s | Dir: %s | DeviceID: %d | Runs: %d ===\n",
		strings.ToUpper(backend), config.Model, config.ModelsDir, config.OnnxGPUDeviceID, num)

	obj, err := objectPredict.Init(config)
	if err != nil {
		fmt.Printf("[SKIP/ERROR] Cannot init model %s: %v\n", config.Model, err)
		return
	}
	defer obj.Close()

	// Warm-up run so initial shader/session setup doesn't skew stats
	if _, _, err = obj.Predict(img); err != nil {
		fmt.Printf("[ERROR] Warm-up predict failed for %s: %v\n", config.Model, err)
		return
	}

	stats := prettyTimer.NewTimingStats()
	for i := 0; i < num; i++ {
		stats.Start()
		_, _, err = obj.Predict(img)
		if err != nil {
			fmt.Printf("[ERROR] Predict failed on iteration %d: %v\n", i, err)
			return
		}
		stats.Finish()
	}
	stats.PrintStats()

	if err := appendCSVResult(outFile, backend, config, num, stats.GetStats()); err != nil {
		fmt.Printf("[WARNING] Failed to write CSV result: %v\n", err)
	}
}

func runExample(config objectPredict.Config, imgPath string) {
	img, err := objectPredict.LoadImage(imgPath)
	if err != nil {
		fmt.Println("Error loading image:", err)
		return
	}

	obj, err := objectPredict.Init(config)
	if err != nil {
		fmt.Println("Cannot init model:", err)
		return
	}
	defer obj.Close()

	stats := prettyTimer.NewTimingStats()
	start := time.Now()

	objects, resizedImage, err := obj.Predict(img)
	if err != nil {
		fmt.Println("Cannot predict:", err)
		return
	}
	stats.RecordTiming(time.Since(start))

	frame := objectPredict.ConvertToRGBA(resizedImage)
	orange := color.RGBA{255, 165, 0, 255}

	for _, object := range objects {
		fmt.Println("Object:", object)
		rect := image.Rect(int(object.X1), int(object.Y1), int(object.X2), int(object.Y2))
		objectPredict.DrawRectangle(frame, rect, orange, 2)

		pt := image.Pt(int(object.X1), int(object.Y1)-5)
		if int(object.Y1)-5 < 0 {
			pt = image.Pt(int(object.X1), int(object.Y1)+20)
		}
		objectPredict.AddLabelWithTTF(frame, fmt.Sprintf("%s %.2f", object.ClassName, object.Confidence), pt, orange, 12.0)
	}

	width, height := objectPredict.GetImageDimensions(img)
	frame = objectPredict.RemovePadding(frame, width, height)
	objectPredict.SaveJPEG("out.jpg", frame, 100)

	stats.PrintStats()
}

func main() {
	backend := flag.String("backend", "all", "Backend to benchmark: cpu, dml, openvino, cuda, coreml, or all")
	modelsDir := flag.String("models-dir", "models.v26", "Directory containing .onnx models")
	libDir := flag.String("lib-dir", "lib", "Directory containing ONNX Runtime libraries")
	model := flag.String("model", "", "Single model filename to test (leave blank to benchmark all .onnx files in models-dir)")
	deviceID := flag.Int("device-id", -1, "GPU/accelerator device ID (-2=OV CPU, -1=OV AUTO, 0+=GPU index)")
	runs := flag.Int("runs", 50, "Number of timed inference iterations per model")
	imgPath := flag.String("image", "a.jpg", "Path to test image")
	outFile := flag.String("out-file", "benchmark_results.csv", "CSV file to append summary stats (leave blank to disable)")
	saveOut := flag.Bool("run", false, "Run single detection and save annotated out.jpg instead of benchmarking")
	flag.Parse()

	img, err := objectPredict.LoadImage(*imgPath)
	if err != nil {
		fmt.Printf("Error loading image %q: %v\n", *imgPath, err)
		os.Exit(1)
	}

	if *saveOut {
		targetBackend := *backend
		if targetBackend == "all" {
			targetBackend = "openvino"
		}
		targetModel := *model
		if targetModel == "" {
			targetModel = "yolo26s.onnx"
		}
		cfg, err := buildConfig(targetBackend, targetModel, *modelsDir, *libDir, *deviceID)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		runExample(cfg, *imgPath)
		return
	}

	var models []string
	if *model != "" {
		models = []string{*model}
	} else {
		models, err = listModels(*modelsDir)
		if err != nil {
			fmt.Printf("Error reading models directory %q: %v\n", *modelsDir, err)
			os.Exit(1)
		}
		if len(models) == 0 {
			fmt.Printf("No .onnx models found in %q\n", *modelsDir)
			os.Exit(1)
		}
	}

	var backends []string
	if strings.EqualFold(*backend, "all") {
		backends = []string{"cpu", "dml", "openvino", "cuda"}
	} else {
		backends = []string{*backend}
	}

	for _, b := range backends {
		fmt.Printf("\n==================================================\n")
		fmt.Printf("BACKEND: %s (Device ID: %d)\n", strings.ToUpper(b), *deviceID)
		fmt.Printf("==================================================\n")

		for _, m := range models {
			cfg, err := buildConfig(b, m, *modelsDir, *libDir, *deviceID)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			benchOne(b, cfg, img, *runs, *outFile)
		}
	}
}
