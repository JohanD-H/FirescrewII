package objectPredict

import (
	"embed"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
    "strings"

	onnx "github.com/8ff/onnxruntime_go"
	"github.com/goki/freetype"
	"github.com/goki/freetype/truetype"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"
)

//go:embed fonts
var fonts embed.FS

var (
	cachedFont     *truetype.Font
	cachedFontOnce sync.Once
)

type Config struct {
	Model          string
	ModelsDir      string
	LibDir         string
	ModelWidth     int
	ModelHeight    int
	EnableCuda     bool
	EnableDirectML bool
	EnableOpenVINO bool
	EnableCoreMl   bool
	OnnxGPUDeviceID int
}

type Client struct {
	ModelPath       string
	ModelWidth      int
	ModelHeight     int
	LibPath         string
	RuntimeSession  ModelSession
	EnableCuda      bool
	EnableDirectML  bool
	EnableOpenVINO  bool
	EnableCoreMl    bool
	OnnxGPUDeviceID int
	IsYolo26        bool
}

type ModelSession struct {
	Session *onnx.AdvancedSession
	Input   *onnx.Tensor[float32]
	Output  *onnx.Tensor[float32]
}

type Object struct {
	ClassName  string
	ClassID    int
	Confidence float32
	X1         float32 // Left
	Y1         float32 // Top
	X2         float32 // Right
	Y2         float32 // Bottom
}

func getCachedFont() *truetype.Font {
	cachedFontOnce.Do(func() {
		fontBytes, err := fonts.ReadFile("fonts/Changes.ttf")
		if err != nil {
			panic(err)
		}
		font, err := freetype.ParseFont(fontBytes)
		if err != nil {
			panic(err)
		}
		cachedFont = font
	})
	return cachedFont
}

func Init(opt Config) (*Client, error) {
	client := Client{}

    libDir := opt.LibDir
	if libDir == "" {
		libDir = "lib"
	}
    
	// Determine OS and architecture and set libPath
	hostOs := runtime.GOOS
	hostArch := runtime.GOARCH
	switch {
	case hostOs == "darwin" && hostArch == "arm64":
		if opt.EnableCuda || opt.EnableDirectML {
			return &Client{}, fmt.Errorf("cuda and directml not supported on darwin/arm64")
		}
		client.LibPath = filepath.Join(libDir, "osx_arm64", "libonnxruntime.dylib")

		case hostOs == "linux" && hostArch == "amd64":
		if opt.EnableCoreMl || opt.EnableDirectML {
			return &Client{}, fmt.Errorf("coreml and directml not supported on linux/amd64")
		}
		if opt.EnableCuda && opt.EnableOpenVINO {
			return &Client{}, fmt.Errorf("cannot enable both cuda and openvino simultaneously")
		}
		switch {
		case opt.EnableCuda:
			client.LibPath = filepath.Join(libDir, "linux_amd64_gpu_cuda", "libonnxruntime.so")
		case opt.EnableOpenVINO:
			client.LibPath = filepath.Join(libDir, "linux_amd64_openvino", "libonnxruntime.so")
		default:
			client.LibPath = filepath.Join(libDir, "linux_amd64_cpu", "libonnxruntime.so")
		}


	case hostOs == "linux" && hostArch == "arm64":
		if opt.EnableCuda || opt.EnableCoreMl || opt.EnableDirectML {
			return &Client{}, fmt.Errorf("cuda, coreml, and directml not supported on linux/arm64")
		}
		client.LibPath = filepath.Join(libDir, "linux_arm64_cpu", "libonnxruntime.so")

	case hostOs == "windows" && hostArch == "amd64":
		if opt.EnableCoreMl {
			return &Client{}, fmt.Errorf("coreml not supported on windows/amd64")
		}
		enabledCount := 0
		if opt.EnableCuda {
			enabledCount++
		}
		if opt.EnableDirectML {
			enabledCount++
		}
		if opt.EnableOpenVINO {
			enabledCount++
		}
		if enabledCount > 1 {
			return &Client{}, fmt.Errorf("cannot enable multiple execution providers simultaneously")
		}
		switch {
		case opt.EnableCuda:
			client.LibPath = filepath.Join(libDir, "windows_amd64_gpu_cuda", "onnxruntime.dll")
		case opt.EnableDirectML:
			client.LibPath = filepath.Join(libDir, "windows_amd64_gpu_dml", "onnxruntime.dll")
		case opt.EnableOpenVINO:
			client.LibPath = filepath.Join(libDir, "windows_amd64_openvino", "onnxruntime.dll")
		default:
			client.LibPath = filepath.Join(libDir, "windows_amd64_cpu", "onnxruntime.dll")
		}

	case hostOs == "windows" && hostArch == "arm64":
		if opt.EnableCoreMl || opt.EnableCuda || opt.EnableOpenVINO {
			return &Client{}, fmt.Errorf("coreml, cuda, and openvino not supported on windows/arm64")
		}
		client.LibPath = filepath.Join(libDir, "windows_arm64_cpu", "onnxruntime.dll")

	default:
		return &Client{}, fmt.Errorf("unsupported OS or architecture: %s/%s", hostOs, hostArch)
	}

	// Resolve absolute path so Windows finds companion DLLs (like onnxruntime_providers_cuda.dll) in the same folder
	absLibPath, err := filepath.Abs(client.LibPath)
	if err != nil {
		return &Client{}, fmt.Errorf("failed to resolve absolute libPath: %w", err)
	}
	client.LibPath = absLibPath

	if _, err := os.Stat(client.LibPath); err != nil {
		return &Client{}, fmt.Errorf("onnxruntime library not found at %s: %w", client.LibPath, err)
	}

	// Determine models directory on disk
	modelsDir := opt.ModelsDir
	if modelsDir == "" {
		modelsDir = "models"
	}

	// Normalize model name (allow "yolo26n" or "yolo26n.onnx")
	modelName := opt.Model
	if modelName == "" {
		modelName = "yolo26n.onnx"
	} else if !strings.HasSuffix(modelName, ".onnx") {
		modelName = modelName + ".onnx"
	}

	// Detect YOLO26 architecture for output tensor shape (1x300x6 vs 1x84x8400)
	if strings.Contains(strings.ToLower(modelName), "yolo26") {
		client.IsYolo26 = true
	}

	client.ModelPath = filepath.Join(modelsDir, modelName)

	// Verify the model exists on disk
	if _, err := os.Stat(client.ModelPath); err != nil {
		return &Client{}, fmt.Errorf("model not found at %s: %w", client.ModelPath, err)
	}

	// Copy config options
	client.ModelWidth = opt.ModelWidth
	client.ModelHeight = opt.ModelHeight

	if client.ModelWidth == 0 {
		client.ModelWidth = 640
	}
	if client.ModelHeight == 0 {
		client.ModelHeight = 640
	}

	client.EnableCuda = opt.EnableCuda
	client.EnableDirectML = opt.EnableDirectML
	client.EnableOpenVINO = opt.EnableOpenVINO
	client.EnableCoreMl = opt.EnableCoreMl
	client.OnnxGPUDeviceID = opt.OnnxGPUDeviceID

	// Create session
	ses, err := client.initSession()
	if err != nil {
		return &Client{}, err
	}
	client.RuntimeSession = ses
	return &client, nil
}

func (c *Client) prepareInputInto(imageObj image.Image, dst []float32) (int64, int64, *image.RGBA) {
	imageSize := imageObj.Bounds().Size()
	imageWidth, imageHeight := int64(imageSize.X), int64(imageSize.Y)

	ratio := math.Min(float64(c.ModelWidth)/float64(imageWidth), float64(c.ModelHeight)/float64(imageHeight))
	newWidth := int(float64(imageWidth) * ratio)
	newHeight := int(float64(imageHeight) * ratio)

	// NewRGBA is already zero-initialized (transparent black); set alpha to 255 in the loop or fill once
	paddedImage := image.NewRGBA(image.Rect(0, 0, c.ModelWidth, c.ModelHeight))

	dx := (c.ModelWidth - newWidth) / 2
	dy := (c.ModelHeight - newHeight) / 2
	rect := image.Rect(dx, dy, newWidth+dx, newHeight+dy)

	// Scale directly into the letterboxed region of paddedImage (eliminates intermediate image + extra draw.Draw)
	draw.BiLinear.Scale(paddedImage, rect, imageObj, imageObj.Bounds(), draw.Src, nil)

	pix := paddedImage.Pix
	stride := paddedImage.Stride
	planeSize := c.ModelWidth * c.ModelHeight
	const inv255 = float32(1.0 / 255.0)

	// Single tight loop directly into pre-allocated ONNX input tensor (no 4.9MB alloc, no goroutine churn)
	for y := 0; y < c.ModelHeight; y++ {
		rowOffset := y * stride
		redRowIdx := y * c.ModelWidth
		for x := 0; x < c.ModelWidth; x++ {
			p := rowOffset + x*4
			pix[p+3] = 255 // Ensure opaque black letterbox bars
			redIdx := redRowIdx + x

			dst[redIdx] = float32(pix[p]) * inv255
			dst[redIdx+planeSize] = float32(pix[p+1]) * inv255
			dst[redIdx+2*planeSize] = float32(pix[p+2]) * inv255
		}
	}

	return int64(c.ModelWidth), int64(c.ModelHeight), paddedImage
}

func (c *Client) Predict(imgRaw image.Image) ([]Object, *image.RGBA, error) {
	inputTensor := c.RuntimeSession.Input.GetData()
	imgWidth, imgHeight, resizedImage := c.prepareInputInto(imgRaw, inputTensor)

	err := c.RuntimeSession.Session.Run()
	if err != nil {
		return nil, nil, fmt.Errorf("error running session: %w", err)
	}

	objects := processOutput(c.RuntimeSession.Output.GetData(), imgWidth, imgHeight, c.IsYolo26)
	return objects, resizedImage, nil
}
/*
func (c *Client) Predict(imgRaw image.Image) ([]Object, *image.RGBA, error) {
	input, img_width, img_height, resizedImage := c.prepareInput(imgRaw)
	inputTensor := c.RuntimeSession.Input.GetData()

	// inTensor := modelSes.Input.GetData()
	copy(inputTensor, input)
	err := c.RuntimeSession.Session.Run()
	if err != nil {
		return nil, nil, fmt.Errorf("error running session: %w", err)
	}

	objects := processOutput(c.RuntimeSession.Output.GetData(), img_width, img_height, c.IsYolo26)
	return objects, resizedImage, nil
}
*/

func (c *Client) initSession() (ModelSession, error) {
	libDir := filepath.Dir(c.LibPath)
	if runtime.GOOS == "windows" {
		_ = os.Setenv("PATH", libDir+";"+os.Getenv("PATH"))
	} else if runtime.GOOS == "linux" && (c.EnableCuda || c.EnableOpenVINO) {
		ensureLinuxLibPath(libDir)
	}

	onnx.SetSharedLibraryPath(c.LibPath)
	if err := onnx.InitializeEnvironment(); err != nil {
		return ModelSession{}, fmt.Errorf("error initializing onnx environment: %w", err)
	}
    
	options, e := onnx.NewSessionOptions()
	if e != nil {
		return ModelSession{}, fmt.Errorf("error creating session options: %w", e)
	}
	defer options.Destroy()

	threads := runtime.NumCPU() / 2
    if runtime.GOOS == "windows" && threads > 4 {
		threads = 4
	}
	if threads < 1 {
		threads = 1
	}
	if err := options.SetIntraOpNumThreads(threads); err != nil {
		return ModelSession{}, fmt.Errorf("error setting intra-op threads: %w", err)
	}

	switch {
	case c.EnableCoreMl:
		err := options.AppendExecutionProviderCoreML(0)
		if err != nil {
			return ModelSession{}, err
		}

	case c.EnableDirectML:
		if err := options.AppendExecutionProviderDirectML(c.OnnxGPUDeviceID); err != nil {
			return ModelSession{}, fmt.Errorf("error appending DirectML execution provider: %w", err)
		}

	case c.EnableOpenVINO:
		ovDevice := "AUTO:GPU,CPU"
        if runtime.GOOS == "linux" {
			if _, err := os.Stat("/dev/dri/renderD128"); err != nil {
				ovDevice = "CPU"
			}
		}
		if c.OnnxGPUDeviceID == -2 {
			ovDevice = "CPU"
		} else if c.OnnxGPUDeviceID >= 0 {
			ovDevice = fmt.Sprintf("GPU.%d", c.OnnxGPUDeviceID)
		}

		cacheDir := filepath.Join(filepath.Dir(c.ModelPath), "ov_cache")
		_ = os.MkdirAll(cacheDir, 0755)

		if err := options.AppendExecutionProviderOpenVINO(map[string]string{
			"device_type": ovDevice,
			"precision":   "FP32",
			"cache_dir":   cacheDir,
		}); err != nil {
			return ModelSession{}, fmt.Errorf("error appending OpenVINO execution provider: %w", err)
		}

	case c.EnableCuda:
		cudaOptions, err := onnx.NewCUDAProviderOptions()
		if err != nil {
			return ModelSession{}, fmt.Errorf("error creating CUDA provider options: %w", err)
		}
		defer cudaOptions.Destroy()

		err = cudaOptions.Update(map[string]string{"device_id": fmt.Sprintf("%d", c.OnnxGPUDeviceID)})
		if err != nil {
			return ModelSession{}, fmt.Errorf("error updating CUDA provider options: %w", err)
		}

		if err := options.AppendExecutionProviderCUDA(cudaOptions); err != nil {
			return ModelSession{}, fmt.Errorf("error appending CUDA execution provider: %w", err)
		}
	}

	// Create and prepare a blank image
	blankImage := CreateBlankImage(c.ModelWidth, c.ModelHeight)
	input := make([]float32, c.ModelWidth*c.ModelHeight*3)
	c.prepareInputInto(blankImage, input)
    /*
	blankImage := CreateBlankImage(c.ModelWidth, c.ModelHeight)
	input, _, _, _ := c.prepareInput(blankImage)
    */

    inputShape := onnx.NewShape(1, 3, int64(c.ModelHeight), int64(c.ModelWidth))
	inputTensor, err := onnx.NewTensor(inputShape, input)
	if err != nil {
		return ModelSession{}, fmt.Errorf("error creating input tensor: %w", err)
	}

    var outputShape onnx.Shape
	if c.IsYolo26 {
		outputShape = onnx.NewShape(1, 300, 6)
	} else {
		outputShape = onnx.NewShape(1, 84, 8400)
	}

	outputTensor, err := onnx.NewEmptyTensor[float32](outputShape)
	if err != nil {
		return ModelSession{}, fmt.Errorf("error creating output tensor: %w", err)
	}
    
	// Try standard Ultralytics output name ("output0") first, then fall back to "output" and "predictions"
	var session *onnx.AdvancedSession
	for _, outName := range []string{"output0", "output", "predictions"} {
		session, err = onnx.NewAdvancedSession(c.ModelPath,
			[]string{"images"}, []string{outName},
			[]onnx.ArbitraryTensor{inputTensor}, []onnx.ArbitraryTensor{outputTensor}, options)
		if err != nil {
			continue
		}

		// Force ONNX Runtime to validate the output tensor name during Init
		if err = session.Run(); err == nil {
			break
		}
		session.Destroy()
		session = nil
	}
	if err != nil || session == nil {
		inputTensor.Destroy()
		outputTensor.Destroy()
		return ModelSession{}, fmt.Errorf("error creating/validating ONNX session: %w", err)
	}

	return ModelSession{
		Session: session,
		Input:   inputTensor,
		Output:  outputTensor,
	}, nil
}

/*
func (c *Client) prepareInput(imageObj image.Image) ([]float32, int64, int64, *image.RGBA) {
	// Get the original image size
	imageSize := imageObj.Bounds().Size()
	imageWidth, imageHeight := int64(imageSize.X), int64(imageSize.Y)

	// Calculate new dimensions to preserve aspect ratio
	ratio := math.Min(float64(c.ModelWidth)/float64(imageWidth), float64(c.ModelHeight)/float64(imageHeight))
	newWidth := int(float64(imageWidth) * ratio)
	newHeight := int(float64(imageHeight) * ratio)

	// Create a new image with the model dimensions and fill it with a black background
	paddedImage := image.NewRGBA(image.Rect(0, 0, c.ModelWidth, c.ModelHeight))
	black := color.RGBA{0, 0, 0, 255}
	draw.Draw(paddedImage, paddedImage.Bounds(), &image.Uniform{black}, image.Point{}, draw.Src)

	// Resize the original image
	resizedImage := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	draw.BiLinear.Scale(resizedImage, resizedImage.Bounds(), imageObj, imageObj.Bounds(), draw.Over, nil)

	// Calculate where to paste the resized image onto the black background
	dx := (c.ModelWidth - newWidth) / 2
	dy := (c.ModelHeight - newHeight) / 2

	rect := image.Rect(dx, dy, newWidth+dx, newHeight+dy)
	draw.Draw(paddedImage, rect, resizedImage, image.Point{0, 0}, draw.Over)

	// Initialize slice to store the final input, pre-allocate memory
	totalPixels := c.ModelWidth * c.ModelHeight
	inputArray := make([]float32, totalPixels*3)

	// Initialize a WaitGroup to track the completion of goroutines
	var wg sync.WaitGroup

	// Define number of goroutines to use
	numGoroutines := runtime.NumCPU()

	// Calculate rows per goroutine
	rowsPerGoroutine := c.ModelHeight / numGoroutines

	pix := paddedImage.Pix
	stride := paddedImage.Stride
	planeSize := c.ModelWidth * c.ModelHeight

	for i := 0; i < numGoroutines; i++ {
		// Calculate the start and end rows for this goroutine
		startY := i * rowsPerGoroutine
		endY := (i + 1) * rowsPerGoroutine
		if i == numGoroutines-1 {
			endY = c.ModelHeight
		}

		wg.Add(1)

		go func(startY, endY int) {
			defer wg.Done()

			for y := startY; y < endY; y++ {
				rowOffset := y * stride
				redRowIdx := y * c.ModelWidth
				for x := 0; x < c.ModelWidth; x++ {
					p := rowOffset + x*4
					redIdx := redRowIdx + x

					inputArray[redIdx] = float32(pix[p]) / 255.0
					inputArray[redIdx+planeSize] = float32(pix[p+1]) / 255.0
					inputArray[redIdx+2*planeSize] = float32(pix[p+2]) / 255.0
				}
			}
		}(startY, endY)
	}
	// Wait for all goroutines to complete
	wg.Wait()

	return inputArray, int64(c.ModelWidth), int64(c.ModelHeight), paddedImage
}
*/

func processOutput(output []float32, imgWidth, imgHeight int64, isYolo26 bool) []Object {
	objects := []Object{}

	if isYolo26 {
		// YOLO26 NMS-free output: [1, 300, 6] -> [x1, y1, x2, y2, confidence, class_id]
		for i := 0; i < 300; i++ {
			offset := i * 6
			probability := output[offset+4]

			if math.IsNaN(float64(probability)) || math.IsInf(float64(probability), 0) || probability < 0.5 {
				continue
			}

			classID := int(output[offset+5])
			if classID < 0 || classID >= len(Yolo_classes) {
				continue
			}

			x1 := output[offset+0] / 640.0 * float32(imgWidth)
			y1 := output[offset+1] / 640.0 * float32(imgHeight)
			x2 := output[offset+2] / 640.0 * float32(imgWidth)
			y2 := output[offset+3] / 640.0 * float32(imgHeight)

			objects = append(objects, Object{
				ClassName:  Yolo_classes[classID],
				ClassID:    classID,
				Confidence: probability,
				X1:         x1,
				Y1:         y1,
				X2:         x2,
				Y2:         y2,
			})
		}

		// Sort by confidence (NMS is already baked into the model)
		if len(objects) > 1 {
			sort.Slice(objects, func(i, j int) bool {
				return objects[i].Confidence > objects[j].Confidence
			})
		}
		return objects
        /*
		sort.Slice(objects, func(i, j int) bool {
			return objects[i].Confidence > objects[j].Confidence
		})
		return objects
        */
	}

	// --- Existing YOLOv8 / YOLO11 logic ([1, 84, 8400] + NMS) ---
	for idx := 0; idx < 8400; idx++ {
		classID, probability := 0, float32(0.0)
		for col := 0; col < 80; col++ {
			currentProb := output[8400*(col+4)+idx]
			if currentProb > probability {
				probability = currentProb
				classID = col
			}
		}

		if probability < 0.5 {
			continue
		}

		label := Yolo_classes[classID]

		xc, yc, w, h := output[idx], output[8400+idx], output[2*8400+idx], output[3*8400+idx]
		x1 := (xc - w/2) / 640 * float32(imgWidth)
		y1 := (yc - h/2) / 640 * float32(imgHeight)
		x2 := (xc + w/2) / 640 * float32(imgWidth)
		y2 := (yc + h/2) / 640 * float32(imgHeight)

		objects = append(objects, Object{ClassName: label, ClassID: classID, Confidence: probability, X1: x1, Y1: y1, X2: x2, Y2: y2})
	}

    if len(objects) > 1 {
        sort.Slice(objects, func(i, j int) bool {
            return objects[i].Confidence > objects[j].Confidence
        })
    }
    /*
	sort.Slice(objects, func(i, j int) bool {
		return objects[i].Confidence > objects[j].Confidence
	})
    */

	result := []Object{}
	for len(objects) > 0 {
		firstObject := objects[0]
		result = append(result, firstObject)
		tmp := []Object{}
		for _, object := range objects[1:] {
			if iou(firstObject, object) < 0.7 {
				tmp = append(tmp, object)
			}
		}
		objects = tmp
	}

	return result
}

func iou(box1, box2 Object) float64 {
	intersectArea := intersection(box1, box2)
	if intersectArea <= 0 {
		return 0
	}
	unionArea := union(box1, box2)
	if unionArea <= 0 {
		return 0
	}
	return intersectArea / unionArea
}

func union(box1, box2 Object) float64 {
	// Extract coordinates of the first rectangle
	rect1Left, rect1Bottom, rect1Right, rect1Top := box1.X1, box1.Y1, box1.X2, box1.Y2

	// Extract coordinates of the second rectangle
	rect2Left, rect2Bottom, rect2Right, rect2Top := box2.X1, box2.Y1, box2.X2, box2.Y2

	// Calculate area of the first rectangle
	rect1Area := (float64(rect1Right) - float64(rect1Left)) * (float64(rect1Top) - float64(rect1Bottom))

	// Calculate area of the second rectangle
	rect2Area := (float64(rect2Right) - float64(rect2Left)) * (float64(rect2Top) - float64(rect2Bottom))

	// Use the intersection function to calculate the area of overlap between the two rectangles
	intersectArea := intersection(box1, box2)

	// The union of two rectangles is the sum of their areas minus the area of their overlap
	return rect1Area + rect2Area - intersectArea
}

func intersection(box1, box2 Object) float64 {
	// Extracting the coordinates of the first box
	firstBoxX1, firstBoxY1, firstBoxX2, firstBoxY2 := box1.X1, box1.Y1, box1.X2, box1.Y2

	// Extracting the coordinates of the second box
	secondBoxX1, secondBoxY1, secondBoxX2, secondBoxY2 := box2.X1, box2.Y1, box2.X2, box2.Y2

	// Calculating the x coordinate of the left side of the intersection
	intersectX1 := math.Max(float64(firstBoxX1), float64(secondBoxX1))

	// Calculating the y coordinate of the bottom side of the intersection
	intersectY1 := math.Max(float64(firstBoxY1), float64(secondBoxY1))

	// Calculating the x coordinate of the right side of the intersection
	intersectX2 := math.Min(float64(firstBoxX2), float64(secondBoxX2))

	// Calculating the y coordinate of the top side of the intersection
	intersectY2 := math.Min(float64(firstBoxY2), float64(secondBoxY2))

	// If there is no intersection, return 0
	if intersectX2 < intersectX1 || intersectY2 < intersectY1 {
		return 0
	}

	// Calculating and returning the area of the intersection
	return (intersectX2 - intersectX1) * (intersectY2 - intersectY1)
}

// Array of YOLOv8 class labels
var Yolo_classes = []string{
	"person", "bicycle", "car", "motorcycle", "airplane", "bus", "train", "truck", "boat",
	"traffic light", "fire hydrant", "stop sign", "parking meter", "bench", "bird", "cat", "dog", "horse",
	"sheep", "cow", "elephant", "bear", "zebra", "giraffe", "backpack", "umbrella", "handbag", "tie",
	"suitcase", "frisbee", "skis", "snowboard", "sports ball", "kite", "baseball bat", "baseball glove",
	"skateboard", "surfboard", "tennis racket", "bottle", "wine glass", "cup", "fork", "knife", "spoon",
	"bowl", "banana", "apple", "sandwich", "orange", "broccoli", "carrot", "hot dog", "pizza", "donut",
	"cake", "chair", "couch", "potted plant", "bed", "dining table", "toilet", "tv", "laptop", "mouse",
	"remote", "keyboard", "cell phone", "microwave", "oven", "toaster", "sink", "refrigerator", "book",
	"clock", "vase", "scissors", "teddy bear", "hair drier", "toothbrush",
}

func (c *Client) Close() {
	c.RuntimeSession.Session.Destroy() // Cleanup session
	c.RuntimeSession.Input.Destroy()   // Cleanup input
	c.RuntimeSession.Output.Destroy()  // Cleanup output
}

func CreateBlankImage(width, height int) image.Image {
	// Create a new blank image with the given dimensions
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill the image with the background color
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{0, 0, 0, 0})
		}
	}

	return img
}

// ***** Helper Functions *****

// DrawRectangle draws a rectangle on an image
func DrawRectangle(img *image.RGBA, rect image.Rectangle, col color.Color, thickness int) {
	for i := 0; i < thickness; i++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			for y := rect.Min.Y + i; y < rect.Min.Y+i+1; y++ {
				img.Set(x, y, col) // Top border
			}
			for y := rect.Max.Y - i - 1; y < rect.Max.Y-i; y++ {
				img.Set(x, y, col) // Bottom border
			}
		}
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X + i; x < rect.Min.X+i+1; x++ {
				img.Set(x, y, col) // Left border
			}
			for x := rect.Max.X - i - 1; x < rect.Max.X-i; x++ {
				img.Set(x, y, col) // Right border
			}
		}
	}
}

// ConvertToRGBA converts an image.Image to *image.RGBA
func ConvertToRGBA(img image.Image) *image.RGBA {
	// Create a new RGBA image with the same dimensions
	rgba := image.NewRGBA(img.Bounds())

	// Draw the original image onto the new RGBA image
	draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)

	return rgba
}

// AddLabelWithTTF adds a label to an image using a TrueType font
func AddLabelWithTTF(img draw.Image, text string, pt image.Point, textColor color.Color, fontSize float64) {
	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(getCachedFont())
	c.SetFontSize(fontSize)
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.NewUniform(textColor))

	_, err := c.DrawString(text, fixed.Point26_6{
		X: fixed.I(pt.X),
		Y: fixed.I(pt.Y),
	})
	if err != nil {
		log.Printf("Error drawing string: %v", err)
	}
}
/*
func AddLabelWithTTF(img draw.Image, text string, pt image.Point, textColor color.Color, fontSize float64) {
	fontBytes, err := fonts.ReadFile("fonts/Changes.ttf")
	if err != nil {
		panic(err)
	}

	font, err := freetype.ParseFont(fontBytes)
	if err != nil {
		panic(err)
	}
	// Set up the freetype context to draw the text
	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(font)
	c.SetFontSize(fontSize)
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.NewUniform(textColor))

	// Draw the text
	_, err = c.DrawString(text, fixed.Point26_6{
		X: fixed.I(pt.X),
		Y: fixed.I(pt.Y),
	})
	if err != nil {
		log.Printf("Error drawing string: %v", err)
	}
}
*/

// SaveJPEG saves an image to a JPEG file
func SaveJPEG(filename string, img *image.RGBA, quality int) {
	file, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	options := &jpeg.Options{Quality: quality} // Quality ranges from 1 to 100
	err = jpeg.Encode(file, img, options)
	if err != nil {
		panic(err)
	}
}

// SavePNG saves an image to a PNG file
func SavePNG(filename string, img *image.RGBA) {
	file, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	err = png.Encode(file, img)
	if err != nil {
		panic(err)
	}
}

// loadImage loads an image from a file. The image type can be either PNG or JPEG.
func LoadImage(filename string) (image.Image, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Automatically detect the file format (JPEG, PNG, etc.)
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// GetImageDimensions returns the width and height of an image
func GetImageDimensions(imageObj image.Image) (int, int) {
	bounds := imageObj.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y
	return width, height
}

// RemovePadding removes padding from the padded image and returns it to the original dimensions
func RemovePadding(paddedImage *image.RGBA, originalWidth, originalHeight int) *image.RGBA {
	// Calculate the ratio used for padding
	ratio := math.Min(float64(paddedImage.Bounds().Dx())/float64(originalWidth), float64(paddedImage.Bounds().Dy())/float64(originalHeight))
	newWidth := int(float64(originalWidth) * ratio)
	newHeight := int(float64(originalHeight) * ratio)

	// Calculate the location where the original image starts and ends within the padded image
	dx := (paddedImage.Bounds().Dx() - newWidth) / 2
	dy := (paddedImage.Bounds().Dy() - newHeight) / 2
	rect := image.Rect(dx, dy, newWidth+dx, newHeight+dy)

	// Create a new image to hold the unpadded version
	unpaddedImage := image.NewRGBA(image.Rect(0, 0, originalWidth, originalHeight))

	// Resize the section of the padded image that corresponds to the original image
	draw.CatmullRom.Scale(unpaddedImage, unpaddedImage.Bounds(), paddedImage.SubImage(rect), rect, draw.Over, nil)

	return unpaddedImage
}
