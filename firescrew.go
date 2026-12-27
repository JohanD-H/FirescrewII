package main

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"mime/multipart"
	_ "net/http/pprof"
	"runtime"

	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"io"
	"io/fs"
	"log"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
    "sync/atomic"
	"syscall"
	"time"

	"github.com/8ff/firescrew/pkg/firescrewServe"
	"github.com/8ff/tuna"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/goki/freetype"
	"github.com/goki/freetype/truetype"

	ob "github.com/8ff/firescrew/pkg/objectPredict"
	"github.com/8ff/prettyTimer"
	"github.com/hybridgroup/mjpeg"
)

var Version string

var gifSliceMutex sync.Mutex
var gifSlice []image.RGBA

//go:embed assets/fonts/Changes.ttf
var assetsFs embed.FS

var everyNthFrame = 1         // Process every Nth frame, 1 = every frame
var interenceAvgInterval = 10 // Frames to average inference time over

var stream *mjpeg.Stream

var logLevels = map[string]int{
	"error":   1,
	"warning": 2,
	"event":   3,
	"notice":  4,
	"info":    5,
	"debug":   6,
}

type LogLevel string

type FlexInt int

func (fi *FlexInt) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" || trimmed == `""` {
		*fi = 0
		return nil
	}

	// Try standard JSON number first (e.g., 2, -1)
	var num int
	if err := json.Unmarshal(data, &num); err == nil {
		*fi = FlexInt(num)
		return nil
	}

	// Fall back to quoted string (e.g., "2", "-1", or "")
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return fmt.Errorf("expected integer or numeric string: %w", err)
	}

	str = strings.TrimSpace(str)
	if str == "" {
		*fi = 0
		return nil
	}

	parsed, err := strconv.Atoi(str)
	if err != nil {
		return fmt.Errorf("invalid integer string %q: %w", str, err)
	}
	*fi = FlexInt(parsed)
	return nil
}


type Prediction struct {
	Object     int       `json:"object"`
	ClassName  string    `json:"class_name"`
	Box        []float32 `json:"box"`
	Top        int       `json:"top"`
	Bottom     int       `json:"bottom"`
	Left       int       `json:"left"`
	Right      int       `json:"right"`
	Confidence float32   `json:"confidence"`
	Took       float64   `json:"took"`
}

type Config struct {
	CameraName                    string            `json:"cameraName"`
	PrintDebug                    LogLevel          `json:"printDebug"`
	StatisticsInterval            FlexInt           `json:"statisticsInterval"`
	StatisticsScript              string            `json:"statisticsScript"`
	DeviceUrl                     string            `json:"deviceUrl"`
	LoStreamParamBypass           StreamParams      `json:"loStreamParamBypass"`
	HiResDeviceUrl                string            `json:"hiResDeviceUrl"`
	HiStreamParamBypass           StreamParams      `json:"hiStreamParamBypass"`
	PixelMotionAreaThreshold      float64           `json:"pixelMotionAreaThreshold"`
	ObjectCenterMovementThreshold float64           `json:"objectCenterMovementThreshold"`
	ObjectAreaThreshold           float64           `json:"objectAreaThreshold"`
//	StreamDrawIgnoredAreas        bool              `json:"streamDrawIgnoredAreas"`
	IgnoreAreasClasses            []IgnoreAreaClass `json:"ignoreAreasClasses"`
//	EnableOutputStream            bool              `json:"enableOutputStream"`
//	OutputStreamAddr              string            `json:"outputStreamAddr"`
	Motion                        struct {
        EveryNthFrame             FlexInt           `json:"everyNthFrame"`
		OnnxModel                 string            `json:"onnxModel"`
        OnnxModelsDir             string            `json:"onnxModelsDir"`
        OnnxLibDir                string            `json:"onnxLibDir"`
		OnnxEnableCoreMl          bool              `json:"onnxEnableCoreMl"`
        OnnxEnableCuda            bool              `json:"onnxEnableCuda"`
        OnnxEnableDirectML        bool              `json:"onnxEnableDirectML"`
        OnnxGPUDeviceID           FlexInt           `json:"onnxGPUDeviceID"`
		EmbeddedObjectScript      string            `json:"EmbeddedObjectScript"`
        OnnxScriptModel           string            `json:"onnxScriptModel"`
        OnnxEnableOpenVINO        bool              `json:"onnxEnableOpenVINO"`
        OnnxEnableWebGPU          bool              `json:"onnxEnableWebGPU"`
		PythonPath                string            `json:"pythonPath"`
		ConfidenceMinThreshold    float64           `json:"confidenceMinThreshold"`
		LookForClasses            []string          `json:"lookForClasses"`
		NetworkObjectDetectServer string            `json:"networkObjectDetectServer"`
		EventGap                  FlexInt           `json:"eventGap"`
		PrebufferSeconds          FlexInt           `json:"prebufferSeconds"`
	} `json:"motion"`
	Video struct {
		HiResPath                 string            `json:"hiResPath"`
		RecodeTsToMp4             bool              `json:"recodeTsToMp4"`
		OnlyRemuxMp4              bool              `json:"onlyRemuxMp4"`
        EnableWebUI               bool              `json:"enableWebUI"`
		WebUIAddr                 string            `json:"webUIAddr"`
        WebUIDir                  string            `json:"webUIDir"`
        LoStreamFrameDivisor      FlexInt           `json:"loStreamFrameDivisor"`
	} `json:"video"`
	Storage_Purge struct {
		IsActive                  *bool             `json:"isActive"`       // True/False, default true
		RepeatEvery               string            `json:"repeatEvery"`    // day, week, month, year (default: week)
		PurgeDay                  string            `json:"purgeDay"`       // sunday..saturday (default: sunday, used when repeatEvery is "week")
		RepeatTime                string            `json:"repeatTime"`     // HH:MM (24-hour format, default: 00:15)
		RetentionDays             FlexInt           `json:"retentionDays"`  // How many days to save (default: 7)
		TargetFolder              string            `json:"targetFolder"`   // Directory to purge (default: video.hiResPath)
		PurgeRoutine              string            `json:"purgeRoutine"`   // Optional external script (.ps1/.sh); if empty, Go purges natively
	} `json:"purge"`
	Events struct {
		Mqtt struct {
			Host                  string            `json:"host"`
			Port                  int               `json:"port"`
			User                  string            `json:"user"`
			Pass                  string            `json:"password"`
			Topic                 string            `json:"topic"`
		}
		Slack struct {
			Url                   string            `json:"url"`
		}
		ScriptPath                string            `json:"scriptPath"`
		Webhook                   string            `json:"webhookUrl"`
	} `json:"events"`
	Notifications struct {
		EnablePushoverAlerts      bool              `json:"enablePushoverAlerts"`
		PushoverAppToken          string            `json:"pushoverAppToken"`
		PushoverUserKey           string            `json:"pushoverUserKey"`
	} `json:"notifications"`
}

type StreamParams struct {
	Width  int
	Height int
	FPS    float64
}

type InferenceStats struct {
	Avg float64
	Min float64
	Max float64
}

type StatCounters struct {
	InferenceCount    int
	InferenceSumMs    float64
	InferenceMinMs    float64
	InferenceMaxMs    float64
	InferenceWarnings int
	StreamRestarts    int
	FramesProcessed   int
	ObjectsDetected   int
	MotionEvents      int
	PurgedFiles       int
}

type RuntimeStats struct {
	mu                     sync.Mutex
	StartTime              time.Time
	Interval               StatCounters
	Total                  StatCounters
}

type RuntimeConfig struct {
	MotionTriggeredLast   time.Time `json:"motionTriggredLast"`
	MotionTriggered       bool      `json:"motionTriggered"`
	HiResControlChannel   chan RecordMsg
	MotionVideo           VideoMetadata
	MotionMutex           *sync.Mutex
	TextFont              *truetype.Font
	LoResStreamParams     StreamParams
	HiResStreamParams     StreamParams
	objectPredictConn     net.Conn
	modelReady            bool
	ObjectPredictClient   *ob.Client
	CodecName             string
	LastDispatchedEventID string
	ActiveEventDispatched bool
	EveryNthFrame         int
	LoStreamFrameDivisor  int
    StatisticsInterval    int
	Statistics            RuntimeStats
}

type IgnoreAreaClass struct {
	Class       []string    `json:"class"`
	Name        string      `json:"name"`
	Coordinates string      `json:"coordinates"`
	Top         int         `json:"top"`
	Bottom      int         `json:"bottom"`
	Left        int         `json:"left"`
	Right       int         `json:"right"`
}

type ControlCommand struct {
	StartRecording bool
	Filename       string
}

type TrackedObject struct {
	BBox       image.Rectangle
	Center     image.Point
	Area       float64
	LastMoved  time.Time
	Class      string
	Confidence float32
}

type VideoMetadata struct {
	ID           string
	MotionStart  time.Time
	MotionEnd    time.Time
	Objects      []TrackedObject
	RecodedToMp4 bool
	Snapshots    []string
	VideoFile    string
	CameraName   string
}

type Event struct {
	Type                string          `json:"type"`
	Timestamp           time.Time       `json:"timestamp"`
	ID                  string          `json:"id,omitempty"`
	EventID             string          `json:"event_id,omitempty"`
	CameraName          string          `json:"camera_name,omitempty"`
	MotionTriggeredLast *time.Time      `json:"motion_triggered_last,omitempty"`
	MotionStart         *time.Time      `json:"motion_start,omitempty"`
	MotionEnd           *time.Time      `json:"motion_end,omitempty"`
	Objects             []TrackedObject `json:"objects,omitempty"`
	PredictedObjects    []Prediction    `json:"predicted_objects,omitempty"`
	RecodedToMp4        bool            `json:"recoded_to_mp4,omitempty"`
	Snapshots           []string        `json:"snapshots,omitempty"`
	VideoFile           string          `json:"video_file,omitempty"`
	MetadataPath        string          `json:"metadata_path,omitempty"`
	InferenceAvg        float64         `json:"inference_avg,omitempty"`
	InferenceMin        float64         `json:"inference_min,omitempty"`
	InferenceMax        float64         `json:"inference_max,omitempty"`
	Ceiling             int             `json:"ceiling,omitempty"`
	FramesProcessed     int             `json:"frames_processed,omitempty"`
	InferenceCount      int             `json:"inference_count,omitempty"`
	ObjectsDetected     int             `json:"objects_detected,omitempty"`
	MotionEvents        int             `json:"motion_events,omitempty"`
	InferenceWarnings   int             `json:"inference_warnings,omitempty"`
	StreamRestarts      int             `json:"stream_restarts,omitempty"`
	UptimeSeconds       int64           `json:"uptime_seconds,omitempty"`
	TotalFrames         int             `json:"total_frames,omitempty"`
	TotalInferences     int             `json:"total_inferences,omitempty"`
	TotalObjects        int             `json:"total_objects,omitempty"`
	TotalMotionEvents   int             `json:"total_motion_events,omitempty"`
	TotalWarnings       int             `json:"total_warnings,omitempty"`
	TotalRestarts       int             `json:"total_restarts,omitempty"`
    PurgedFilesCount    int             `json:"purged_files_count,omitempty"`
	PurgedFiles         int             `json:"purged_files,omitempty"`
	TotalPurgedFiles    int             `json:"total_purged_files,omitempty"`

}

var lastPositions = []TrackedObject{}
var globalConfig Config
var runtimeConfig RuntimeConfig

var predictFrameCounter int

type Frame struct {
	Data [][]byte
	Pts  time.Duration
}

type FrameMsg struct {
	Frame image.Image
	Error string
	// Exited   bool
	ExitCode int
}

type StreamInfo struct {
	Streams []struct {
		Width      int     `json:"width"`
		Height     int     `json:"height"`
		CodecType  string  `json:"codec_type"`
		CodecName  string  `json:"codec_name"`
		RFrameRate float64 `json:"-"`
	} `json:"streams"`
}

// RecordMsg struct to control recording
type RecordMsg struct {
	Record   bool
	Filename string
}

var latestRawFrameMu sync.RWMutex
var latestRawFrameJPEG []byte
var activeStreamViewers atomic.Int32

func (l *LogLevel) UnmarshalJSON(data []byte) error {
	// Check for legacy boolean values first
	var b bool
	if err := json.Unmarshal(data, &b); err == nil {
		if b {
			*l = "debug" // true maps to showing all logs
		} else {
			*l = "error" // false maps to default (errors only)
		}
		return nil
	}

	// Otherwise, unmarshal as a normal string
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("printDebug must be a log level string or boolean: %w", err)
	}
	*l = LogLevel(s)
	return nil
}

func (s *RuntimeStats) RecordPurgedFiles(count int) {
	if count <= 0 {
		return
	}
	s.mu.Lock()
	s.Interval.PurgedFiles += count
	s.Total.PurgedFiles += count
	s.mu.Unlock()
}

func (s *RuntimeStats) SetTotalPurgedFiles(total int) {
	if total < 0 {
		return
	}
	s.mu.Lock()
	if total > s.Total.PurgedFiles {
		s.Interval.PurgedFiles += (total - s.Total.PurgedFiles)
	}
	s.Total.PurgedFiles = total
	s.mu.Unlock()
}

func (s *RuntimeStats) RecordFrame() {
	s.mu.Lock()
	s.Interval.FramesProcessed++
	s.Total.FramesProcessed++
	s.mu.Unlock()
}

func (s *RuntimeStats) RecordInference(tookMs float64, warning bool, detectedCount int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Update 1-minute interval stats
	if s.Interval.InferenceCount == 0 || tookMs < s.Interval.InferenceMinMs {
		s.Interval.InferenceMinMs = tookMs
	}
	if tookMs > s.Interval.InferenceMaxMs {
		s.Interval.InferenceMaxMs = tookMs
	}
	s.Interval.InferenceSumMs += tookMs
	s.Interval.InferenceCount++
	s.Interval.ObjectsDetected += detectedCount

	// Update lifetime total stats
	if s.Total.InferenceCount == 0 || tookMs < s.Total.InferenceMinMs {
		s.Total.InferenceMinMs = tookMs
	}
	if tookMs > s.Total.InferenceMaxMs {
		s.Total.InferenceMaxMs = tookMs
	}
	s.Total.InferenceSumMs += tookMs
	s.Total.InferenceCount++
	s.Total.ObjectsDetected += detectedCount

	if warning {
		s.Interval.InferenceWarnings++
		s.Total.InferenceWarnings++
	}
}

func (s *RuntimeStats) RecordStreamRestart() {
	s.mu.Lock()
	s.Interval.StreamRestarts++
	s.Total.StreamRestarts++
	s.mu.Unlock()
}

func (s *RuntimeStats) RecordMotionEvent() {
	s.mu.Lock()
	s.Interval.MotionEvents++
	s.Total.MotionEvents++
	s.mu.Unlock()
}

func normalizeScriptPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)

	if runtime.GOOS == "windows" && (strings.EqualFold(ext, ".sh") || strings.EqualFold(ext, ".xx") || ext == "") {
		return base + ".ps1"
	} else if runtime.GOOS != "windows" && (strings.EqualFold(ext, ".ps1") || strings.EqualFold(ext, ".xx") || ext == "") {
		return base + ".sh"
	}
	return p
}

func byteOffsetToLineCol(data []byte, offset int64) (int, int) {
	if offset <= 0 {
		return 1, 1
	}
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}

	line := 1
	col := 1
	for _, b := range data[:offset-1] {
		if b == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

// resolveAssetPath looks for a path on disk in the following order:
// 1. Exact path as provided (absolute or relative to current working directory)
// 2. Inside "./assets/" relative to current working directory
// 3. Exact path relative to the firescrew binary's directory
// 4. Inside "<binary_dir>/assets/"
func resolveAssetPath(target string) (string, error) {
	// 1. Direct path as given
	if _, err := os.Stat(target); err == nil {
		return target, nil
	}

	// 2. "./assets/<target>" in current working directory
	cwdAsset := filepath.Join("assets", target)
	if _, err := os.Stat(cwdAsset); err == nil {
		return cwdAsset, nil
	}

	// Resolve the executable's directory (following symlinks if installed in /usr/local/bin)
	if exePath, err := os.Executable(); err == nil {
		if realExe, err := filepath.EvalSymlinks(exePath); err == nil {
			exePath = realExe
		}
		exeDir := filepath.Dir(exePath)

		// 3. "<binary_dir>/<target>"
		exeDirect := filepath.Join(exeDir, target)
		if _, err := os.Stat(exeDirect); err == nil {
			return exeDirect, nil
		}

		// 4. "<binary_dir>/assets/<target>"
		exeAsset := filepath.Join(exeDir, "assets", target)
		if _, err := os.Stat(exeAsset); err == nil {
			return exeAsset, nil
		}
	}

	return "", fmt.Errorf("file '%s' not found in working directory or binary directory", target)
}

func purgeStorageNative(targetFolder string, retentionDays int) (int, error) {
	if _, err := os.Stat(targetFolder); err != nil {
		return 0, fmt.Errorf("target folder '%s' not accessible: %w", targetFolder, err)
	}

	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	deletedCount := 0

	err := filepath.WalkDir(targetFolder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			Log("warning", fmt.Sprintf("Storage purge walk warning on '%s': %v", path, err))
			return nil
		}
		if d.IsDir() {
			return nil
		}

		name := d.Name()
		if !strings.HasPrefix(name, "clip_") && !strings.HasPrefix(name, "meta_") && !strings.HasPrefix(name, "snap_") {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		if info.ModTime().Before(cutoff) {
			if rmErr := os.Remove(path); rmErr != nil {
				Log("warning", fmt.Sprintf("Failed to delete expired file '%s': %v", path, rmErr))
			} else {
				deletedCount++
			}
		}
		return nil
	})

	return deletedCount, err
}

func runExternalPurgeRoutine(scriptPath, targetFolder string, retentionDays int) {
	payload, _ := json.Marshal(map[string]any{
		"type":           "storage_purge",
		"timestamp":      time.Now(),
		"camera_name":    globalConfig.CameraName,
		"target_folder":  targetFolder,
		"retention_days": retentionDays,
	})

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	} else if strings.EqualFold(filepath.Ext(scriptPath), ".sh") {
		cmd = exec.Command("/bin/bash", scriptPath)
	} else {
		cmd = exec.Command(scriptPath)
	}

	cmd.Stderr = os.Stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		Log("error", fmt.Sprintf("Failed to open stdout pipe for purgeRoutine: %v", err))
		return
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		Log("error", fmt.Sprintf("Failed to open stdin pipe for purgeRoutine: %v", err))
		return
	}

	go func() {
		defer stdin.Close()
		_, _ = stdin.Write(payload)
	}()

	if err := cmd.Start(); err != nil {
		Log("error", fmt.Sprintf("Failed to start purgeRoutine '%s': %v", scriptPath, err))
		return
	}

	var purgedThisRun int
	var reportedPurged bool

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line) // Preserve normal script stdout forwarding

		trimmed := strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(trimmed, "[PURGED_COUNT]"); ok {
			if count, err := strconv.Atoi(strings.TrimSpace(after)); err == nil {
				runtimeConfig.Statistics.RecordPurgedFiles(count)
				purgedThisRun += count
				reportedPurged = true
			} else {
				Log("warning", fmt.Sprintf("Invalid [PURGED_COUNT] value in purgeRoutine output: %q", trimmed))
			}
		} else if after, ok := strings.CutPrefix(trimmed, "[TOTAL_PURGED_COUNT]"); ok {
			if total, err := strconv.Atoi(strings.TrimSpace(after)); err == nil {
				runtimeConfig.Statistics.SetTotalPurgedFiles(total)
				purgedThisRun = total
				reportedPurged = true
			} else {
				Log("warning", fmt.Sprintf("Invalid [TOTAL_PURGED_COUNT] value in purgeRoutine output: %q", trimmed))
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		Log("error", fmt.Sprintf("purgeRoutine '%s' exited with error: %v", scriptPath, err))
		return
	}

	if reportedPurged {
		go eventHandler("storage_purge", Event{
			Type:             "storage_purge",
			CameraName:       globalConfig.CameraName,
			PurgedFilesCount: purgedThisRun,
		})
	}
}

func nextPurgeRun(now time.Time, repeatEvery, purgeDay, repeatTime string) time.Time {
	parsed, _ := time.Parse("15:04", repeatTime)
	hour, min := parsed.Hour(), parsed.Minute()

	next := time.Date(now.Year(), now.Month(), now.Day(), hour, min, 0, 0, now.Location())

	switch repeatEvery {
	case "day":
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
	case "week":
		targetDay, _ := parseWeekday(purgeDay)
		daysUntil := (int(targetDay) - int(now.Weekday()) + 7) % 7
		next = next.AddDate(0, 0, daysUntil)
		if !next.After(now) {
			next = next.AddDate(0, 0, 7)
		}
	case "month":
		next = time.Date(now.Year(), now.Month(), 1, hour, min, 0, 0, now.Location())
		if !next.After(now) {
			next = next.AddDate(0, 1, 0)
		}
	case "year":
		next = time.Date(now.Year(), time.January, 1, hour, min, 0, 0, now.Location())
		if !next.After(now) {
			next = next.AddDate(1, 0, 0)
		}
	}

	return next
}

func startStoragePurgeScheduler() {
	if globalConfig.Storage_Purge.IsActive == nil || !*globalConfig.Storage_Purge.IsActive {
		Log("info", "Storage Purge scheduler is disabled.")
		return
	}

	go func() {
		for {
			now := time.Now()
			nextRun := nextPurgeRun(now, globalConfig.Storage_Purge.RepeatEvery, globalConfig.Storage_Purge.PurgeDay, globalConfig.Storage_Purge.RepeatTime)
			waitDuration := time.Until(nextRun)

			mode := "built-in"
			if globalConfig.Storage_Purge.PurgeRoutine != "" {
				mode = globalConfig.Storage_Purge.PurgeRoutine
			}

			Log("info", fmt.Sprintf("Next storage purge scheduled for %s (in %s, retention: %d days, mode: %s)",
				nextRun.Format("2006-01-02 15:04:05"), waitDuration.Round(time.Second), globalConfig.Storage_Purge.RetentionDays, mode))

			timer := time.NewTimer(waitDuration)
			<-timer.C

			target := globalConfig.Storage_Purge.TargetFolder
			days := int(globalConfig.Storage_Purge.RetentionDays)

			if globalConfig.Storage_Purge.PurgeRoutine != "" {
				Log("notice", fmt.Sprintf("Delegating scheduled storage purge to '%s' (retention: %d days, path: %s)",
					globalConfig.Storage_Purge.PurgeRoutine, days, target))
				runExternalPurgeRoutine(globalConfig.Storage_Purge.PurgeRoutine, target, days)
			} else {
				Log("notice", fmt.Sprintf("Running built-in storage purge (retention: %d days, path: %s)", days, target))
				deleted, err := purgeStorageNative(target, days)
				if err != nil {
					Log("error", fmt.Sprintf("Built-in storage purge failed: %v", err))
				} else {
					Log("notice", fmt.Sprintf("Built-in storage purge complete: removed %d expired file(s).", deleted))
                    runtimeConfig.Statistics.RecordPurgedFiles(deleted)
					go eventHandler("storage_purge", Event{
						Type:             "storage_purge",
						CameraName:       globalConfig.CameraName,
						PurgedFilesCount: deleted,
					})
				}
			}
		}
	}()
}

func parseWeekday(dayStr string) (time.Weekday, error) {
	switch strings.ToLower(strings.TrimSpace(dayStr)) {
	case "", "sunday", "sun":
		return time.Sunday, nil
	case "monday", "mon":
		return time.Monday, nil
	case "tuesday", "tue":
		return time.Tuesday, nil
	case "wednesday", "wed":
		return time.Wednesday, nil
	case "thursday", "thu":
		return time.Thursday, nil
	case "friday", "fri":
		return time.Friday, nil
	case "saturday", "sat":
		return time.Saturday, nil
	default:
		return time.Sunday, fmt.Errorf("invalid purgeDay '%s' (must be sunday through saturday)", dayStr)
	}
}

func runExternalScript(scriptPath string, payload []byte) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	} else if strings.EqualFold(filepath.Ext(scriptPath), ".sh") {
		cmd = exec.Command("/bin/bash", scriptPath)
	} else {
		cmd = exec.Command(scriptPath)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		Log("error", fmt.Sprintf("Failed to open stdin pipe for '%s': %v", scriptPath, err))
		return
	}

	go func() {
		defer stdin.Close()
		if _, err := stdin.Write(payload); err != nil {
			Log("error", fmt.Sprintf("Failed to write JSON to '%s': %v", scriptPath, err))
		}
	}()

	if err := cmd.Start(); err != nil {
		Log("error", fmt.Sprintf("Failed to start script '%s': %v", scriptPath, err))
		return
	}

	if err := cmd.Wait(); err != nil {
		Log("error", fmt.Sprintf("Script '%s' exited with error: %v", scriptPath, err))
	}
}

func readConfig(path string) Config {
	// Read the configuration file.
	configFile, err := os.ReadFile(path)
	if err != nil {
		Log("error", fmt.Sprintf("Error reading config file: %v", err))
		os.Exit(1)
	}

	// Parse the configuration file into a Config struct.
	var config Config
	err = json.Unmarshal(configFile, &config)
	if err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError

		switch {
		case errors.As(err, &syntaxErr):
			line, col := byteOffsetToLineCol(configFile, syntaxErr.Offset)
			Log("error", fmt.Sprintf("Error parsing config file (%s) at line %d, column %d: %v", path, line, col, err))
		case errors.As(err, &typeErr):
			line, col := byteOffsetToLineCol(configFile, typeErr.Offset)
			Log("error", fmt.Sprintf("Error parsing config file (%s) at line %d, column %d (field %q): %v", path, line, col, typeErr.Field, err))
		default:
			Log("error", fmt.Sprintf("Error parsing config file (%s): %v", path, err))
		}
		os.Exit(1)
	}
    
	if config.Video.EnableWebUI && config.Video.WebUIAddr == "" {
		config.Video.WebUIAddr = ":8080"
	}

	if config.Motion.OnnxModelsDir == "" {
		config.Motion.OnnxModelsDir = "models"
	}

	if config.Motion.OnnxLibDir == "" {
		config.Motion.OnnxLibDir = "lib"
	}
    
    // Automatically match script extension to the host OS (.ps1 on Windows, .sh on Linux/macOS)
	// Automatically match script extension to the host OS (.ps1 on Windows, .sh on Linux/macOS)
	if config.Events.ScriptPath != "" {
		config.Events.ScriptPath = normalizeScriptPath(config.Events.ScriptPath)

		// Verify the resolved script exists on disk at startup
		if _, err := os.Stat(config.Events.ScriptPath); err != nil {
			absPath, _ := filepath.Abs(config.Events.ScriptPath)
			Log("warning", fmt.Sprintf("Events scriptPath '%s' (resolved: %s) does not exist: %v", config.Events.ScriptPath, absPath, err))
		}
	}
    
    // Normalize printDebug to lowercase and default to "error" if omitted/blank
    normalized := strings.ToLower(strings.TrimSpace(string(config.PrintDebug)))
    if normalized == "" {
	   normalized = "error"
    }
    config.PrintDebug = LogLevel(normalized)

    // Validate printDebug against known log levels
    if _, valid := logLevels[string(config.PrintDebug)]; !valid {
	   Log("error", fmt.Sprintf("Error parsing config file: invalid printDebug level '%s' (must be error, warning, event, notice, info, or debug)", config.PrintDebug))
	   os.Exit(1)
    }

    // EveryNthFrame: must be >= 1; 0 or "" falls back to default everyNthFrame
	if config.Motion.EveryNthFrame <= 0 {
		runtimeConfig.EveryNthFrame = everyNthFrame
	} else {
        runtimeConfig.EveryNthFrame = int(config.Motion.EveryNthFrame)
    }

    // LoStreamFrameDivisor: must be >= 1; <= 0 or "" falls back to default LoStreamFrameDivisor
    if config.Video.LoStreamFrameDivisor <= 0 {
	   runtimeConfig.LoStreamFrameDivisor = 2 // preserves your current mod(n\,2) behavior
    } else {
	   runtimeConfig.LoStreamFrameDivisor = int(config.Video.LoStreamFrameDivisor)
    }

    // StatisticsInterval: must be >= 1 minute; <=0 or "" falls back to default 1 minute
	if config.StatisticsInterval <= 0 {
		runtimeConfig.StatisticsInterval = 1
	} else {
        runtimeConfig.StatisticsInterval = int(config.StatisticsInterval)
    }

	// Automatically match script extension to the host OS (.ps1 on Windows, .sh on Linux/macOS)
	if config.StatisticsScript != "" {
		config.StatisticsScript = normalizeScriptPath(config.StatisticsScript)

		// Verify the resolved script exists on disk at startup
		if _, err := os.Stat(config.StatisticsScript); err != nil {
			absPath, _ := filepath.Abs(config.StatisticsScript)
			Log("warning", fmt.Sprintf("Events scriptPath '%s' (resolved: %s) does not exist: %v", config.StatisticsScript, absPath, err))
		}
	}

	// Storage Purge defaults and validation
	if config.Storage_Purge.IsActive == nil {
		defaultTrue := true
		config.Storage_Purge.IsActive = &defaultTrue
	}
	config.Storage_Purge.RepeatEvery = strings.ToLower(strings.TrimSpace(config.Storage_Purge.RepeatEvery))
	if config.Storage_Purge.RepeatEvery == "" {
		config.Storage_Purge.RepeatEvery = "week"
	}
	switch config.Storage_Purge.RepeatEvery {
	case "day", "week", "month", "year":
	default:
		Log("error", fmt.Sprintf("Error parsing config file: invalid purge.repeatEvery '%s' (must be day, week, month, or year)", config.Storage_Purge.RepeatEvery))
		os.Exit(1)
	}

	if strings.TrimSpace(config.Storage_Purge.PurgeDay) == "" {
		config.Storage_Purge.PurgeDay = "sunday"
	}
	if _, err := parseWeekday(config.Storage_Purge.PurgeDay); err != nil {
		Log("error", fmt.Sprintf("Error parsing config file: %v", err))
		os.Exit(1)
	}

	if strings.TrimSpace(config.Storage_Purge.RepeatTime) == "" {
		config.Storage_Purge.RepeatTime = "00:15"
	}
	if _, err := time.Parse("15:04", config.Storage_Purge.RepeatTime); err != nil {
		Log("error", fmt.Sprintf("Error parsing config file: invalid purge.repeatTime '%s' (must be HH:MM 24-hour format): %v", config.Storage_Purge.RepeatTime, err))
		os.Exit(1)
	}

	if config.Storage_Purge.RetentionDays <= 0 {
		config.Storage_Purge.RetentionDays = 7
	}

	if strings.TrimSpace(config.Storage_Purge.TargetFolder) == "" {
		config.Storage_Purge.TargetFolder = config.Video.HiResPath
	}

	// Automatically match purgeRoutine extension to host OS (.ps1 on Windows, .sh on Linux/macOS)
	// Automatically match script extension to the host OS (.ps1 on Windows, .sh on Linux/macOS)
	if config.Storage_Purge.PurgeRoutine != "" {
		config.Storage_Purge.PurgeRoutine = normalizeScriptPath(config.Storage_Purge.PurgeRoutine)

		// Verify the resolved script exists on disk at startup
		if _, err := os.Stat(config.Storage_Purge.PurgeRoutine); err != nil {
			absPath, _ := filepath.Abs(config.Storage_Purge.PurgeRoutine)
			Log("warning", fmt.Sprintf("Events scriptPath '%s' (resolved: %s) does not exist: %v", config.Storage_Purge.PurgeRoutine, absPath, err))
		}
	}

    // EventGap: must be >= 1 second; 0 or "" falls back to sensible default (e.g., 5s)
	if config.Motion.EventGap <= 0 {
		config.Motion.EventGap = 5
	}

	// PrebufferSeconds: cannot be negative (0 is valid if prebuffering is disabled)
	if config.Motion.PrebufferSeconds < 0 {
		Log("error", fmt.Sprintf("Error parsing config file: prebufferSeconds cannot be negative (got %d)", config.Motion.PrebufferSeconds))
		os.Exit(1)
	}

	// OnnxGPUDeviceID: -2 (OpenVINO CPU), -1 (OpenVINO AUTO), or >= 0 (GPU index)
	if config.Motion.OnnxGPUDeviceID < -2 {
		Log("error", fmt.Sprintf("Error parsing config file: invalid onnxGPUDeviceID %d (must be >= -2)", config.Motion.OnnxGPUDeviceID))
		os.Exit(1)
	}
    
	if config.Motion.OnnxScriptModel == "" {
		if strings.EqualFold(filepath.Base(config.Motion.EmbeddedObjectScript), "objectDetectServerCoral.py") {
			config.Motion.OnnxScriptModel = "mobilenet_ssd_v2_coco_quant_postprocess_edgetpu.tflite"
		} else {
			config.Motion.OnnxScriptModel = "yolo26n.onnx"
		}
	}

	// If OnnxScriptModel is a bare filename (no directory part), resolve it inside OnnxModelsDir
	if config.Motion.OnnxModelsDir != "" && filepath.Dir(config.Motion.OnnxScriptModel) == "." {
		config.Motion.OnnxScriptModel = filepath.Join(config.Motion.OnnxModelsDir, config.Motion.OnnxScriptModel)
	}

	if config.Motion.OnnxModel == "" {
		if config.Motion.EmbeddedObjectScript == "" && config.Motion.NetworkObjectDetectServer == "" {
			Log("error", "Error parsing config file: onnxModel, embeddedObjectScript, or networkObjectDetectServer must be set")
			os.Exit(1)
		}

		if config.Motion.EmbeddedObjectScript != "" {
			resolvedScript, err := resolveAssetPath(config.Motion.EmbeddedObjectScript)
			if err != nil {
				Log("error", fmt.Sprintf("Error parsing config file: %v", err))
				os.Exit(1)
			}
			config.Motion.EmbeddedObjectScript = resolvedScript

			if _, err := os.Stat(config.Motion.OnnxScriptModel); err != nil {
				Log("error", fmt.Sprintf("Error parsing config file: script model not found at '%s': %v", config.Motion.OnnxScriptModel, err))
				os.Exit(1)
			}
		}
	}

    // Sync globalConfig early
    globalConfig.PrintDebug = config.PrintDebug

	// Split the coordinates string into separate integers.
	for i, ignoreAreaClass := range config.IgnoreAreasClasses {
		// ignoreAreaclass name check...
		if config.IgnoreAreasClasses[i].Name == "" {
			config.IgnoreAreasClasses[i].Name = fmt.Sprintf("Unnamed Box %d", i+1)
		}

		coords := strings.Split(ignoreAreaClass.Coordinates, ",")
		if len(coords) == 4 {
			config.IgnoreAreasClasses[i].Top, err = strconv.Atoi(coords[0])
			if err != nil {
				Log("error", fmt.Sprintf("Error parsing config file: %v", err))
				os.Exit(1)
			}
			config.IgnoreAreasClasses[i].Bottom, err = strconv.Atoi(coords[1])
			if err != nil {
				Log("error", fmt.Sprintf("Error parsing config file: %v", err))
				os.Exit(1)
			}
			config.IgnoreAreasClasses[i].Left, err = strconv.Atoi(coords[2])
			if err != nil {
				Log("error", fmt.Sprintf("Error parsing config file: %v", err))
				os.Exit(1)
			}
			config.IgnoreAreasClasses[i].Right, err = strconv.Atoi(coords[3])
			if err != nil {
				Log("error", fmt.Sprintf("Error parsing config file: %v", err))
				os.Exit(1)
			}
		} else {
			Log("error", fmt.Sprintf("Error parsing config file: %v", errors.New("coordinates string must contain 4 comma separated integers")))
			os.Exit(1)
		}
	}

	// Print helper to show configuration properties nicer.
    	withDetail := func(val any, detail string) string {
		active := false
		switch v := val.(type) {
		case bool:
			active = v
		case string:
			active = v != ""
		}
		if active && detail != "" {
			return fmt.Sprintf("%v (%s)", val, detail)
		}
		return fmt.Sprintf("%v", val)
	}
	// Print the configuration properties.
	Log("info", "******************** CONFIG ********************")
    Log("info", fmt.Sprintf("Program version: %s", Version))
    Log("info", fmt.Sprintf("Config file: %s", path))
	Log("info", fmt.Sprintf("Print Debug: %s", config.PrintDebug))
	Log("info", fmt.Sprintf("Statistics Interval: %s", withDetail(fmt.Sprintf("%d minute(s)", runtimeConfig.StatisticsInterval), config.StatisticsScript)))
	Log("info", fmt.Sprintf("Device URL: %s", config.DeviceUrl))
	Log("info", fmt.Sprintf("Lo-Res Param Bypass: Res: %dx%d FPS: %.2f", config.LoStreamParamBypass.Width, config.LoStreamParamBypass.Height, config.LoStreamParamBypass.FPS))
	Log("info", fmt.Sprintf("Hi-Res Param Bypass: Res: %dx%d FPS: %.2f", config.HiStreamParamBypass.Width, config.HiStreamParamBypass.Height, config.HiStreamParamBypass.FPS))
	Log("info", fmt.Sprintf("Hi-Res Device URL: %s", config.HiResDeviceUrl))
	Log("info", fmt.Sprintf("Video HiResPath: %s", config.Video.HiResPath))
	Log("info", fmt.Sprintf("Video RecodeTsToMp4: %t", config.Video.RecodeTsToMp4))
	Log("info", fmt.Sprintf("Video OnlyRemuxMp4: %t", config.Video.OnlyRemuxMp4))
    webUIDir := config.Video.WebUIDir
    if strings.TrimSpace(webUIDir) == "" {
    	webUIDir = "<exeDir>/static"
    }
    Log("info", fmt.Sprintf("Video EnableWebUI: %s", withDetail(config.Video.EnableWebUI, fmt.Sprintf("Address: %s, Dir: %s", config.Video.WebUIAddr, webUIDir))))
    Log("info", fmt.Sprintf("Video LoStreamFrameDivisor: %d", runtimeConfig.LoStreamFrameDivisor))
	Log("info", fmt.Sprintf("Motion OnnxModel: %s", withDetail(config.Motion.OnnxModel, fmt.Sprintf("Directory: %s", config.Motion.OnnxModelsDir))))
	Log("info", fmt.Sprintf("Motion OnnxLibDir: %s", config.Motion.OnnxLibDir))
	Log("info", fmt.Sprintf("Motion OnnxEnableCoreMl: %t", config.Motion.OnnxEnableCoreMl))
	Log("info", fmt.Sprintf("Motion OnnxEnableCuda: %s", withDetail(config.Motion.OnnxEnableCuda, fmt.Sprintf("Device ID: %d", config.Motion.OnnxGPUDeviceID))))
	Log("info", fmt.Sprintf("Motion OnnxEnableDirectML: %s", withDetail(config.Motion.OnnxEnableDirectML, fmt.Sprintf("Device ID: %d", config.Motion.OnnxGPUDeviceID))))
	Log("info", fmt.Sprintf("Motion OnnxEnableOpenVINO: %s", withDetail(config.Motion.OnnxEnableOpenVINO, fmt.Sprintf("Device ID: %d", config.Motion.OnnxGPUDeviceID))))
    Log("info", fmt.Sprintf("Motion OnnxEnableWebGPU: %s", withDetail(config.Motion.OnnxEnableWebGPU, fmt.Sprintf("Device ID: %d", config.Motion.OnnxGPUDeviceID))))
	if config.Motion.OnnxModel == "" {
		Log("info", fmt.Sprintf("Motion OnnxScriptModel: %s", withDetail(config.Motion.OnnxScriptModel, fmt.Sprintf("Script: %s", config.Motion.EmbeddedObjectScript))))
		if config.Motion.PythonPath != "" {
			Log("info", fmt.Sprintf("Motion PythonPath: %s", config.Motion.PythonPath))
		}
	}
    Log("info", fmt.Sprintf("Motion EveryNthFrame: %d", runtimeConfig.EveryNthFrame))
	Log("info", fmt.Sprintf("Motion Object Min Threshold: %f", config.Motion.ConfidenceMinThreshold))
	Log("info", fmt.Sprintf("Motion LookForClasses: %v", config.Motion.LookForClasses))
	Log("info", fmt.Sprintf("Motion Network Object Detect Server: %s", config.Motion.NetworkObjectDetectServer))
	Log("info", fmt.Sprintf("Motion PrebufferSeconds: %d", config.Motion.PrebufferSeconds))
	Log("info", fmt.Sprintf("Motion EventGap: %d", config.Motion.EventGap))
	Log("info", fmt.Sprintf("Pixel Motion Area Threshold: %f", config.PixelMotionAreaThreshold))
	Log("info", fmt.Sprintf("Object Center Movement Threshold: %f", config.ObjectCenterMovementThreshold))
	Log("info", fmt.Sprintf("Object Area Threshold: %f", config.ObjectAreaThreshold))
	Log("info", "Ignore Areas Classes:")
	for _, ignoreAreaClass := range config.IgnoreAreasClasses {
		Log("info", fmt.Sprintf("  Class: %v, Name: %s, Coordinates: %s", ignoreAreaClass.Class, ignoreAreaClass.Name, ignoreAreaClass.Coordinates))
	}
	//Log("info", fmt.Sprintf("Draw Ignored Areas: %t", config.StreamDrawIgnoredAreas))
	//Log("info", fmt.Sprintf("Enable Output Stream: %t", config.EnableOutputStream))
	//Log("info", fmt.Sprintf("Output Stream Address: %s", config.OutputStreamAddr))
	Log("info", "************* EVENTS CONFIG *************")
	Log("info", fmt.Sprintf("Events MQTT Host: %s", config.Events.Mqtt.Host))
	Log("info", fmt.Sprintf("Events MQTT Port: %d", config.Events.Mqtt.Port))
	Log("info", fmt.Sprintf("Events MQTT Topic: %s", config.Events.Mqtt.Topic))
	Log("info", fmt.Sprintf("Events Slack URL: %s", config.Events.Slack.Url))
	Log("info", fmt.Sprintf("Events Script Path: %s", config.Events.ScriptPath))
	Log("info", fmt.Sprintf("Events Webhook URL: %s", config.Events.Webhook))
	Log("info", "************* PURGE CONFIG *************")
	purgeActive := config.Storage_Purge.IsActive != nil && *config.Storage_Purge.IsActive
	purgeSchedule := fmt.Sprintf("Every %s at %s", config.Storage_Purge.RepeatEvery, config.Storage_Purge.RepeatTime)
	if config.Storage_Purge.RepeatEvery == "week" {
		purgeSchedule = fmt.Sprintf("Every %s (%s) at %s", config.Storage_Purge.RepeatEvery, config.Storage_Purge.PurgeDay, config.Storage_Purge.RepeatTime)
	}
	Log("info", fmt.Sprintf("Purge Active: %s", withDetail(purgeActive, purgeSchedule)))
	Log("info", fmt.Sprintf("Purge Retention Days: %d", config.Storage_Purge.RetentionDays))
	Log("info", fmt.Sprintf("Purge Target Folder: %s", config.Storage_Purge.TargetFolder))
	purgeMode := config.Storage_Purge.PurgeRoutine
	if purgeMode == "" {
		purgeMode = "built-in"
	}
	Log("info", fmt.Sprintf("Purge Routine: %s", purgeMode))
	Log("info", "************************************************")

	// Load font into runtime
	fontBytes, err := assetsFs.ReadFile("assets/fonts/Changes.ttf")
	if err != nil {
		Log("error", fmt.Sprintf("Error reading font file: %v", err))
		os.Exit(1)
	}

	font, err := freetype.ParseFont(fontBytes)
	if err != nil {
		Log("error", fmt.Sprintf("Error parsing font file: %v", err))
		os.Exit(1)
	}

	runtimeConfig.TextFont = font

	// Check if pushover tokens are provided if enabled
	if config.Notifications.EnablePushoverAlerts {
		if config.Notifications.PushoverAppToken == "" {
			Log("error", fmt.Sprintf("Error parsing config file: %v", errors.New("pushoverAppToken must be set")))
			os.Exit(1)
		}

		if config.Notifications.PushoverUserKey == "" {
			Log("error", fmt.Sprintf("Error parsing config file: %v", errors.New("pushoverUserKey must be set")))
			os.Exit(1)
		}
	}

	return config
}

func eventHandler(eventType string, eventData Event) {
	if eventData.Timestamp.IsZero() {
		eventData.Timestamp = time.Now()
	}

	payload, err := json.Marshal(eventData)
	if err != nil {
		Log("error", fmt.Sprintf("Error marshalling %s event: %v", eventType, err))
		return
	}

	// Webhook URL
	if globalConfig.Events.Webhook != "" {
		resp, err := http.Post(globalConfig.Events.Webhook, "application/json", bytes.NewReader(payload))
		if err != nil {
			Log("error", fmt.Sprintf("Failed to post to webhook: %s", err))
		} else {
			defer resp.Body.Close()
		}
	}

	// Script Path
	if globalConfig.Events.ScriptPath != "" {
		var cmd *exec.Cmd

		if runtime.GOOS == "windows" {
			cmd = exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", globalConfig.Events.ScriptPath)
		} else if strings.EqualFold(filepath.Ext(globalConfig.Events.ScriptPath), ".sh") {
			cmd = exec.Command("/bin/bash", globalConfig.Events.ScriptPath)
		} else {
			cmd = exec.Command(globalConfig.Events.ScriptPath)
		}

		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		stdin, err := cmd.StdinPipe()
		if err != nil {
			Log("error", fmt.Sprintf("Failed to get stdin pipe: %s", err))
			return
		}

		go func() {
			defer stdin.Close()
			if _, err := stdin.Write(payload); err != nil {
				Log("error", fmt.Sprintf("Failed to write to stdin: %s", err))
			}
		}()

		if err := cmd.Start(); err != nil {
			Log("error", fmt.Sprintf("Failed to start script: %s", err))
		} else {
			go func() {
				if err := cmd.Wait(); err != nil {
					Log("error", fmt.Sprintf("Script exited with error: %s", err))
				}
			}()
		}
	}

	// Send to Slack
	if globalConfig.Events.Slack.Url != "" {
		slackMessage := map[string]interface{}{
			"text": fmt.Sprintf("Event: %s\nPayload: %s", eventType, string(payload)),
		}
		slackPayload, _ := json.Marshal(slackMessage)
		resp, err := http.Post(globalConfig.Events.Slack.Url, "application/json", bytes.NewReader(slackPayload))
		if err != nil {
			Log("error", fmt.Sprintf("Failed to post to Slack: %s", err))
		} else {
			defer resp.Body.Close()
		}
	}

	// Send to MQTT
	if globalConfig.Events.Mqtt.Host != "" && globalConfig.Events.Mqtt.Port != 0 && globalConfig.Events.Mqtt.Topic != "" {
		err := sendToMQTT(globalConfig.Events.Mqtt.Topic, string(payload), globalConfig.Events.Mqtt.Host, globalConfig.Events.Mqtt.Port, globalConfig.Events.Mqtt.User, globalConfig.Events.Mqtt.Pass)
		if err != nil {
			Log("error", fmt.Sprintf("Failed to send to MQTT: %s", err))
		}
	}
}

func Log(level, msg string) {
	// Default threshold to "error" (1) if empty or unrecognized
	threshold, ok := logLevels[strings.ToLower(string(globalConfig.PrintDebug))]
	if !ok {
		threshold = logLevels["error"]
	}

	// Look up the incoming message's priority (unknown levels default to 0 so they always print)
	msgPriority, exists := logLevels[strings.ToLower(level)]
	if exists && msgPriority > threshold {
		return
	}

	timestamp := time.Now().Format("15:04:05")
	firescrewServe.AppendLog(timestamp, level, msg)

	switch strings.ToLower(level) {
	case "info":
		fmt.Printf("\x1b[32m%s [INFO] %s\x1b[0m\n", timestamp, msg)
	case "notice":
		fmt.Printf("\x1b[35m%s [NOTICE] %s\x1b[0m\n", timestamp, msg)
	case "event":
		fmt.Printf("\x1b[34m%s [EVENT] %s\x1b[0m\n", timestamp, msg)
	case "error":
		fmt.Printf("\x1b[31m%s [ERROR] %s\x1b[0m\n", timestamp, msg)
	case "warning":
		fmt.Printf("\x1b[33m%s [WARNING] %s\x1b[0m\n", timestamp, msg)
	case "debug":
		fmt.Printf("\x1b[36m%s [DEBUG] %s\x1b[0m\n", timestamp, msg)
	default:
		fmt.Printf("%s [UNKNOWN] %s\n", timestamp, msg)
	}
}

func getStreamInfo(rtspURL string) (StreamInfo, error) {
	// Create a context that will time out
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffprobe", "-rtsp_transport", "tcp", "-v", "error", "-probesize", "32", "-analyzeduration", "0", "-print_format", "json", "-show_streams", rtspURL)
	output, err := cmd.CombinedOutput()
	if err != nil {
		Log("debug", fmt.Sprintf("ffprobe failed for URL [%s] with output: %s", rtspURL, string(output)))
		return StreamInfo{}, err
	}

	Log("debug", fmt.Sprintf("ffprobe url: %s output: %s", rtspURL, output))

	// Unmarshal into a temporary structure to get the raw frame rate
	var rawInfo struct {
		Streams []struct {
			Width      int    `json:"width"`
			Height     int    `json:"height"`
			CodecType  string `json:"codec_type"`
			CodecName  string `json:"codec_name"`
			RFrameRate string `json:"r_frame_rate"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(output, &rawInfo); err != nil {
		return StreamInfo{}, err
	}

	// Process the streams, converting the frame rate and filtering as needed
	var info StreamInfo
	for _, stream := range rawInfo.Streams {
		if stream.Width == 0 || stream.Height == 0 {
			continue // Skip streams with zero values
		}
		frParts := strings.Split(stream.RFrameRate, "/")
		if len(frParts) == 2 {
			numerator, err1 := strconv.Atoi(frParts[0])
			denominator, err2 := strconv.Atoi(frParts[1])
			if err1 != nil || err2 != nil || denominator == 0 {
				return StreamInfo{}, fmt.Errorf("invalid frame rate: %s", stream.RFrameRate)
			}
			frameRate := float64(numerator) / float64(denominator) // Calculate FPS
			info.Streams = append(info.Streams, struct {
				Width      int     `json:"width"`
				Height     int     `json:"height"`
				CodecType  string  `json:"codec_type"`
				CodecName  string  `json:"codec_name"`
				RFrameRate float64 `json:"-"`
			}{
				Width:      stream.Width,
				Height:     stream.Height,
				CodecType:  stream.CodecType,
				CodecName:  stream.CodecName,
				RFrameRate: frameRate,
			})
		}
	}

	return info, nil
}

func CheckFFmpegAndFFprobe() (bool, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		// Print PATH
		path := os.Getenv("PATH")
		Log("error", fmt.Sprintf("PATH: %s", path))
		return false, fmt.Errorf("ffmpeg binary not found: %w", err)
	}

	if _, err := exec.LookPath("ffprobe"); err != nil {
		// Print PATH
		path := os.Getenv("PATH")
		Log("error", fmt.Sprintf("PATH: %s", path))
		return false, fmt.Errorf("ffprobe binary not found: %w", err)
	}

	return true, nil
}

// tailBuffer keeps only the last maxBytes written to it, preventing unbounded
// memory growth from FFmpeg's continuous stderr progress output.
type tailBuffer struct {
	buf      bytes.Buffer
	maxBytes int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	if t.maxBytes <= 0 {
		t.maxBytes = 4096
	}
	if len(p) >= t.maxBytes {
		t.buf.Reset()
		t.buf.Write(p[len(p)-t.maxBytes:])
		return len(p), nil
	}
	if t.buf.Len()+len(p) > t.maxBytes {
		excess := t.buf.Len() + len(p) - t.maxBytes
		t.buf.Next(excess)
	}
	return t.buf.Write(p)
}

func (t *tailBuffer) String() string {
	return t.buf.String()
}

func processRTSPFeed(ctx context.Context, rtspURL string, msgChannel chan<- FrameMsg) {
	jpegStart := []byte{0xFF, 0xD8}
	jpegEnd := []byte{0xFF, 0xD9}

	var cmdArgs []string
	if strings.HasPrefix(strings.ToLower(rtspURL), "rtsp://") {
		cmdArgs = []string{
			"-fflags", "+genpts+discardcorrupt",
			"-rtsp_transport", "tcp",
			"-timeout", "5000000", // 5-second socket timeout (microseconds)
			"-analyzeduration", "1000000",
			"-probesize", "1000000",
			"-ec", "0",
			"-i", rtspURL,
		}
	} else {
		// Local file path simulation mode
		cmdArgs = []string{
			"-fflags", "+genpts+discardcorrupt",
			"-re",
			"-stream_loop", "-1",
			"-i", rtspURL,
		}
	}

	divisor := runtimeConfig.LoStreamFrameDivisor
	if divisor <= 0 {
		divisor = 1
	}

	cmdArgs = append(cmdArgs,
		"-an",
		"-nostats",
		"-loglevel", "warning",
		"-hide_banner",
		"-vf", fmt.Sprintf("select=not(mod(n\\,%d))", divisor),
		"-fps_mode", "vfr",
		"-c:v", "mjpeg",
		"-q:v", "4",
		"-f", "image2pipe",
		"-",
	)

    cmd := exec.CommandContext(ctx, "ffmpeg", cmdArgs...)
	//cmd := exec.Command("ffmpeg", cmdArgs...)
	stderrBuffer := &tailBuffer{maxBytes: 4096}
	cmd.Stderr = stderrBuffer

    pipe, err := cmd.StdoutPipe()
    if err != nil {
        if ctx.Err() == nil {
            msgChannel <- FrameMsg{Error: err.Error()}
        }
        return
    }
    
	if err := cmd.Start(); err != nil {
		pipe.Close()
		msgChannel <- FrameMsg{Error: err.Error()}
		return
	}

	// Ensure ffmpeg process and pipe are always cleaned up on any return path
	defer func() {
		pipe.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	var frameData bytes.Buffer
	buffer := make([]byte, 32*1024)

	for {
		n, err := pipe.Read(buffer)
		if n > 0 {
			frameData.Write(buffer[:n])

			for {
				data := frameData.Bytes()
				startIdx := bytes.Index(data, jpegStart)
				if startIdx == -1 {
					frameData.Reset()
					break
				}
				if startIdx > 0 {
					frameData.Next(startIdx)
					data = frameData.Bytes()
				}

				endIdx := bytes.Index(data[2:], jpegEnd)
				if endIdx == -1 {
					break // Wait for remaining frame bytes
				}

				fullFrameLen := 2 + endIdx + 2
				frameBytes := make([]byte, fullFrameLen)
				copy(frameBytes, data[:fullFrameLen])
				frameData.Next(fullFrameLen)

				img, decErr := jpeg.Decode(bytes.NewReader(frameBytes))
				if decErr != nil {
					msgChannel <- FrameMsg{Error: "Failed to decode JPEG: " + decErr.Error()}
				} else {
					select {
					case msgChannel <- FrameMsg{Frame: img}:
					default:
						// Drop frame if detection worker is busy to prevent RTSP socket stalls
					}
				}
			}
		}

        if err != nil && ctx.Err() == nil {
            if err != io.EOF {
                msgChannel <- FrameMsg{Error: "RTSP pipe read error: " + err.Error()}
            }
            break
        }
	}

	if ctx.Err() == nil {
        if stderrStr := strings.TrimSpace(stderrBuffer.String()); stderrStr != "" {
            msgChannel <- FrameMsg{Error: "FFmpeg STDERR: " + stderrStr}
        }
    }
}

func recordRTSPStream(ctx context.Context, rtspURL string, controlChannel <-chan RecordMsg, prebufferDuration time.Duration) {
	var cmdArgs []string
	if strings.HasPrefix(strings.ToLower(rtspURL), "rtsp://") {
		cmdArgs = []string{
			"-fflags", "+genpts+discardcorrupt",
			"-rtsp_transport", "tcp",
			"-timeout", "5000000", // 5-second socket timeout (microseconds)
			"-analyzeduration", "1000000",
			"-probesize", "1000000",
			"-i", rtspURL,
			"-an",
			"-c:v", "copy",
			"-avoid_negative_ts", "make_zero",
			"-start_at_zero",
			"-f", "mpegts",
			"-nostats",
			"-loglevel", "warning",
			"-hide_banner",
			"pipe:1",
		}
	} else {
		cmdArgs = []string{
			"-fflags", "+genpts+discardcorrupt",
			"-re",
			"-stream_loop", "-1",
			"-i", rtspURL,
			"-c:v", "copy",
			"-avoid_negative_ts", "make_zero",
			"-start_at_zero",
			"-f", "mpegts",
			"-nostats",
			"-loglevel", "warning",
			"-hide_banner",
			"pipe:1",
		}
	}

	cmd := exec.CommandContext(ctx, "ffmpeg", cmdArgs...)
	stderrBuffer := &tailBuffer{maxBytes: 4096}
	cmd.Stderr = stderrBuffer

	pipe, err := cmd.StdoutPipe()
	if err != nil {
		if ctx.Err() == nil {
			Log("error", fmt.Sprintf("Error creating HI-res pipe: %v", err))
		}
		return
	}

	if err := cmd.Start(); err != nil {
		pipe.Close()
		if ctx.Err() == nil {
			Log("error", fmt.Sprintf("Error starting HI-res ffmpeg: %v", err))
		}
		return
	}

	var fileMu sync.Mutex
	var file *os.File
	recording := false

	defer func() {
		fileMu.Lock()
		if recording && file != nil {
			_ = file.Close()
			file = nil
		}
		recording = false
		fileMu.Unlock()

		pipe.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	type chunkInfo struct {
		Data []byte
		Time time.Time
	}

	var prebuffer []chunkInfo
	buffer := make([]byte, 32*1024)

	for {
		// Drain any pending start/stop recording commands without slowing down pipe reads
	drainControl:
		for {
			select {
			case msg := <-controlChannel:
				fileMu.Lock()
				if msg.Record && !recording {
					f, err := os.Create(msg.Filename)
					if err != nil {
						Log("error", fmt.Sprintf("Error creating recording file %s: %v", msg.Filename, err))
						fileMu.Unlock()
						continue
					}
					file = f
					for _, chunk := range prebuffer {
						if _, err := file.Write(chunk.Data); err != nil {
							Log("error", fmt.Sprintf("Error writing prebuffer to %s: %v", msg.Filename, err))
							break
						}
					}
					recording = true
				} else if !msg.Record && recording {
					if file != nil {
						_ = file.Close()
						file = nil
					}
					recording = false
				}
				fileMu.Unlock()
			default:
				break drainControl
			}
		}

		n, err := pipe.Read(buffer)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buffer[:n])
			timestamp := time.Now()

			if prebufferDuration > 0 {
				prebuffer = append(prebuffer, chunkInfo{Data: chunk, Time: timestamp})
				for len(prebuffer) > 1 && timestamp.Sub(prebuffer[0].Time) > prebufferDuration {
					prebuffer = prebuffer[1:]
				}
			}

			fileMu.Lock()
			if recording && file != nil {
				if _, wErr := file.Write(chunk); wErr != nil {
					Log("error", fmt.Sprintf("Error writing stream chunk: %v", wErr))
					_ = file.Close()
					file = nil
					recording = false
				}
			}
			fileMu.Unlock()
		}

		if err != nil {
			if err != io.EOF && ctx.Err() == nil {
				Log("error", fmt.Sprintf("HI-res RTSP pipe read error: %v", err))
			}
			break
		}
	}

	if ctx.Err() == nil {
		if stderrStr := strings.TrimSpace(stderrBuffer.String()); stderrStr != "" {
			Log("error", fmt.Sprintf("HI-res FFmpeg STDERR: %s", stderrStr))
		}
	}
}

func recodeToMP4(inputFile string) (string, error) {
	// Check if the input file has a .ts extension
	if !strings.HasSuffix(inputFile, ".ts") {
		return "", fmt.Errorf("input file must have a .ts extension. Got: %s", inputFile)
	}

	// Remove the .ts extension and replace it with .mp4
	outputFile := strings.TrimSuffix(inputFile, ".ts") + ".mp4"

	var cmd *exec.Cmd
	// Create the FFmpeg command
	if globalConfig.Video.OnlyRemuxMp4 {
		if runtimeConfig.CodecName == "hevc" {
			cmd = exec.Command("ffmpeg", "-i", inputFile,
				"-an",
				"-c:v", "copy",
				"-tag:v", "hvc1",
				"-movflags", "+faststart",
				outputFile)
		} else {
			cmd = exec.Command("ffmpeg", "-i", inputFile,
				"-an",
                "-c:v", "copy",
				"-movflags", "+faststart",
                outputFile)
		}
	} else {
		cmd = exec.Command("ffmpeg", "-i", inputFile, 
			"-an",
            "-c:v", "libx264", 
			"-movflags", "+faststart",
            outputFile)
	}

	// Capture the standard output and standard error
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("FFmpeg command failed: %v\n%s", err, output)
	}

	return outputFile, nil
}

// cloneRGBA creates a completely independent deep copy of an image.RGBA struct
func cloneRGBA(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	// Allocate a clean image structure with matching boundaries
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)

	// Copy the raw pixel byte slice directly at high speed
	copy(dst.Pix, src.Pix)

	return dst
}

func printHelp() {
	fmt.Println("Usage: firescrew [configfile]")
	fmt.Println("  -t, --template, t\tPrints the template config to stdout")
	fmt.Println("  -h, --help, h\t\tPrints this help message")
	fmt.Println("  -s, --serve, s\tStarts the web server, requires: [path] [addr]")
	fmt.Println("  -v, --version, v\tPrints the version")
	fmt.Println("  -update, --update, update\tUpdates firescrew to the latest version")
}

func handleCLIFlags() bool {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Not enough arguments provided\n")
		printHelp()
		return true
	}

	switch os.Args[1] {
	case "-t", "--template", "t":
		printTemplateFile()
		return true

	case "-h", "--help", "h":
		printHelp()
		return true

	case "-s", "--serve", "s":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "Not enough arguments provided\n")
			fmt.Fprintf(os.Stderr, "Usage: firescrew -s [path] [addr] [optional: configfile]\n")
            firescrewServe.ShutdownProcessFunc = shutdownSelf

			return true
		}

		webUIDir := ""

        if len(os.Args) >= 5 {
            firescrewServe.SetConfigPath(os.Args[4])
            firescrewServe.RestartProcessFunc = restartSelf
			if data, err := os.ReadFile(os.Args[4]); err == nil {
				var partial struct {
					PrintDebug LogLevel `json:"printDebug"`
					WebUIDir   string   `json:"webUIDir"`
				}
				if json.Unmarshal(data, &partial) == nil {
					if partial.PrintDebug != "" {
						firescrewServe.SetLogLevel(string(partial.PrintDebug))
					}
					webUIDir = partial.WebUIDir
				}
			}
		}

		if err := firescrewServe.Serve(os.Args[2], os.Args[3], webUIDir); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
			return true
		}
		os.Exit(1)

	case "-v", "--version", "v":
		fmt.Println(Version)
		os.Exit(0)

	case "-update", "--update", "update":
		osRelease := runtime.GOOS
		arch := runtime.GOARCH
		updateURL := fmt.Sprintf("https://github.com/JohanD-H/FirescrewII/releases/download/latest/firescrew.%s.%s", osRelease, arch)

		if err := tuna.SelfUpdate(updateURL); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Println("Updated!")
		os.Exit(0)
	}

	return false
}

func probeVideoStream(rtspURL, label string, checkH264 bool) StreamParams {
	streamInfo, err := getStreamInfo(rtspURL)
	if err != nil {
		Log("error", fmt.Sprintf("Error getting %s stream info: ffprobe: %v", label, err))
		os.Exit(3)
	}

	if len(streamInfo.Streams) == 0 {
		Log("error", fmt.Sprintf("No %s res streams found at %s", label, rtspURL))
		os.Exit(3)
	}

	for _, stream := range streamInfo.Streams {
		if stream.CodecType == "video" {
			if checkH264 {
				runtimeConfig.CodecName = stream.CodecName
				if globalConfig.Video.OnlyRemuxMp4 && stream.CodecName != "h264" {
					Log("warning", fmt.Sprintf("OnlyRemuxMp4 is enabled but the stream codec is not h264 or h265. Your videos may not play in WebUI. Codec: %s", stream.CodecName))
				}
			}
			return StreamParams{
				Width:  stream.Width,
				Height: stream.Height,
				FPS:    stream.RFrameRate,
			}
		}
	}

	Log("error", fmt.Sprintf("No video stream found at %s", rtspURL))
	os.Exit(3)
	return StreamParams{}
}

func initStreamParams() {
	if globalConfig.HiStreamParamBypass.Width == 0 || globalConfig.HiStreamParamBypass.Height == 0 || globalConfig.HiStreamParamBypass.FPS == 0 {
		runtimeConfig.HiResStreamParams = probeVideoStream(globalConfig.HiResDeviceUrl, "HI", true)
	} else {
		runtimeConfig.HiResStreamParams = globalConfig.HiStreamParamBypass
	}

	if runtimeConfig.HiResStreamParams.Width <= 0 || runtimeConfig.HiResStreamParams.Height <= 0 {
		Log("error", "Invalid Hi-Res stream dimensions (width/height must be > 0)")
		os.Exit(3)
	}

	if globalConfig.LoStreamParamBypass.Width == 0 || globalConfig.LoStreamParamBypass.Height == 0 || globalConfig.LoStreamParamBypass.FPS == 0 {
		runtimeConfig.LoResStreamParams = probeVideoStream(globalConfig.DeviceUrl, "LO", false)
	} else {
		runtimeConfig.LoResStreamParams = globalConfig.LoStreamParamBypass
	}

	if runtimeConfig.LoResStreamParams.Width <= 0 || runtimeConfig.LoResStreamParams.Height <= 0 {
		Log("error", "Invalid Lo-Res stream dimensions (width/height must be > 0)")
		os.Exit(3)
	}

	Log("info", "******************** STREAM INFO ********************")
	Log("info", fmt.Sprintf("Lo-Res Stream Resolution: %dx%d FPS: %.2f", runtimeConfig.LoResStreamParams.Width, runtimeConfig.LoResStreamParams.Height, runtimeConfig.LoResStreamParams.FPS))
	Log("info", fmt.Sprintf("Hi-Res Stream Resolution: %dx%d FPS: %.2f", runtimeConfig.HiResStreamParams.Width, runtimeConfig.HiResStreamParams.Height, runtimeConfig.HiResStreamParams.FPS))
	Log("info", "*****************************************************")
}

func initObjectDetector(ctx context.Context) func() {
	if globalConfig.Motion.OnnxModel != "" {
		var err error
		runtimeConfig.ObjectPredictClient, err = ob.Init(ob.Config{
		   Model:           globalConfig.Motion.OnnxModel,
		   ModelsDir:       globalConfig.Motion.OnnxModelsDir,
		   LibDir:          globalConfig.Motion.OnnxLibDir,
		   EnableCoreMl:    globalConfig.Motion.OnnxEnableCoreMl,
		   EnableCuda:      globalConfig.Motion.OnnxEnableCuda,
		   EnableDirectML:  globalConfig.Motion.OnnxEnableDirectML,
		   EnableOpenVINO:  globalConfig.Motion.OnnxEnableOpenVINO,
		   OnnxGPUDeviceID: int(globalConfig.Motion.OnnxGPUDeviceID),
	    })
		if err != nil {
			fmt.Println("[firescrew] Cannot init model:", err)
			os.Exit(1)
		}
		return func() {
			runtimeConfig.ObjectPredictClient.Close()
		}
	}

		if globalConfig.Motion.NetworkObjectDetectServer == "" {
		globalConfig.Motion.NetworkObjectDetectServer = "127.0.0.1:8555"
	} else if strings.HasPrefix(globalConfig.Motion.NetworkObjectDetectServer, ":") {
		globalConfig.Motion.NetworkObjectDetectServer = "127.0.0.1" + globalConfig.Motion.NetworkObjectDetectServer
	}

	if globalConfig.Motion.EmbeddedObjectScript != "" {
		go startObjectDetector(ctx, globalConfig.Motion.EmbeddedObjectScript)

		Log("info", fmt.Sprintf("Waiting for object detector to come up on %s", globalConfig.Motion.NetworkObjectDetectServer))
		if !runtimeConfig.modelReady {
			for {
				conn, err := net.DialTimeout("tcp", globalConfig.Motion.NetworkObjectDetectServer, 1*time.Second)
				if err != nil {
					Log("warning", fmt.Sprintf("Waiting for object detector to start: %v", err))
					time.Sleep(4 * time.Second)
				} else {
					conn.Close()
					break
				}
			}
		}
	} else {
		Log("info", fmt.Sprintf("Checking connection to remote detector: %s", globalConfig.Motion.NetworkObjectDetectServer))
		for {
			conn, err := net.DialTimeout("tcp", globalConfig.Motion.NetworkObjectDetectServer, 1*time.Second)
			if err != nil {
				Log("warning", fmt.Sprintf("Waiting for %s to respond: %v", globalConfig.Motion.NetworkObjectDetectServer, err))
				time.Sleep(1 * time.Second)
			} else {
				conn.Close()
				break
			}
		}
	}

	return nil
}


func startRTSPWorkers(ctx context.Context, frameChannel chan FrameMsg) {
	runtimeConfig.HiResControlChannel = make(chan RecordMsg, 10)
	go func() {
		for {
			recordRTSPStream(
				ctx,
				globalConfig.HiResDeviceUrl,
				runtimeConfig.HiResControlChannel,
				time.Duration(globalConfig.Motion.PrebufferSeconds)*time.Second,
			)
			if ctx.Err() != nil {
				return
			}
			time.Sleep(5 * time.Second)
			Log("warning", "Restarting HI RTSP feed")
			runtimeConfig.Statistics.RecordStreamRestart()
		}
	}()

	go func() {
		for {
			processRTSPFeed(ctx, globalConfig.DeviceUrl, frameChannel)
			if ctx.Err() != nil {
				return
			}
			if runtimeConfig.MotionTriggered {
				go endMotionEvent()
			}
			time.Sleep(5 * time.Second)
			Log("warning", "Restarting LO RTSP feed")
			runtimeConfig.Statistics.RecordStreamRestart()
		}
	}()
}
/*
func startRTSPWorkers(frameChannel chan FrameMsg) {
	runtimeConfig.HiResControlChannel = make(chan RecordMsg, 10)
	go func() {
		for {
			recordRTSPStream(
				globalConfig.HiResDeviceUrl,
				runtimeConfig.HiResControlChannel,
				time.Duration(globalConfig.Motion.PrebufferSeconds)*time.Second,
			)
			time.Sleep(5 * time.Second)
			Log("warning", "Restarting HI RTSP feed")
            runtimeConfig.Statistics.RecordStreamRestart()
		}
	}()

	go func() {
		for {
			processRTSPFeed(globalConfig.DeviceUrl, frameChannel)
			if runtimeConfig.MotionTriggered {
				go endMotionEvent()
			}
			time.Sleep(5 * time.Second)
			Log("warning", "Restarting LO RTSP feed")
            runtimeConfig.Statistics.RecordStreamRestart()
		}
	}()
}
*/

func handleMotion(rawFrame image.Image, rgba, imgLast *image.RGBA) {
    changedPixels := CountChangedPixels(rgba, imgLast, uint8(30))
	totalPixels := rgba.Bounds().Dx() * rgba.Bounds().Dy()

	// Ignore corrupted/smeared frames (or IR day/night flips) where >45% of the entire screen changes at once
	if totalPixels > 0 && changedPixels > int(float64(totalPixels)*0.45) {
		Log("debug", fmt.Sprintf("Skipping glitched/smeared frame (%d/%d pixels changed)", changedPixels, totalPixels))
		return
	}

	if !runtimeConfig.MotionTriggered && changedPixels <= int(globalConfig.PixelMotionAreaThreshold) {
		return
	}

	if runtimeConfig.MotionTriggered && time.Since(runtimeConfig.MotionTriggeredLast) > time.Duration(globalConfig.Motion.EventGap)*time.Second {
		go endMotionEvent()
	}
    
	if predictFrameCounter%runtimeConfig.EveryNthFrame == 0 {
		if predictFrameCounter > 10000 {
			predictFrameCounter = 0
		}

        var predict []Prediction
		var err error
		var tookMs float64

		if globalConfig.Motion.OnnxModel == "" {
			timer := time.Now()
			predict, err = objectPredict(rawFrame)
			if err != nil {
				Log("error", fmt.Sprintf("Error running objectPredict: %v", err))
				return
			}
			tookMs = float64(time.Since(timer).Milliseconds())
			performDetectionOnObject(nil, rgba, predict)
		} else {
			timer := time.Now()
			objects, resizedImage, err := runtimeConfig.ObjectPredictClient.Predict(rawFrame)
			if err != nil {
				Log("error", fmt.Sprintf("Cannot predict: %v", err))
				return
			}
            
			took := time.Since(timer).Milliseconds()
			tookMs = float64(took)
			for _, object := range objects {

				x1, y1, x2, y2 := object.X1, object.Y1, object.X2, object.Y2

				predict = append(predict, Prediction{
					Object:     object.ClassID,
					ClassName:  object.ClassName,
					Box:        []float32{x1, y1, x2, y2},
					Top:        int(math.Round(float64(y1))),
					Bottom:     int(math.Round(float64(y2))),
					Left:       int(math.Round(float64(x1))),
					Right:      int(math.Round(float64(x2))),
					Confidence: object.Confidence,
					Took:       float64(took),
				})
			}
			performDetectionOnObject(rgba, resizedImage, predict)
		}

		calcInferenceStats(tookMs, len(predict))

		if globalConfig.PrintDebug == "debug" && len(predict) > 0 && !runtimeConfig.ActiveEventDispatched {
			go eventHandler("objects_predicted", Event{
				Type:             "objects_predicted",
				EventID:          runtimeConfig.MotionVideo.ID,
				CameraName:       globalConfig.CameraName,
				PredictedObjects: predict,
			})
			runtimeConfig.ActiveEventDispatched = true
		}
	}

	predictFrameCounter++
}

func processFrame(msg FrameMsg, imgLast *image.RGBA, ptime *prettyTimer.TimingStats) *image.RGBA {
	if msg.Error != "" {
		Log("error", msg.Error)
		return imgLast
	}

	if msg.Frame == nil {
		return imgLast
	}

	ptime.Start()

    runtimeConfig.Statistics.RecordFrame()
    
	rgba, ok := msg.Frame.(*image.RGBA)
	if !ok {
		rgba = image.NewRGBA(msg.Frame.Bounds())
		draw.Draw(rgba, rgba.Bounds(), msg.Frame, msg.Frame.Bounds().Min, draw.Src)
	}

	latestRawFrameMu.RLock()
	hasSeedFrame := len(latestRawFrameJPEG) > 0
	latestRawFrameMu.RUnlock()

	if activeStreamViewers.Load() > 0 || !hasSeedFrame {
		var rawBuf bytes.Buffer
		if err := jpeg.Encode(&rawBuf, rgba, &jpeg.Options{Quality: 85}); err == nil {
			jpegBytes := rawBuf.Bytes()
			latestRawFrameMu.Lock()
			latestRawFrameJPEG = jpegBytes
			latestRawFrameMu.Unlock()

			if stream != nil && activeStreamViewers.Load() > 0 {
				stream.UpdateJPEG(jpegBytes)
			}
		}
	}

    //var rawBuf bytes.Buffer
    //if err := jpeg.Encode(&rawBuf, rgba, &jpeg.Options{Quality: 85}); err == nil {
	//   latestRawFrameMu.Lock()
	//   latestRawFrameJPEG = rawBuf.Bytes()
	//   latestRawFrameMu.Unlock()
    //}

	handleMotion(msg.Frame, rgba, imgLast)

	//if globalConfig.EnableOutputStream {
	//	streamImage(rgba, stream)
	//}

	if imgLast == nil || imgLast.Bounds() != rgba.Bounds() {
		imgLast = image.NewRGBA(rgba.Bounds())
	}
	copy(imgLast.Pix, rgba.Pix)

	ptime.Finish()
	return imgLast
}

func validateIgnoreAreas() bool {
	maxW := runtimeConfig.LoResStreamParams.Width
	maxH := runtimeConfig.LoResStreamParams.Height
	valid := true

	for _, area := range globalConfig.IgnoreAreasClasses {
        // Allow 0,0,0,0 as an unconfigured/disabled placeholder box
		if area.Left == 0 && area.Top == 0 && area.Right == 0 && area.Bottom == 0 {
			continue
		}
        
		if area.Left < 0 || area.Top < 0 || area.Right > maxW || area.Bottom > maxH {
			Log("error", fmt.Sprintf(
				"IgnoreArea '%s' (%s) exceeds Lo-Res stream bounds (%dx%d)",
				area.Name, area.Coordinates, maxW, maxH,
			))
			valid = false
		}
		if area.Left >= area.Right || area.Top >= area.Bottom {
			Log("error", fmt.Sprintf(
				"IgnoreArea '%s' (%s) has invalid/inverted dimensions (requires Top < Bottom and Left < Right)",
				area.Name, area.Coordinates,
			))
			valid = false
		}
	}

	return valid
}

func startStatsReporter(interval time.Duration) {
	runtimeConfig.Statistics.mu.Lock()
	runtimeConfig.Statistics.StartTime = time.Now()
	runtimeConfig.Statistics.mu.Unlock()

	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			runtimeConfig.Statistics.mu.Lock()
			intSnap := runtimeConfig.Statistics.Interval
			totSnap := runtimeConfig.Statistics.Total
			uptime := time.Since(runtimeConfig.Statistics.StartTime).Round(time.Second)

			// Reset 1-minute counters in a single assignment
			runtimeConfig.Statistics.Interval = StatCounters{}
			runtimeConfig.Statistics.mu.Unlock()

			intAvg := 0.0
			if intSnap.InferenceCount > 0 {
				intAvg = intSnap.InferenceSumMs / float64(intSnap.InferenceCount)
			}

			totAvg := 0.0
			if totSnap.InferenceCount > 0 {
				totAvg = totSnap.InferenceSumMs / float64(totSnap.InferenceCount)
			}

            /*
            intInf := fmt.Sprintf("(avg: %6.1fms, min: %6.1fms, max: %6.1fms)", intAvg, intSnap.InferenceMinMs, intSnap.InferenceMaxMs)
            totInf := fmt.Sprintf("(avg: %6.1fms)", totAvg)

            Log("notice", fmt.Sprintf("\n"+
               " Stats: Up Time: %s, GO Routines: %6d\n"+
	           "         Frames Processed: %6d, Inference Count: %6d %-45s, Inference Warnings: %4d,\n"+
	           " Totals: Frames Processed: %6d, Inference Count: %6d %-45s, Inference Warnings: %4d,\n\n"+
               "         Objects Detected: %6d, Motion Events:   %6d, Stream Restarts: %4d,\n"+
	           " Totals: Objects Detected: %6d, Motion Events:   %6d, Stream Restarts: %4d,\n"+
               " Purged: Files:            %6d, Total Files:     %6d",
               uptime, runtime.NumGoroutine(),
               intSnap.FramesProcessed, intSnap.InferenceCount, intInf, intSnap.InferenceWarnings,
               totSnap.FramesProcessed, totSnap.InferenceCount, totInf, totSnap.InferenceWarnings,
               intSnap.ObjectsDetected, intSnap.MotionEvents, intSnap.StreamRestarts,
               totSnap.ObjectsDetected, totSnap.MotionEvents, totSnap.StreamRestarts,
               intSnap.PurgedFiles,     totSnap.PurgedFiles,
            ))
            */

            intInf := fmt.Sprintf("(avg: %6.1fms, min: %6.1fms, max: %6.1fms)", intAvg, intSnap.InferenceMinMs, intSnap.InferenceMaxMs)
            totInf := fmt.Sprintf("(avg: %6.1fms)", totAvg)

             // hh:mm:ss [NOTICE]
            Log("notice", fmt.Sprintf("Performance data: Up Time: %s, GO Routines Invoked: %6d\n\n"+
	           "          Frames: Processed: %6d, Inference data: Count: %6d %-45s, Warnings: %4d,\n"+
	           "    Total Frames: Processed: %6d, Inference data: Count: %6d %-45s, Warnings: %4d,\n\n"+
               "         Objects: Detected:  %6d, Motion Events:   %6d,\n"+
	           "   Total Objects: Detected:  %6d, Motion Events:   %6d,\n\n"+
               "          Stream: Restarts:  %6d, Total Restarts:  %6d,\n"+
               "           Files: Purged:    %6d, Total Purged:    %6d\n",
               uptime, runtime.NumGoroutine(),
               intSnap.FramesProcessed, intSnap.InferenceCount, intInf, intSnap.InferenceWarnings,
               totSnap.FramesProcessed, totSnap.InferenceCount, totInf, totSnap.InferenceWarnings,
               intSnap.ObjectsDetected, intSnap.MotionEvents,
               totSnap.ObjectsDetected, totSnap.MotionEvents,
               intSnap.StreamRestarts,  totSnap.StreamRestarts,
               intSnap.PurgedFiles,     totSnap.PurgedFiles,
            ))

			ceilingMs := getInferenceCeilingMs()

			statsEvent := Event{
				Type:              "inferencing_avg",
				Timestamp:         time.Now(),
				CameraName:        globalConfig.CameraName,
				InferenceAvg:      intAvg,
				InferenceMin:      intSnap.InferenceMinMs,
				InferenceMax:      intSnap.InferenceMaxMs,
				Ceiling:           int(math.Round(ceilingMs)),
				FramesProcessed:   intSnap.FramesProcessed,
				InferenceCount:    intSnap.InferenceCount,
				ObjectsDetected:   intSnap.ObjectsDetected,
				MotionEvents:      intSnap.MotionEvents,
				InferenceWarnings: intSnap.InferenceWarnings,
				StreamRestarts:    intSnap.StreamRestarts,
				UptimeSeconds:     int64(uptime.Seconds()),
				TotalFrames:       totSnap.FramesProcessed,
				TotalInferences:   totSnap.InferenceCount,
				TotalObjects:      totSnap.ObjectsDetected,
				TotalMotionEvents: totSnap.MotionEvents,
				TotalWarnings:     totSnap.InferenceWarnings,
				TotalRestarts:     totSnap.StreamRestarts,
				PurgedFiles:       intSnap.PurgedFiles,
				TotalPurgedFiles:  totSnap.PurgedFiles,
			}

			go eventHandler("inference_avg", statsEvent)

			if globalConfig.StatisticsScript != "" {
				if payload, err := json.Marshal(statsEvent); err == nil {
					go runExternalScript(globalConfig.StatisticsScript, payload)
				}
			}
		}
	}()
}

func main() {
	ptime := prettyTimer.NewTimingStats()
    Version = "1.0.0"

	if handleCLIFlags() {
		return
	}

	globalConfig = readConfig(os.Args[1])

	if _, err := CheckFFmpegAndFFprobe(); err != nil {
		Log("error", fmt.Sprintf("Unable to find ffmpeg/ffprobe binaries. Please install them: %s", err))
		os.Exit(2)
	}

	initStreamParams()
    
    if !validateIgnoreAreas() {
		os.Exit(1)
	}

	runtimeConfig.MotionMutex = &sync.Mutex{}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cleanupDetector := initObjectDetector(ctx); cleanupDetector != nil {
		defer cleanupDetector()
	}

	stream = mjpeg.NewStream()
	firescrewServe.LiveStreamHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		activeStreamViewers.Add(1)
		defer activeStreamViewers.Add(-1)
		stream.ServeHTTP(w, r)
	})

    firescrewServe.SetConfigPath(os.Args[1])
    firescrewServe.ReloadConfigFunc = reloadConfigFromDisk
    firescrewServe.RestartProcessFunc = restartSelf
    firescrewServe.ShutdownProcessFunc = shutdownSelf

    firescrewServe.GetLiveSnapshotFunc = func() ([]byte, error) {
        latestRawFrameMu.RLock()
        defer latestRawFrameMu.RUnlock()
        if len(latestRawFrameJPEG) == 0 {
            return nil, errors.New("no frame captured yet")
        }
        cp := make([]byte, len(latestRawFrameJPEG))
        copy(cp, latestRawFrameJPEG)
        return cp, nil
    }

	if globalConfig.Video.EnableWebUI {
		firescrewServe.LogFunc = Log
		go func() {
			if err := firescrewServe.Serve(globalConfig.Video.HiResPath, globalConfig.Video.WebUIAddr, globalConfig.Video.WebUIDir); err != nil {
				Log("error", fmt.Sprintf("WebUI server error: %v", err))
			}
		}()
	}
    
	startStatsReporter(time.Duration(runtimeConfig.StatisticsInterval) * time.Minute)
	startStoragePurgeScheduler()

	go func() {
		<-ctx.Done()
		Log("notice", "Shutdown signal received, stopping streams and cleaning up...")
		if runtimeConfig.MotionTriggered {
			endMotionEvent()
		}
		// Give background cleanup (like closing the .ts file) a moment before exit
		time.Sleep(500 * time.Millisecond)
		os.Exit(0)
	}()

	frameChannel := make(chan FrameMsg, 1)
	startRTSPWorkers(ctx, frameChannel)

	imgLast := image.NewRGBA(image.Rect(0, 0, runtimeConfig.LoResStreamParams.Width, runtimeConfig.LoResStreamParams.Height))
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-frameChannel:
			imgLast = processFrame(msg, imgLast, ptime)
		}
	}
}

// mapRectToOriginal translates a bounding box from a letterboxed/padded frame
// back into originalFrame pixel coordinates.
func mapRectToOriginal(rect image.Rectangle, paddedFrame, originalFrame *image.RGBA) image.Rectangle {
	if originalFrame == nil || paddedFrame == nil {
		return rect
	}

	origW, origH := float64(originalFrame.Bounds().Dx()), float64(originalFrame.Bounds().Dy())
	padW, padH := float64(paddedFrame.Bounds().Dx()), float64(paddedFrame.Bounds().Dy())

	if origW <= 0 || origH <= 0 || padW <= 0 || padH <= 0 {
		return rect
	}

	// Calculate uniform scale factor used during letterboxing
	scale := padW / origW
	if padH/origH < scale {
		scale = padH / origH
	}

	// Calculate centered letterbox padding offsets.
	// NOTE: If your preprocessor aligns top-left instead of centering, set padX = 0, padY = 0.
	padX := (padW - origW*scale) / 2.0
	padY := (padH - origH*scale) / 2.0

	clamp := func(v, minV, maxV int) int {
		if v < minV {
			return minV
		}
		if v > maxV {
			return maxV
		}
		return v
	}

	x1 := clamp(int(math.Round((float64(rect.Min.X)-padX)/scale)), 0, int(origW))
	y1 := clamp(int(math.Round((float64(rect.Min.Y)-padY)/scale)), 0, int(origH))
	x2 := clamp(int(math.Round((float64(rect.Max.X)-padX)/scale)), 0, int(origW))
	y2 := clamp(int(math.Round((float64(rect.Max.Y)-padY)/scale)), 0, int(origH))

	return image.Rect(x1, y1, x2, y2)
}

// drawPredictionBox draws the bounding box and confidence label onto target.
func drawPredictionBox(target *image.RGBA, rect image.Rectangle, className string, confidence float32) {
	orange := color.RGBA{255, 165, 0, 255}
	black := color.RGBA{0, 0, 0, 255}

	// Draw a 1px black outer border behind the orange box for high contrast
	shadowRect := image.Rect(rect.Min.X-1, rect.Min.Y-1, rect.Max.X+1, rect.Max.Y+1).Intersect(target.Bounds())
	ob.DrawRectangle(target, shadowRect, black, 1)
	ob.DrawRectangle(target, rect, orange, 2)

	pt := image.Pt(rect.Min.X, rect.Min.Y-5)
	if rect.Min.Y-5 < 0 {
		pt = image.Pt(rect.Min.X, rect.Min.Y+20)
	}

	label := fmt.Sprintf("%s %.2f", className, confidence)
	maxX := target.Bounds().Max.X - (len(label) * 7)
	if pt.X > maxX && maxX > 0 {
		pt.X = maxX
	}
	shadowPt := image.Pt(pt.X+1, pt.Y+1)

	ob.AddLabelWithTTF(target, label, shadowPt, black, 12.0)
	ob.AddLabelWithTTF(target, label, pt, orange, 12.0)
}

func performDetectionOnObject(originalFrame *image.RGBA, frame *image.RGBA, prediction []Prediction) {
	now := time.Now()

	// Pick the full-resolution base frame when available, otherwise use `frame`
	baseFrame := frame
	if originalFrame != nil {
		baseFrame = originalFrame
	}
	annotatedFrame := cloneRGBA(baseFrame)

predictionLoop:
	for _, predict := range prediction {
		// If class is not within LookForClasses, skip it
		if len(globalConfig.Motion.LookForClasses) > 0 {
			found := false
			for _, filterClass := range globalConfig.Motion.LookForClasses {
				if predict.ClassName == filterClass {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		if predict.Confidence < float32(globalConfig.Motion.ConfidenceMinThreshold) {
			continue
		}

		// Convert bounding box into baseFrame (originalFrame) coordinates
		rawRect := image.Rect(predict.Left, predict.Top, predict.Right, predict.Bottom)
		rect := mapRectToOriginal(rawRect, frame, originalFrame)

		object := TrackedObject{
			BBox:       rect,
			Center:     image.Pt((rect.Min.X+rect.Max.X)/2, (rect.Min.Y+rect.Max.Y)/2),
			LastMoved:  now,
			Area:       float64(rect.Dx() * rect.Dy()),
			Class:      predict.ClassName,
			Confidence: predict.Confidence,
		}

		// Check if this object is within any ignored areas
		for _, ignoreAreaClass := range globalConfig.IgnoreAreasClasses {
			// Treat an empty Class list as matching all classes
			classMatches := len(ignoreAreaClass.Class) == 0
			for _, class := range ignoreAreaClass.Class {
				if class == object.Class {
					classMatches = true
					break
				}
			}
			if !classMatches {
				continue
			}

            if object.Center.X >= ignoreAreaClass.Left && object.Center.X <= ignoreAreaClass.Right &&
				object.Center.Y >= ignoreAreaClass.Top && object.Center.Y <= ignoreAreaClass.Bottom {
				continue predictionLoop
			}
		}
        
		if findObjectPosition(object) {
			continue
		}

		Log("info", fmt.Sprintf("TRIGGERED NEW OBJECT @ COORD: %d AREA: %f [%s|%f]", object.Center, object.Area, object.Class, object.Confidence))

		if !runtimeConfig.MotionTriggered {
			runtimeConfig.MotionMutex.Lock()
			runtimeConfig.MotionTriggered = true
			runtimeConfig.MotionTriggeredLast = now
			runtimeConfig.MotionVideo.CameraName = globalConfig.CameraName
			runtimeConfig.MotionVideo.MotionStart = now
			runtimeConfig.MotionVideo.ID = generateRandomString(15)
			runtimeConfig.MotionVideo.Objects = append(runtimeConfig.MotionVideo.Objects, object)
			runtimeConfig.MotionVideo.VideoFile = fmt.Sprintf("clip_%s.ts", runtimeConfig.MotionVideo.ID)

			runtimeConfig.HiResControlChannel <- RecordMsg{
				Record:   true,
				Filename: filepath.Join(globalConfig.Video.HiResPath, runtimeConfig.MotionVideo.VideoFile),
			}

            runtimeConfig.Statistics.RecordMotionEvent()
            
			eventHandler("motion_start", Event{
	           Type:                "motion_started",
	           Timestamp:           now,
	           MotionTriggeredLast: &now,
	           ID:                  runtimeConfig.MotionVideo.ID,
	           MotionStart:         &runtimeConfig.MotionVideo.MotionStart,
	           Objects:             runtimeConfig.MotionVideo.Objects,
	           CameraName:          runtimeConfig.MotionVideo.CameraName,
            })

			// Send Pushover notification using a clean copy of baseFrame
			if globalConfig.Notifications.EnablePushoverAlerts {
				pushoverFrame := cloneRGBA(baseFrame)
				drawPredictionBox(pushoverFrame, rect, predict.ClassName, predict.Confidence)

				if err := sendPushoverNotification(
					globalConfig.Notifications.PushoverUserKey,
					globalConfig.Notifications.PushoverAppToken,
					"Motion detected!",
					pushoverFrame,
				); err != nil {
					Log("error", fmt.Sprintf("Error sending pushover notification: %v", err))
				}
			}

			runtimeConfig.MotionMutex.Unlock()
		} else {
			runtimeConfig.MotionMutex.Lock()
			runtimeConfig.MotionTriggeredLast = now
			runtimeConfig.MotionVideo.Objects = append(runtimeConfig.MotionVideo.Objects, object)

            eventHandler("motion_update", Event{
	           Type:                "motion_update",
	           Timestamp:           now,
	           MotionTriggeredLast: &now,
	           ID:                  runtimeConfig.MotionVideo.ID,
	           MotionStart:         &runtimeConfig.MotionVideo.MotionStart,
	           Objects:             runtimeConfig.MotionVideo.Objects,
	           CameraName:          runtimeConfig.MotionVideo.CameraName,
            })
			runtimeConfig.MotionMutex.Unlock()
		}

		// Accumulate drawn boxes onto annotatedFrame (already in originalFrame dimensions)
		drawPredictionBox(annotatedFrame, rect, predict.ClassName, predict.Confidence)

		// Store snapshot of the object
		if runtimeConfig.MotionVideo.ID != "" {
			snapshotFilename := fmt.Sprintf("snap_%s_%s.jpg", runtimeConfig.MotionVideo.ID, generateRandomString(4))
			runtimeConfig.MotionVideo.Snapshots = append(runtimeConfig.MotionVideo.Snapshots, snapshotFilename)

			snapFrame := cloneRGBA(annotatedFrame)

			gifSliceMutex.Lock()
			gifSlice = append(gifSlice, *cloneRGBA(snapFrame))
			gifSliceMutex.Unlock()

			saveJPEG(filepath.Join(globalConfig.Video.HiResPath, snapshotFilename), snapFrame, 100)
		} else {
			Log("warning", "runtimeConfig.MotionVideo.ID is empty, not writing snapshot. This should not happen!")
		}
	}
}

func isSameObjectCategory(classA, classB string) bool {
	if classA == classB {
		return true
	}

	vehicles := map[string]bool{
		"car":        true,
		"truck":      true,
		"bus":        true,
	}

	return vehicles[classA] && vehicles[classB]
}

// Function that goes over lastPositions and checks if any of them are within of a threshold of the current center
func findObjectPosition(object TrackedObject) bool {
	// Keep stationary objects remembered well beyond EventGap (e.g., 10 minutes of total absence)
	staleTimeout := 10 * time.Minute
	if gapTimeout := time.Duration(globalConfig.Motion.EventGap*10) * time.Second; gapTimeout > staleTimeout {
		staleTimeout = gapTimeout
	}

	// 1. Purge objects that haven't been seen at all within staleTimeout
	for i := len(lastPositions) - 1; i >= 0; i-- {
		if time.Since(lastPositions[i].LastMoved) > staleTimeout {
			lastPositions = append(lastPositions[:i], lastPositions[i+1:]...)
		}
	}

	// 2. Check if this same class of object is already tracked at this location
	for i := 0; i < len(lastPositions); i++ {
        // Let's try this
        if !isSameObjectCategory(lastPositions[i].Class, object.Class) {
			continue
		}
        
		dx := float64(object.Center.X - lastPositions[i].Center.X)
		dy := float64(object.Center.Y - lastPositions[i].Center.Y)
		distance := math.Sqrt(dx*dx + dy*dy)

		if distance < globalConfig.ObjectCenterMovementThreshold {
			areaDiff := math.Abs(object.Area - lastPositions[i].Area)
			// Refresh timestamp so a stationary vehicle stays suppressed as long as it remains parked
			lastPositions[i].LastMoved = object.LastMoved

			if areaDiff < globalConfig.ObjectAreaThreshold {
				return true
			}
			// Same object whose box jittered slightly: update its area without adding a duplicate entry
			lastPositions[i].Area = object.Area
			return true
		}
	}

	// 3. Genuinely new object (or moved > 25px): add to cache and trigger alert
	lastPositions = append(lastPositions, object)
	return false
}

/*
func streamImage(img *image.RGBA, stream *mjpeg.Stream) {
	// Draw ignore areas from IgnoreAreasClasses
	if globalConfig.StreamDrawIgnoredAreas {
        
		for _, ignoreAreaClass := range globalConfig.IgnoreAreasClasses {

            if ignoreAreaClass.Left == 0 && ignoreAreaClass.Top == 0 && ignoreAreaClass.Right == 0 && ignoreAreaClass.Bottom == 0 {
			    continue
		    }
            // Use Lo-Res config coordinates directly
			scaledLeft := ignoreAreaClass.Left
			scaledTop := ignoreAreaClass.Top
			scaledRight := ignoreAreaClass.Right
			scaledBottom := ignoreAreaClass.Bottom

			rect := image.Rect(scaledLeft, scaledTop, scaledRight, scaledBottom)
			ob.DrawRectangle(img, rect, color.RGBA{255, 0, 0, 255}, 2)

			boxWidth := scaledRight - scaledLeft
			boxHeight := scaledBottom - scaledTop
			boxName := ignoreAreaClass.Name

			// Inline Helper Function to apply a 1px black shadow to any text printed here
			drawLabelWithShadow := func(text string, pt image.Point) {
				// Draw the black drop-shadow offset slightly down and right
				shadowPoint := image.Point{X: pt.X + 1, Y: pt.Y + 1}
				ob.AddLabelWithTTF(img, text, shadowPoint, color.RGBA{0, 0, 0, 255}, 12.0)

				// Draw the primary orange label cleanly over top
				ob.AddLabelWithTTF(img, text, pt, color.RGBA{255, 165, 0, 255}, 12.0)
			}

			// Calculate maximum capacity for both orientations
			maxHorizChars := (boxWidth - 8) / 8
			if boxHeight < 15 {
				maxHorizChars = 0
			}

			verticalName := strings.ReplaceAll(boxName, " ", "")
			maxVertChars := (boxHeight - 10) / 14
			if boxWidth < 10 {
				maxVertChars = 0
			}

			nameLen := len(boxName)
			vertLen := len(verticalName)

			// Determine best fit layout automatically using our helper
			if maxHorizChars >= nameLen {
				// Perfect Fit: Fits beautifully horizontally
				textY := scaledTop + 15
				if textY > scaledBottom {
					textY = scaledBottom - 2
				}

				drawLabelWithShadow(boxName, image.Point{X: scaledLeft + 5, Y: textY})

			} else if maxVertChars >= vertLen && maxVertChars > maxHorizChars {
				// Smart Transition: Doesn't fit horizontally, but fits perfectly vertically!
				for idx, char := range verticalName {
					drawLabelWithShadow(string(char), image.Point{X: scaledLeft + 4, Y: scaledTop + 15 + (idx * 14)})
				}

			} else {
				// Fallback Truncation: Choose the direction that displays the most characters
				if maxHorizChars >= maxVertChars && maxHorizChars > 0 {
					// Truncate horizontally
					displayText := boxName
					if maxHorizChars > 3 {
						displayText = displayText[:maxHorizChars-3] + "..."
					} else {
						displayText = displayText[:maxHorizChars]
					}

					textY := scaledTop + 15
					if textY > scaledBottom {
						textY = scaledBottom - 2
					}
					drawLabelWithShadow(displayText, image.Point{X: scaledLeft + 5, Y: textY})

				} else if maxVertChars > maxHorizChars && maxVertChars > 0 {
					// Truncate vertically
					for idx, char := range verticalName {
						if idx >= maxVertChars {
							break
						}
						displayChar := string(char)
						if idx == maxVertChars-1 && vertLen > maxVertChars {
							displayChar = "."
						}
						drawLabelWithShadow(displayChar, image.Point{X: scaledLeft + 4, Y: scaledTop + 15 + (idx * 14)})
					}
				}
				// If both capacities are 0, it skips rendering entirely to prevent stream clutter
			}
		}
	}

	// Encode the RGBA image to JPEG
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		return
	}

	// Stream video over HTTP
	stream.UpdateJPEG(buf.Bytes())
}
func startWebcamStream(stream *mjpeg.Stream) {
	mux := http.NewServeMux()
	mux.Handle("/", stream)

	server := &http.Server{
		Addr:         globalConfig.OutputStreamAddr,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 0,
		Handler:      mux,
	}

	var ln net.Listener
	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		ln, err = net.Listen("tcp", globalConfig.OutputStreamAddr)
		if err == nil {
			break
		}
		Log("warning", fmt.Sprintf("Port %s busy (attempt %d/10), retrying in 300ms...", globalConfig.OutputStreamAddr, attempt))
		time.Sleep(300 * time.Millisecond)
	}
	if err != nil {
		Log("error", fmt.Sprintf("Output stream server error: %v", err))
		return
	}

	if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		Log("error", fmt.Sprintf("Output stream server error: %v", err))
	}
}
*/
func establishConnection() error {
	d := net.Dialer{}
	var err error
	runtimeConfig.objectPredictConn, err = d.Dial("tcp", globalConfig.Motion.NetworkObjectDetectServer)
	return err
}

func objectPredict(imgRaw image.Image) ([]Prediction, error) {
	// Create a channel to communicate the result of the function
	resultChan := make(chan []Prediction, 1)
	errorChan := make(chan error, 1)

	// Start the actual work in a goroutine
	go func() {
		// Start timer
		start := time.Now()

		// Convert the image to a byte array
		buf := new(bytes.Buffer)
		if err := jpeg.Encode(buf, imgRaw, nil); err != nil {
			errorChan <- err
			return
		}
		imgData := buf.Bytes()

		// Check if connection is nil and re-establish it if needed
		if runtimeConfig.objectPredictConn == nil {
			// Re-establish connection
			if err := establishConnection(); err != nil {
				errorChan <- err
				return
			}
		}

		// Check if connection is broken and re-establish it if needed
		if err := runtimeConfig.objectPredictConn.SetDeadline(time.Now().Add(60 * time.Second)); err != nil {
			// Re-establish connection
			if err := establishConnection(); err != nil {
				errorChan <- err
				return
			}
		}

		// Send the size of the image data
		size := uint32(len(imgData))
		sizeBytes := make([]byte, 4)
		binary.BigEndian.PutUint32(sizeBytes, size)
		if _, err := runtimeConfig.objectPredictConn.Write(sizeBytes); err != nil {
			// Re-establish connection
			if err := establishConnection(); err != nil {
				errorChan <- err
				return
			}
		}

		// Send the image data
		if _, err := runtimeConfig.objectPredictConn.Write(imgData); err != nil {
			// Re-establish connection
			if err := establishConnection(); err != nil {
				errorChan <- err
				return
			}
		}

		// Read the response
		reader := bufio.NewReader(runtimeConfig.objectPredictConn)
		respData, err := reader.ReadBytes('\n')
		if err != nil {
			errorChan <- err
			return
		}

		// Parse the response data as a Prediction
		var preds []Prediction
		if err := json.Unmarshal(respData, &preds); err != nil {
			errorChan <- err
			return
		}

		for i, pred := range preds {
			box := pred.Box
			preds[i].Top = int(box[1])
			preds[i].Bottom = int(box[3])
			preds[i].Left = int(box[0])
			preds[i].Right = int(box[2])
			preds[i].Took = float64(time.Since(start).Milliseconds())
		}

		resultChan <- preds
	}()

	// Wait for the result or the context timeout
	select {
	case result := <-resultChan:
		return result, nil
	case err := <-errorChan:
		Log("debug", fmt.Sprintf("Error running objectPredict: %v", err))
		return nil, err
	}
}

func startObjectDetector(ctx context.Context, scriptPath string) {
	restartCount := 0
	pidFileName := filepath.Base(scriptPath) + ".pid"
	pidFilePath := filepath.Join(os.TempDir(), pidFileName)

	// Determine Python interpreter cross-platform
	var interpreterArgs []string
	if globalConfig.Motion.PythonPath != "" {
		pyBin := filepath.Clean(globalConfig.Motion.PythonPath)
		if info, err := os.Stat(pyBin); err == nil && info.IsDir() {
			if runtime.GOOS == "windows" {
				pyBin = filepath.Join(pyBin, "python.exe")
			} else {
				pyBin = filepath.Join(pyBin, "python3")
			}
		}
		interpreterArgs = []string{pyBin}
	} else if runtime.GOOS == "windows" {
		// On Windows, ignore Unix #!/usr/bin/env shebangs and use python from PATH
		interpreterArgs = []string{"python"}
	} else {
		file, err := os.Open(scriptPath)
		if err != nil {
			Log("error", fmt.Sprintf("Error opening script: %v", err))
			return
		}
		reader := bufio.NewReader(file)
		shebang, err := reader.ReadString('\n')
		file.Close()
		if err != nil {
			Log("error", fmt.Sprintf("Error reading shebang: %v", err))
			return
		}

		shebang = strings.TrimSpace(strings.TrimPrefix(shebang, "#!"))
		interpreterArgs = strings.Fields(shebang)
		if len(interpreterArgs) == 0 {
			interpreterArgs = []string{"python3"}
		}
	}

	// Try to read existing PID file
	if pidData, err := os.ReadFile(pidFilePath); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(pidData))); err == nil {
			if process, err := os.FindProcess(pid); err == nil {
				_ = process.Kill()
			}
		}
	}

	for {
		if ctx.Err() != nil {
			return
		}

		if restartCount > 3 {
			Log("error", "Embedded python script failed 3 times, giving up")
			os.Exit(1)
		}

		// Determine device backend and GPU ID from Motion config
		deviceBackend := "cpu"
		deviceID := int(globalConfig.Motion.OnnxGPUDeviceID)
		if globalConfig.Motion.OnnxEnableCuda {
			deviceBackend = "cuda"
		} else if globalConfig.Motion.OnnxEnableDirectML {
			deviceBackend = "dml"
		} else if globalConfig.Motion.OnnxEnableOpenVINO {
			deviceBackend = "openvino"
		} else if globalConfig.Motion.OnnxEnableWebGPU {
			deviceBackend = "webgpu"
		} else if globalConfig.Motion.OnnxEnableCoreMl {
			deviceBackend = "mps"
		}

		listenHost, listenPort, err := net.SplitHostPort(globalConfig.Motion.NetworkObjectDetectServer)
		if err != nil || listenPort == "" {
			listenHost = "0.0.0.0"
			listenPort = "8555"
		}
		if listenHost == "" {
			listenHost = "0.0.0.0"
		}

		// Build Python arguments cleanly
		cmdArgs := append([]string{}, interpreterArgs[1:]...)
		cmdArgs = append(cmdArgs, "-u", scriptPath)
		if globalConfig.Motion.OnnxScriptModel != "" {
			cmdArgs = append(cmdArgs, "--model", globalConfig.Motion.OnnxScriptModel)
		}
		cmdArgs = append(cmdArgs,
			"--host", listenHost,
			"--port", listenPort,
			"--device", deviceBackend,
			"--device-id", strconv.Itoa(deviceID),
			"--log-level", string(globalConfig.PrintDebug),
		)

		Log("info", fmt.Sprintf("Launching Python detector: %s %s", interpreterArgs[0], strings.Join(cmdArgs, " ")))
		cmd := exec.CommandContext(ctx, interpreterArgs[0], cmdArgs...)

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			if ctx.Err() == nil {
				Log("error", fmt.Sprintf("Error creating StdoutPipe for Cmd: %v", err))
			}
			restartCount++
			time.Sleep(2 * time.Second)
			continue
		}

		stderr, err := cmd.StderrPipe()
		if err != nil {
			if ctx.Err() == nil {
				Log("error", fmt.Sprintf("Error creating StderrPipe for Cmd: %v", err))
			}
			restartCount++
			time.Sleep(2 * time.Second)
			continue
		}

		if err := cmd.Start(); err != nil {
			if ctx.Err() == nil {
				Log("error", fmt.Sprintf("Error starting Cmd (%s): %v", interpreterArgs[0], err))
			}
			restartCount++
			time.Sleep(2 * time.Second)
			continue
		}

		// Write PID to file
		if err := os.WriteFile(pidFilePath, []byte(strconv.Itoa(cmd.Process.Pid)), 0644); err != nil {
			Log("error", fmt.Sprintf("Error writing PID to file: %v", err))
			_ = cmd.Process.Kill()
			restartCount++
			time.Sleep(2 * time.Second)
			continue
		}

		go readOutput(stdout, "info")
		go readOutput(stderr, "error")

		runtimeConfig.modelReady = true

		err = cmd.Wait()
		_ = os.Remove(pidFilePath)

		if ctx.Err() != nil {
			return
		}

		if err != nil {
			Log("error", fmt.Sprintf("Embedded python script exited with error: %v", err))
		} else {
			Log("info", "Embedded python script exited, restarting...")
		}

		time.Sleep(2 * time.Second)
		restartCount++
	}
}

// Helped function for startObjectDetector
func readOutput(r io.ReadCloser, level string) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		out := strings.TrimSpace(scanner.Text())
		if out == "" {
			continue
		}

		if level == "error" {
			Log("error", fmt.Sprintf("PYTHON_STDERR: %s", out))
		} else {
			Log("info", fmt.Sprintf("PYTHON_STDOUT: %s", out))
		}
	}
}

// This function prints out embedded template.json file
func printTemplateFile() {
	templatePath, err := resolveAssetPath("template.json")
	if err != nil {
		log.Fatalf("Failed to locate template.json: %v", err)
	}

	fileBytes, err := os.ReadFile(templatePath)
	if err != nil {
		log.Fatalf("Failed to read template file (%s): %v", templatePath, err)
	}

	fmt.Println(string(fileBytes))
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz" + "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

func CountChangedPixels(img1, img2 *image.RGBA, threshold uint8) int {
	if img1.Bounds() != img2.Bounds() {
		return -1
	}

	bounds := img1.Bounds()
	count := 0
	thresh := int(threshold)

	// Loop strictly within the real, actual bounds of the image slices
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		// Calculate the precise stride offset for this specific row start
		offset1 := (y - img1.Rect.Min.Y) * img1.Stride
		offset2 := (y - img2.Rect.Min.Y) * img2.Stride

		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// Find pixel column index
			p1 := offset1 + (x-img1.Rect.Min.X)*4
			p2 := offset2 + (x-img2.Rect.Min.X)*4

			// Pull RGB channels safely
			r1, g1, b1 := int(img1.Pix[p1]), int(img1.Pix[p1+1]), int(img1.Pix[p1+2])
			r2, g2, b2 := int(img2.Pix[p2]), int(img2.Pix[p2+1]), int(img2.Pix[p2+2])

			// Fast Integer Grayscale conversion
			gray1 := (299*r1 + 587*g1 + 114*b1) / 1000
			gray2 := (299*r2 + 587*g2 + 114*b2) / 1000

			diff := gray1 - gray2
			if diff < 0 {
				diff = -diff
			}
			if diff > thresh {
				count++
			}
		}
	}

	return count
}


func saveJPEG(filename string, img *image.RGBA, quality int) {
	file, err := os.Create(filename)
	if err != nil {
		Log("error", fmt.Sprintf("File create error: %s", err))
		return
	}
	defer file.Close()

	options := &jpeg.Options{Quality: quality} // Quality ranges from 1 to 100
	err = jpeg.Encode(file, img, options)
	if err != nil {
		Log("error", fmt.Sprintf("JPEG encode error: %s", err))
		return
	}
}

func sendToMQTT(topic string, message string, host string, port int, user string, pass string) error {
	// MQTT client options
	opts := mqtt.NewClientOptions().AddBroker(fmt.Sprintf("tcp://%s:%d", host, port))

	if user != "" && pass != "" {
		opts.SetUsername(user)
		opts.SetPassword(pass)
	}

	// Create and connect the client
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		Log("error", fmt.Sprintf("Failed to connect to MQTT: %s", token.Error()))
		return token.Error() // Return the connection error
	}
	defer client.Disconnect(250)

	// Publish the message
	token := client.Publish(topic, 0, false, message)
	token.Wait()
	if token.Error() != nil {
		Log("error", fmt.Sprintf("Failed to publish to MQTT: %s", token.Error()))
		return token.Error() // Return the publishing error
	}

	return nil // Return nil if there were no errors
}

func calcInferenceStats(took float64, detectedCount int) {
	ceilingMs := getInferenceCeilingMs()
	isWarning := took > ceilingMs
	if isWarning {
		Log("warning", fmt.Sprintf("Inference took %.1fms, max ceiling should be: %.0fms", took, ceilingMs))
	}

	runtimeConfig.Statistics.RecordInference(took, isWarning, detectedCount)
}

func getInferenceCeilingMs() float64 {
	fps := runtimeConfig.LoResStreamParams.FPS
	if fps <= 0 {
		fps = 10.0
	}
	divisor := runtimeConfig.LoStreamFrameDivisor
	if divisor <= 0 {
		divisor = 1
	}
	nth := runtimeConfig.EveryNthFrame
	if nth <= 0 {
		nth = 1
	}
	return 1000.0 / (fps / float64(divisor*nth))
}

func endMotionEvent() {
	Log("info", "MOTION_ENDED")

	// Synchronously reset thread controls instantly to secure the frame loops
	runtimeConfig.MotionTriggered = false
	runtimeConfig.ActiveEventDispatched = false

	// Capture snapshots of volatile pointer metadata states so the asynchronous
	// background thread can handle the data safely without data race exceptions
	videoSnapshot := runtimeConfig.MotionVideo
	videoSnapshot.MotionEnd = time.Now()

	gifSliceMutex.Lock()
	localGifSlice := make([]image.RGBA, len(gifSlice))
	copy(localGifSlice, gifSlice)
	gifSlice = make([]image.RGBA, 0) // Instantly wipe live slice container memory
	gifSliceMutex.Unlock()

	// Stop Hi res recording immediately on main thread
	runtimeConfig.HiResControlChannel <- RecordMsg{Record: false}

	// Clear the live runtimeConfig state immediately so new motion can be caught
	runtimeConfig.MotionVideo = VideoMetadata{}

	// Offload all heavy Disk I/O, GIF creation, and JSON serialization
	// to an independent background execution context thread (goroutine)
	go func(meta VideoMetadata, snapshots []image.RGBA) {
		if globalConfig.Notifications.EnablePushoverAlerts && len(snapshots) > 0 {
			gifPath := filepath.Join(globalConfig.Video.HiResPath, fmt.Sprintf("%s.gif", meta.ID))

			// Heavy CPU compression happens off the main video stream thread!
			CreateGIF(snapshots, gifPath, 100)

			// Send pushover notification
			err := sendPushoverNotificationGif(globalConfig.Notifications.PushoverUserKey, globalConfig.Notifications.PushoverAppToken, "Motion ended", gifPath)
			if err != nil {
				Log("error", fmt.Sprintf("Error sending pushover notification: %v", err))
			}

			// Delete temporary gif file structure
			_ = os.Remove(gifPath)
		}

		if globalConfig.Video.RecodeTsToMp4 {
			meta.RecodedToMp4 = true
			tsPath := filepath.Join(globalConfig.Video.HiResPath, meta.VideoFile)

			mp4Path, err := recodeToMP4(tsPath)
			if err != nil {
				Log("error", fmt.Sprintf("Error recoding ts file to mp4: %v", err))
			} else {
				_ = os.Remove(tsPath)
				meta.VideoFile = filepath.Base(mp4Path) // Ensures meta JSON & events point to .mp4
			}
		}

		// Marshal metadata structure properties safely in background thread memory context
		jsonData, err := json.Marshal(meta)
		if err != nil {
			Log("error", fmt.Sprintf("Error marshalling metadata: %v", err))
			return
		}

		metaPath := filepath.Join(globalConfig.Video.HiResPath, fmt.Sprintf("meta_%s.json", meta.ID))
		err = os.WriteFile(metaPath, jsonData, 0644)
		if err != nil {
			Log("error", fmt.Sprintf("Error writing metadata file: %v", err))
		}

		// Dispatch final tracking notification block
        eventHandler("motion_ended", Event{
	       Type:                "motion_ended",
	       MotionTriggeredLast: &runtimeConfig.MotionTriggeredLast,
	       ID:                  meta.ID,
	       MotionStart:         &meta.MotionStart,
	       MotionEnd:           &meta.MotionEnd,
	       Objects:             meta.Objects,
	       RecodedToMp4:        meta.RecodedToMp4,
	       Snapshots:           meta.Snapshots,
	       VideoFile:           meta.VideoFile,
	       CameraName:          meta.CameraName,
	       MetadataPath:        metaPath,
        })
	}(videoSnapshot, localGifSlice)
}

func sendPushoverNotification(userKey string, appToken string, msg string, img *image.RGBA) error {
	// Convert the image to JPEG format
	var imgBuffer bytes.Buffer
	if err := jpeg.Encode(&imgBuffer, img, nil); err != nil {
		return fmt.Errorf("error encoding image: %v", err)
	}

	// Create a new HTTP request
	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	// Set up form fields
	if err := w.WriteField("token", appToken); err != nil {
		return fmt.Errorf("WriteField Error: %v", err)
	}
	if err := w.WriteField("user", userKey); err != nil {
		return fmt.Errorf("WriteField Error: %v", err)
	}
	if err := w.WriteField("message", msg); err != nil {
		return fmt.Errorf("WriteField Error: %v", err)
	}

	// Attach the in-memory image as an attachment
	fw, err := w.CreateFormFile("attachment", "image.jpg")
	if err != nil {
		return fmt.Errorf("CreateFormFile Error: %v", err)
	}
	if _, err := io.Copy(fw, &imgBuffer); err != nil {
		return fmt.Errorf("copy File Error: %v", err)
	}

	// Close the writer
	w.Close()

	// Create a HTTP request to Pushover API
	req, err := http.NewRequest("POST", "https://api.pushover.net/1/messages.json", &b)
	if err != nil {
		return fmt.Errorf("NewRequest Error: %v", err)
	}

	// Set the content type, this will include the boundary.
	req.Header.Set("Content-Type", w.FormDataContentType())

	// Execute the request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error executing request: %v", err)
	}
	defer resp.Body.Close()

	// Check the response
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Non-OK HTTP status: %s", resp.Status)
	}

	return nil
}

// CreateGIF creates a GIF file from a slice of *image.RGBA images
func CreateGIF(images []image.RGBA, outputPath string, delay int) error {
	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	anim := &gif.GIF{}
	for _, srcImg := range images {
		// Convert image.RGBA to *image.Paletted
		bounds := srcImg.Bounds()
		palettedImage := image.NewPaletted(bounds, palette.Plan9)
		draw.Draw(palettedImage, palettedImage.Rect, &srcImg, bounds.Min, draw.Over)

		anim.Image = append(anim.Image, palettedImage)
		anim.Delay = append(anim.Delay, delay)
	}

	return gif.EncodeAll(outFile, anim)
}

func sendPushoverNotificationGif(userKey string, appToken string, msg string, gifPath string) error {
	// Open the GIF file
	file, err := os.Open(gifPath)
	if err != nil {
		return fmt.Errorf("Error opening GIF file: %v", err)
	}
	defer file.Close()

	// Create a new HTTP request
	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	// Set up form fields
	if err := w.WriteField("token", appToken); err != nil {
		return fmt.Errorf("WriteField Error: %v", err)
	}
	if err := w.WriteField("user", userKey); err != nil {
		return fmt.Errorf("WriteField Error: %v", err)
	}
	if err := w.WriteField("message", msg); err != nil {
		return fmt.Errorf("WriteField Error: %v", err)
	}

	// Attach the GIF file as an attachment
	fw, err := w.CreateFormFile("attachment", "image.gif")
	if err != nil {
		return fmt.Errorf("CreateFormFile Error: %v", err)
	}
	if _, err := io.Copy(fw, file); err != nil {
		return fmt.Errorf("Copy File Error: %v", err)
	}

	// Close the writer
	w.Close()

	// Create a HTTP request to Pushover API
	req, err := http.NewRequest("POST", "https://api.pushover.net/1/messages.json", &b)
	if err != nil {
		return fmt.Errorf("NewRequest Error: %v", err)
	}

	// Set the content type, this will include the boundary.
	req.Header.Set("Content-Type", w.FormDataContentType())

	// Execute the request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("Error executing request: %v", err)
	}
	defer resp.Body.Close()

	// Check the response
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Non-OK HTTP status: %s", resp.Status)
	}

	return nil
}

func reloadConfigFromDisk(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	var newCfg Config
	if err := json.Unmarshal(data, &newCfg); err != nil {
		return false, err
	}

	// Parse ignore area coordinate strings into Top, Bottom, Left, Right
	for i, area := range newCfg.IgnoreAreasClasses {
		if newCfg.IgnoreAreasClasses[i].Name == "" {
			newCfg.IgnoreAreasClasses[i].Name = fmt.Sprintf("B%d", i+1)
		}
		coords := strings.Split(area.Coordinates, ",")
		if len(coords) != 4 {
			return false, fmt.Errorf("ignore area '%s' must have 4 comma-separated coordinates", newCfg.IgnoreAreasClasses[i].Name)
		}
		top, err1 := strconv.Atoi(strings.TrimSpace(coords[0]))
		bottom, err2 := strconv.Atoi(strings.TrimSpace(coords[1]))
		left, err3 := strconv.Atoi(strings.TrimSpace(coords[2]))
		right, err4 := strconv.Atoi(strings.TrimSpace(coords[3]))
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			return false, fmt.Errorf("invalid integer coordinates in ignore area '%s'", newCfg.IgnoreAreasClasses[i].Name)
		}
		newCfg.IgnoreAreasClasses[i].Top = top
		newCfg.IgnoreAreasClasses[i].Bottom = bottom
		newCfg.IgnoreAreasClasses[i].Left = left
		newCfg.IgnoreAreasClasses[i].Right = right
	}

	// Detect changes that require a full process restart (streams, ports, AI engine, schedulers)
	oldCfg := globalConfig
	restartRequired := oldCfg.DeviceUrl != newCfg.DeviceUrl ||
		oldCfg.HiResDeviceUrl != newCfg.HiResDeviceUrl ||
		oldCfg.LoStreamParamBypass != newCfg.LoStreamParamBypass ||
		oldCfg.HiStreamParamBypass != newCfg.HiStreamParamBypass ||
		//oldCfg.EnableOutputStream != newCfg.EnableOutputStream ||
		//oldCfg.OutputStreamAddr != newCfg.OutputStreamAddr ||
		oldCfg.Video.WebUIAddr != newCfg.Video.WebUIAddr ||
		oldCfg.Video.WebUIDir != newCfg.Video.WebUIDir ||
		oldCfg.Video.LoStreamFrameDivisor != newCfg.Video.LoStreamFrameDivisor ||
		oldCfg.Motion.OnnxModel != newCfg.Motion.OnnxModel ||
		oldCfg.Motion.OnnxModelsDir != newCfg.Motion.OnnxModelsDir ||
		oldCfg.Motion.OnnxLibDir != newCfg.Motion.OnnxLibDir ||
		oldCfg.Motion.OnnxEnableCuda != newCfg.Motion.OnnxEnableCuda ||
		oldCfg.Motion.OnnxEnableDirectML != newCfg.Motion.OnnxEnableDirectML ||
		oldCfg.Motion.OnnxEnableOpenVINO != newCfg.Motion.OnnxEnableOpenVINO ||
		oldCfg.Motion.OnnxEnableWebGPU != newCfg.Motion.OnnxEnableWebGPU ||
		oldCfg.Motion.OnnxEnableCoreMl != newCfg.Motion.OnnxEnableCoreMl ||
		oldCfg.Motion.OnnxGPUDeviceID != newCfg.Motion.OnnxGPUDeviceID ||
		oldCfg.Motion.EmbeddedObjectScript != newCfg.Motion.EmbeddedObjectScript ||
		oldCfg.Motion.NetworkObjectDetectServer != newCfg.Motion.NetworkObjectDetectServer ||
		oldCfg.StatisticsInterval != newCfg.StatisticsInterval

	// Hot-apply runtime-safe settings immediately
	if newCfg.Motion.EveryNthFrame > 0 {
		runtimeConfig.EveryNthFrame = int(newCfg.Motion.EveryNthFrame)
	}
	if newCfg.Motion.EventGap <= 0 {
		newCfg.Motion.EventGap = 5
	}
	if newCfg.PrintDebug == "" {
		newCfg.PrintDebug = "error"
	}

	newCfg.Events.ScriptPath = normalizeScriptPath(newCfg.Events.ScriptPath)
	newCfg.StatisticsScript = normalizeScriptPath(newCfg.StatisticsScript)
	newCfg.Storage_Purge.PurgeRoutine = normalizeScriptPath(newCfg.Storage_Purge.PurgeRoutine)

	globalConfig = newCfg
	firescrewServe.SetLogLevel(string(newCfg.PrintDebug))
	Log("notice", fmt.Sprintf("Configuration hot-reloaded from %s (restartRequired=%t)", path, restartRequired))
	return restartRequired, nil
}

func restartSelf() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	Log("notice", "Restarting Firescrew process...")
	if runtimeConfig.MotionTriggered {
		endMotionEvent()
		time.Sleep(300 * time.Millisecond)
	}

	cmd := exec.Command(exePath, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Start(); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}

func shutdownSelf() error {
	Log("notice", "Shutting down Firescrew process via WebUI...")
	if runtimeConfig.MotionTriggered {
		endMotionEvent()
		time.Sleep(300 * time.Millisecond)
	}
	os.Exit(0)
	return nil
}
