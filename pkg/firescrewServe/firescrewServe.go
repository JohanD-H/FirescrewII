package firescrewServe

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
    "os/exec"
	"path/filepath"
	"regexp"
    "runtime"
	"sort"
	"strconv"
	"strings"
    "sync"
	"time"

	"github.com/tj/go-naturaldate"
)

/* //go:embed static/*
var staticFiles embed.FS
*/
var mediaPath string
var weekStartDay string

type FileData struct {
	ID          string    `json:"ID"`
	MotionStart string    `json:"MotionStart"`
	MotionEnd   string    `json:"MotionEnd"`
	Objects     []Objects `json:"Objects"`
	Snapshots   []string  `json:"Snapshots"`
	VideoFile   string    `json:"VideoFile"`
	CameraName  string    `json:"CameraName"`
}

type Objects struct {
	BBox       BBox    `json:"BBox"`
	Center     Center  `json:"Center"`
	Area       int     `json:"Area"`
	LastMoved  string  `json:"LastMoved"`
	Class      string  `json:"Class"`
	Confidence float64 `json:"Confidence"`
}

type BBox struct {
	Min Coords `json:"Min"`
	Max Coords `json:"Max"`
}

type Coords struct {
	X int `json:"X"`
	Y int `json:"Y"`
}

type Center struct {
	X int `json:"X"`
	Y int `json:"Y"`
}

// LogFunc can be assigned by the caller (e.g., main.Log) to unify logging and printDebug filtering.
var LogFunc func(level, msg string)
var currentLogLevel = "info"

var logLevels = map[string]int{
	"error":   1,
	"warning": 2,
	"event":   3,
	"notice":  4,
	"info":    5,
	"debug":   6,
}

var configFilePath string

// Callbacks wired up by main.go
var GetLiveSnapshotFunc func() ([]byte, error)
var ReloadConfigFunc func(path string) (restartRequired bool, err error)
var RestartProcessFunc func() error
var ShutdownProcessFunc func() error

type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

var (
	logBufferMu  sync.RWMutex
	logBuffer    []LogEntry
	maxLogBuffer = 1000
)

var LiveStreamHandler http.Handler

// AppendLog stores a log entry in the in-memory ring buffer for the WebUI
func AppendLog(timestamp, level, msg string) {
	logBufferMu.Lock()
	defer logBufferMu.Unlock()

	logBuffer = append(logBuffer, LogEntry{
		Timestamp: timestamp,
		Level:     strings.ToUpper(level),
		Message:   msg,
	})

	if len(logBuffer) > maxLogBuffer {
		// Trim oldest entries to stay capped at maxLogBuffer
		logBuffer = logBuffer[len(logBuffer)-maxLogBuffer:]
	}
}

// SetConfigPath lets main.go register the active JSON config path
func SetConfigPath(path string) {
	configFilePath = path
}

// GET /api/config -> returns raw config JSON
// POST /api/config -> validates JSON, backs up old file, writes formatted JSON, and hot-reloads
func configHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if configFilePath == "" {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "No configuration file path was provided to the WebUI server.",
		})
		return
	}

	switch r.Method {
	case http.MethodGet:
		data, err := os.ReadFile(configFilePath)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
			return
		}
		// Return raw JSON directly so all fields map cleanly to the UI
		w.Write(data)

	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
			return
		}

		// Validate & pretty-print the JSON
		var parsed any
		if err := json.Unmarshal(body, &parsed); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Invalid JSON: " + err.Error()})
			return
		}

		prettyJSON, err := json.MarshalIndent(parsed, "", "  ")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
			return
		}

		// Create a backup before overwriting
		if existing, err := os.ReadFile(configFilePath); err == nil {
			_ = os.WriteFile(configFilePath+".bak", existing, 0644)
		}

		if err := os.WriteFile(configFilePath, prettyJSON, 0644); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
			return
		}

		restartRequired := false
		if ReloadConfigFunc != nil {
			var reloadErr error
			restartRequired, reloadErr = ReloadConfigFunc(configFilePath)
			if reloadErr != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]any{
					"success": false,
					"error":   "Saved to disk, but validation/reload failed: " + reloadErr.Error(),
				})
				return
			}
		}

		json.NewEncoder(w).Encode(map[string]any{
			"success":         true,
			"restartRequired": restartRequired,
		})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /api/snapshot -> returns latest live Lo-Res frame (or falls back to latest saved snapshot)
func snapshotHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	if GetLiveSnapshotFunc != nil {
		if jpegBytes, err := GetLiveSnapshotFunc(); err == nil && len(jpegBytes) > 0 {
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write(jpegBytes)
			return
		}
	}

	// Fallback (for -s standalone server mode): grab newest snap_*.jpg from mediaPath
	entries, err := os.ReadDir(mediaPath)
	if err == nil {
		var newestName string
		var newestTime time.Time
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasPrefix(entry.Name(), "snap_") && strings.HasSuffix(entry.Name(), ".jpg") {
				if info, err := entry.Info(); err == nil && info.ModTime().After(newestTime) {
					newestTime = info.ModTime()
					newestName = entry.Name()
				}
			}
		}
		if newestName != "" {
			http.ServeFile(w, r, filepath.Join(mediaPath, newestName))
			return
		}
	}

	http.Error(w, "No live frame or snapshot available", http.StatusNotFound)
}

// POST /api/restart -> triggers clean process restart
func restartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if RestartProcessFunc == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "Process restart is not available in this mode.",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"success": true})

	go func() {
		time.Sleep(350 * time.Millisecond)
		if err := RestartProcessFunc(); err != nil {
			Log("error", fmt.Sprintf("Failed to restart process: %v", err))
		}
	}()
}

func SetLogLevel(level string) {
	normalized := strings.ToLower(strings.TrimSpace(level))
	if _, ok := logLevels[normalized]; ok {
		currentLogLevel = normalized
	}
}

func Log(level, msg string) {
	if LogFunc != nil {
		LogFunc(level, msg)
		return
	}

	threshold, ok := logLevels[currentLogLevel]
	if !ok {
		threshold = logLevels["error"]
	}

	msgPriority, exists := logLevels[strings.ToLower(level)]
	if exists && msgPriority > threshold {
		return
	}

	timestamp := time.Now().Format("15:04:05")
	AppendLog(timestamp, level, msg)
    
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

func logsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		logBufferMu.RLock()
		snapshot := make([]LogEntry, len(logBuffer))
		copy(snapshot, logBuffer)
		logBufferMu.RUnlock()

		// Support plain-text file download (?download=1)
		if r.URL.Query().Get("download") == "1" {
			var sb strings.Builder
			for _, entry := range snapshot {
				sb.WriteString(fmt.Sprintf("%s [%s] %s\n", entry.Timestamp, entry.Level, entry.Message))
			}
			filename := fmt.Sprintf("firescrew_logs_%s.log", time.Now().Format("20060102_150405"))
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
			w.Write([]byte(sb.String()))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"logs":    snapshot,
		})

	case http.MethodDelete:
		logBufferMu.Lock()
		logBuffer = nil
		logBufferMu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"success": true})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func loadData(folder string) ([]FileData, error) {
	type timedFileData struct {
		data      FileData
		startTime time.Time
	}

	var items []timedFileData

	err := filepath.Walk(folder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && filepath.Ext(path) == ".json" {
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			byteValue, err := io.ReadAll(file)
			file.Close()
			if err != nil {
				return err
			}

			var fileData FileData
			if err = json.Unmarshal(byteValue, &fileData); err != nil {
				return fmt.Errorf("error parsing JSON from file %s: %w", path, err)
			}

			startTime, err := time.Parse(time.RFC3339, fileData.MotionStart)
			if err != nil {
				// Skip malformed/non-event JSON files gracefully instead of crashing the server with log.Fatal
				Log("warning", fmt.Sprintf("Skipping %s with invalid MotionStart (%s): %v", path, fileData.MotionStart, err))
				return nil
			}

			// Check if .mp4 version of the file exists and replace VideoFile with it
			mp4FilePath := strings.TrimSuffix(fileData.VideoFile, filepath.Ext(fileData.VideoFile)) + ".mp4"
			if _, err := os.Stat(filepath.Join(folder, mp4FilePath)); err == nil {
				fileData.VideoFile = mp4FilePath
			}

			items = append(items, timedFileData{
				data:      fileData,
				startTime: startTime,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// Sort once after all files are loaded (newest first)
	sort.Slice(items, func(i, j int) bool {
		return items[i].startTime.After(items[j].startTime)
	})

	data := make([]FileData, len(items))
	for i, item := range items {
		data[i] = item.data
	}

	return data, nil
}


func ParseDateRangePrompt(prompt string) (time.Time, time.Time, error) {
	// Regular expression to match "from ... to ..." or "between ... and ..."
    // Use non-greedy operators and restrict matching bounds
    re := regexp.MustCompile(`(?i)^(from|between)\s+(.*?)\s+(to|and)\s+(.*)$`)
    matches := re.FindStringSubmatch(prompt)
	//re := regexp.MustCompile(`(?i)(from|between)\s+(.*?)\s+(to|and)\s+(.*)`)
	//matches := re.FindStringSubmatch(prompt)
    
    if matches == nil {
        normalizedPrompt := strings.ToLower(strings.TrimSpace(prompt))
        now := time.Now()
        weekday := int(now.Weekday()) // Sunday = 0, Monday = 1, ... Saturday = 6

        // DYNAMIC INTERCEPTOR: Catches "last/past X days/weeks/months/years"
        relativeRegex := regexp.MustCompile(`(?i)^(last|past)\s+(\d+)\s+(minute|hour|day|week|month|year)s?$`)
        if relMatches := relativeRegex.FindStringSubmatch(normalizedPrompt); relMatches != nil {
            count := 0
            fmt.Sscanf(relMatches[2], "%d", &count)
            unit := relMatches[3]

            // For sub-day units (minutes/hours), span exact rolling window up to right now
            if unit == "minute" {
                return now.Add(-time.Duration(count) * time.Minute), now, nil
            }
            if unit == "hour" {
                return now.Add(-time.Duration(count) * time.Hour), now, nil
            }

            var tStart time.Time
            // Default the end time to the absolute end of the current day
            tEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())

            switch unit {
            case "day":
                // e.g., "last 7 days" -> Go back 7 days from today
                tStart = now.AddDate(0, 0, -count)
            case "week":
                // e.g., "last 3 weeks" -> Go back X * 7 days
                tStart = now.AddDate(0, 0, -(count * 7))
            case "month":
                // e.g., "past 6 months" -> Go back X calendar months
                tStart = now.AddDate(0, -count, 0)
            case "year":
                // e.g., "last 2 years" -> Go back X calendar years
                tStart = now.AddDate(-count, 0, 0)
            }

            // Clean the start time to midnight of that targeted historical day
            tStart = time.Date(tStart.Year(), tStart.Month(), tStart.Day(), 0, 0, 0, 0, now.Location())
            return tStart, tEnd, nil
        }

        
        switch normalizedPrompt {
        case "weekend":
            daysToSaturday := 0
            if weekday == 0 { 
                // Today is Sunday (0). Saturday was 1 day ago.
                daysToSaturday = -1
            } else {
                // Today is Monday-Saturday (1-6). Slide back to the most recent Saturday.
                daysToSaturday = 6 - weekday
                if daysToSaturday > 0 { // If earlier in the week, look backward
                    daysToSaturday = -(weekday + 1)
                } else {
                    daysToSaturday = 0 // Today is Saturday
                }
            }

            satStart := now.AddDate(0, 0, daysToSaturday)
            tStart := time.Date(satStart.Year(), satStart.Month(), satStart.Day(), 0, 0, 0, 0, now.Location())
    
            // Set the end frame firmly to Sunday night at 11:59:59 PM
            sunEnd := tStart.AddDate(0, 0, 1)
            tEnd := time.Date(sunEnd.Year(), sunEnd.Month(), sunEnd.Day(), 23, 59, 59, 999999999, now.Location())
            return tStart, tEnd, nil

        case "this week", "week":
            var daysToStart int
        
            if weekStartDay == "monday" {
                // Monday start: If today is Sunday(0), Monday was 6 days ago.
                if weekday == 0 {
                    daysToStart = -6
                } else {
                    daysToStart = 1 - weekday
                }
            } else {
                // Sunday start: now.Weekday() naturally matches 0-offset for Sunday
                daysToStart = -weekday
            }

            weekStart := now.AddDate(0, 0, daysToStart)
            tStart := time.Date(weekStart.Year(), weekStart.Month(), weekStart.Day(), 0, 0, 0, 0, now.Location())
        
            // End time is always the end of the current day
            tEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())
            return tStart, tEnd, nil

        case "last week":
            var daysToThisWeekStart int
        
            if weekStartDay == "monday" {
                if weekday == 0 {
                    daysToThisWeekStart = -6
                } else {
                    daysToThisWeekStart = 1 - weekday
                }
            } else {
                daysToThisWeekStart = -weekday
            }

            // Jump back a full 7 days from the start of *this* week
            lastWeekStart := now.AddDate(0, 0, daysToThisWeekStart-7)
            tStart := time.Date(lastWeekStart.Year(), lastWeekStart.Month(), lastWeekStart.Day(), 0, 0, 0, 0, now.Location())

            // End on the 7th day (Saturday if Sunday-start, Sunday if Monday-start) at 23:59:59
            lastWeekEnd := tStart.AddDate(0, 0, 6)
            tEnd := time.Date(lastWeekEnd.Year(), lastWeekEnd.Month(), lastWeekEnd.Day(), 23, 59, 59, 999999999, now.Location())
            return tStart, tEnd, nil
                
        case "this month", "month":
            // Start of the current month at 00:00:00
            tStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
            
            // End exactly at the final millisecond of today
            tEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())
            return tStart, tEnd, nil

        case "last month":
            // Jump back 1 month from the 1st of this month to easily find last month's timeline
            firstOfThisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
            lastMonthStart := firstOfThisMonth.AddDate(0, -1, 0)
            tStart := time.Date(lastMonthStart.Year(), lastMonthStart.Month(), 1, 0, 0, 0, 0, now.Location())

            // To find the exact last day of last month, step backward 1 nanosecond from the 1st of this month!
            tEnd := firstOfThisMonth.Add(time.Duration(-1))
            return tStart, tEnd, nil

        /* Know you are asking for a whole year of files! */
        case "this year", "year":
            // Start of the current year (Jan 1st) at 00:00:00
            tStart := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())
            
            // End exactly at the final millisecond of today
            tEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())
            return tStart, tEnd, nil

        /* Know you are asking for a whole year of files! */
        case "last year":
            // Full strict calendar year bracket for the previous year (Jan 1 00:00:00 -> Dec 31 23:59:59)
            tStart := time.Date(now.Year()-1, time.January, 1, 0, 0, 0, 0, now.Location())
            tEnd := time.Date(now.Year()-1, time.December, 31, 23, 59, 59, 999999999, now.Location())
            return tStart, tEnd, nil
        }
        
        // --- Original fallback logic  ---
        // Try to use basetime to atleast give full day range
        baseTime, err := parseSingleDateString(prompt)
        if err != nil {
            return time.Time{}, time.Time{}, err
        }
            
  		if baseTime.Hour() == 0 && baseTime.Minute() == 0 {
		  tStart := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), 0, 0, 0, 0, baseTime.Location())
		  tEnd := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), 23, 59, 59, 999999999, baseTime.Location())
		  return tStart, tEnd, nil
		} else { 
			tStart := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), baseTime.Hour(), baseTime.Minute(), 0, 0, baseTime.Location())
			tEnd := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), baseTime.Hour()+1, baseTime.Minute(), 0, 0, baseTime.Location())
			return tStart, tEnd, nil
		}
	}
   
    /*
	if matches == nil {
		// Try to use basetime to atleast give full day range
		baseTime, err := parseSingleDateString(prompt)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}

		if baseTime.Hour() == 0 && baseTime.Minute() == 0 {
			tStart := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), 0, 0, 0, 0, baseTime.Location())
			tEnd := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), 23, 59, 59, 999999999, baseTime.Location())
			return tStart, tEnd, nil
		} else { 
			tStart := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), baseTime.Hour(), baseTime.Minute(), 0, 0, baseTime.Location())
			tEnd := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), baseTime.Hour()+1, baseTime.Minute(), 0, 0, baseTime.Location())
			return tStart, tEnd, nil
		}
	}
    */

    // Explicitly log the groups
    Log("debug", fmt.Sprintf("Full Match: %s", matches[0]))
    Log("debug", fmt.Sprintf("Operator 1: %s", matches[1]))
    Log("debug", fmt.Sprintf("Start Str: %s", matches[2]))
    Log("debug", fmt.Sprintf("Operator 2: %s", matches[3]))
    Log("debug", fmt.Sprintf("End Str: %s", matches[4]))

	// Extract the start and end time strings
	startStr := strings.TrimSpace(matches[2])
	endStr := strings.TrimSpace(matches[4])
    
    Log("debug", fmt.Sprintf("StartStr: %s, endStr: %s\n", startStr, endStr))
    //fmt.Printf("[DEBUG] startStr: %s, endStr: %s\n", startStr, endStr)

	// Parse the start and end times cleanly using our fall-through layout checker
	tStart, err := parseSingleDateString(startStr)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	tEnd, err := parseSingleDateString(endStr)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
    
    // If the end date has no time specified (defaults to midnight),
	// automatically extend it to 23:59:59 so it includes the full day's worth of videos!
	if tEnd.Hour() == 0 && tEnd.Minute() == 0 && tEnd.Second() == 0 {
		tEnd = time.Date(
			tEnd.Year(), tEnd.Month(), tEnd.Day(), 
			23, 59, 59, 999999999, // 11:59:59 PM
			tEnd.Location(),
		)
	}
    
	return tStart, tEnd, nil
}

// Helper function to handle fallback checking between strict timestamps and natural speech
func parseSingleDateString(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)

	// 1. INTERCEPT PARTIAL DATES (e.g., "11/7", "5-21", "11/07")
	// Matches 1 or 2 digits, a separator (/ or -), and another 1 or 2 digits
	partialDateRegex := regexp.MustCompile(`^(\d{1,2})[/\-](\d{1,2})$`)
	if partialMatches := partialDateRegex.FindStringSubmatch(dateStr); partialMatches != nil {
		currentYear := time.Now().Year()
		// Reconstruct as a clean "YYYY-MM-DD" string
		dateStr = fmt.Sprintf("%d-%s-%s", currentYear, partialMatches[1], partialMatches[2])
	}

	// Define acceptable numeric layouts. Go landmarks require 2006-01-02 pattern styling
	layouts := []string{
		"2006-1-2 15:04",    // e.g. "2026-11-7 00:00"
		"2006-1-2",          // e.g. "2026-11-7"
		"2006/1/2 15:04",    
		"2006/1/2",
	}

	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, dateStr, time.Local); err == nil {
			return t, nil
		}
	}

	// If none of the strict formats match, safely hand off to the natural language parsing library!
	return naturaldate.Parse(dateStr, time.Now())
}

/*
func ParseDateRangePrompt(prompt string) (time.Time, time.Time, error) {
	// Regular expression to match "from ... to ..." or "between ... and ..."
	re := regexp.MustCompile(`(?i)(from|between)\s+(.*?)\s+(to|and)\s+(.*)`)
	matches := re.FindStringSubmatch(prompt)
	if matches == nil {
		// Try to use basetime to atleast give full day range
		baseTime, err := naturaldate.Parse(prompt, time.Now())
		if err != nil {
			return time.Time{}, time.Time{}, err
		}

		// If baseTime hour/minute set to 00 then set tStart to 00:00:00 and tEnd to 23:59:59
		if baseTime.Hour() == 0 && baseTime.Minute() == 0 {
			tStart := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), 0, 0, 0, 0, baseTime.Location())
			tEnd := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), 23, 59, 59, 999999999, baseTime.Location())
			return tStart, tEnd, nil
		} else { // Use HH:MM from basetime as start time, endTime should be +1 hour
			tStart := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), baseTime.Hour(), baseTime.Minute(), 0, 0, baseTime.Location())
			tEnd := time.Date(baseTime.Year(), baseTime.Month(), baseTime.Day(), baseTime.Hour()+1, baseTime.Minute(), 0, 0, baseTime.Location())
			return tStart, tEnd, nil
		}
	}

	//fmt.Printf("matches: %v\n", matches)
    log("debug", fmt.Sprintf("matches: %v\n", matches))

	// Extract the start and end time strings
	startStr := matches[2]
	endStr := matches[4]

	// fmt.Printf("startStr: %s\n", startStr)
	// fmt.Printf("endStr: %s\n", endStr)
    log("debug", fmt.Sprintf("startStr: %s, endStr: %s\n", startStr, endStr))

	// Parse the start and end times
	tStart, err := naturaldate.Parse(startStr, time.Now())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	tEnd, err := naturaldate.Parse(endStr, time.Now())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	return tStart, tEnd, nil
}
*/

func promptHandler(w http.ResponseWriter, r *http.Request) {
	type Tag struct {
		Tag  string `json:"tag"`
		Type string `json:"type"`
	}

	type retObj struct {
		Success   bool       `json:"success"`
		Error     string     `json:"error"`
		TimeStart string     `json:"timeStart"`
		TimeEnd   string     `json:"timeEnd"`
		Tags      []Tag      `json:"tags"`
		Data      []FileData `json:"data"`
	}

	prompt := r.URL.Query().Get("prompt")
	if prompt == "" {
		http.Error(w, "prompt parameter is required", http.StatusBadRequest)
		return
	}

	// Strip all punctuation (Preserving hyphens and slashes for valid date patterns)
	prompt = strings.Map(func(r rune) rune {
		// Whitelisted '-' and '/' at the end of the matching sequence
		if strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 : -/", r) {
			return r
		}
		return -1
	}, prompt)

	// fmt.Printf("prompt: %s\n", prompt)
	Log("info", fmt.Sprintf("Prompt: %s", prompt))

	data, err := loadData(mediaPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	Log("debug", fmt.Sprintf("Loaded %d files", len(data)))

    Log("info", fmt.Sprintf("Prompt: %s", prompt))
	tStart, tEnd, err := ParseDateRangePrompt(prompt)
	if err != nil {
		Log("error", fmt.Sprintf("Error parsing date range prompt: %s", err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	Log("info", fmt.Sprintf("parsed start time: %v", tStart))
	Log("info", fmt.Sprintf("parsed end time: %v", tEnd))

	words := strings.Fields(prompt)
	var tags []Tag

	for _, word := range words {
		for _, fileData := range data {
			if word == fileData.CameraName {
				tags = append(tags, Tag{Tag: word, Type: "camera"})
				break
			}
		}
		for _, fileData := range data {
			for _, object := range fileData.Objects {
				singularWord := singular(word)
				if singularWord == object.Class {
					tags = append(tags, Tag{Tag: singularWord, Type: "class"})
					break
				}
			}
		}
	}

	uniqueTags := make(map[string]bool)
	var uniqueTagsList []Tag
	for _, tag := range tags {
		if !uniqueTags[tag.Tag] {
			uniqueTags[tag.Tag] = true
			uniqueTagsList = append(uniqueTagsList, tag)
		}
	}
	tags = uniqueTagsList

	var filteredData []FileData
	for _, fileData := range data {
		motionStart, err := time.Parse(time.RFC3339, fileData.MotionStart)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if (motionStart.After(tStart) || motionStart.Equal(tStart)) && motionStart.Before(tEnd) {
			if len(tags) == 0 {
				filteredData = append(filteredData, fileData)
			} else {
				match := false
				for _, tag := range tags {
					if tag.Type == "camera" && fileData.CameraName == singular(tag.Tag) {
						match = true
						break
					}
					if tag.Type == "class" {
						for _, object := range fileData.Objects {
							if object.Class == singular(tag.Tag) {
								match = true
								break
							}
						}
					}
					if match {
						break
					}
				}
				if match {
					filteredData = append(filteredData, fileData)
				}
			}
		}
	}

	Log("info", fmt.Sprintf("Returning %d events", len(filteredData)))
	if filteredData == nil {
		filteredData = []FileData{}
	}

	ret := retObj{
		Success:   true,
		TimeStart: tStart.Format(time.RFC3339),
		TimeEnd:   tEnd.Format(time.RFC3339),
		Tags:      tags,
		Data:      filteredData,
	}

	json.NewEncoder(w).Encode(ret)
}

func singular(word string) string {
	irregularPlurals := map[string]string{
		"people": "person",
		"mice":   "mouse",
	}

	lowerWord := strings.ToLower(word)

	// Check if the word is in irregular plurals
	if singularWord, ok := irregularPlurals[lowerWord]; ok {
		return singularWord
	}

	// Else, just remove the "s" at the end if it's there
	wordLength := len(lowerWord)
	if lowerWord[wordLength-1] == 's' {
		return lowerWord[:wordLength-1]
	}

	// Return the word as it is if it's not plural
	return word
}

type httpRange struct {
	start, length int64
}

func (r *httpRange) contentRange(size int64) string {
	return fmt.Sprintf("bytes %d-%d/%d", r.start, r.start+r.length-1, size)
}

func rangeVideo(w http.ResponseWriter, req *http.Request) {

	// Get the requested file's path
	requestedFilePath := mediaPath + strings.TrimPrefix(req.URL.Path, "/rec/")

	// Check if .mp4 version of the file exists
	mp4FilePath := strings.TrimSuffix(requestedFilePath, filepath.Ext(requestedFilePath)) + ".mp4"
	if _, err := os.Stat(mp4FilePath); err == nil {
		// If it exists, serve the .mp4 version instead
		// Log("debug", fmt.Sprintf("Serving .mp4 file: %s", mp4FilePath))
		requestedFilePath = mp4FilePath // Replace with .mp4 file path
	}

	// Determine Content-Type based on file extension
	var contentType string
	switch filepath.Ext(requestedFilePath) {
	case ".ts":
		contentType = "video/MP2T"
	case ".mp4":
		contentType = "video/mp4"
	default:
		contentType = "application/octet-stream" // Fallback content type
	}

	// Open the requested file
	f, err := os.Open(requestedFilePath)
	if err != nil {
		Log("error", fmt.Sprintf("Unable to open video file: %s", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	// Get the file size
	fi, err := f.Stat()
	if err != nil {
		Log("error", fmt.Sprintf("Unable to get file info: %s", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	size := fi.Size()

	// Prepare to serve the entire file
	ra := &httpRange{
		start:  0,
		length: size,
	}

	// Check for a Range header in the request
	rangeHeader := req.Header.Get("Range")
	if rangeHeader != "" {
		// If a range is specified, parse it
		ranges := strings.Split(rangeHeader, "=")[1]
		rangesSplit := strings.Split(ranges, "-")
		start, err := strconv.ParseInt(rangesSplit[0], 10, 64)
		if err != nil {
			// log.Printf("Unable to parse range: %s", err)
			Log("error", fmt.Sprintf("Unable to parse range: %s", err))
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var end int64
		if rangesSplit[1] == "" {
			end = size - 1
		} else {
			end, err = strconv.ParseInt(rangesSplit[1], 10, 64)
			if err != nil {
				Log("error", fmt.Sprintf("Unable to parse range: %s", err))
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		// Update the range to serve
		ra.start = start
		ra.length = end - start + 1
	}

	// Set response headers
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Length", strconv.FormatInt(ra.length, 10))
	w.Header().Set("Content-Range", ra.contentRange(size))
	w.WriteHeader(http.StatusPartialContent)

	// Serve the specified range of the file
	if req.Method != http.MethodHead {
		f.Seek(ra.start, 0)
		io.CopyN(w, f, ra.length)
	}
}

// Serve images
func serveImages(w http.ResponseWriter, r *http.Request) {
	// Strip /images
	requestFile := strings.TrimPrefix(r.URL.Path, "/images/")
	img := mediaPath + requestFile
	file, err := os.Open(img)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "image/jpeg") //set the content type header to the appropriate image format
	_, err = io.Copy(w, file)                    // write the file to the response
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// DetectOSWeekStartDay reads host regional profiles to determine the starting day
func DetectOSWeekStartDay() string {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("reg", "query", `HKCU\Control Panel\International`, "/v", "iFirstDayOfWeek")
		out, err := cmd.Output()
		if err == nil {
			outputStr := strings.TrimSpace(string(out))
			// Split by whitespace to isolate the trailing value (e.g., ["iFirstDayOfWeek", "REG_SZ", "0"])
			fields := strings.Fields(outputStr)
			if len(fields) > 0 {
				lastField := fields[len(fields)-1]
				if lastField == "0" {
					return "monday"
				}
				if lastField == "6" {
					return "sunday"
				}
			}
		}

	case "darwin": // macOS
		cmd := exec.Command("defaults", "read", "-g", "AppleFirstWeekday")
		out, err := cmd.Output()
		if err == nil {
			res := strings.TrimSpace(string(out))
			if res == "2" {
				return "monday"
			}
			if res == "1" {
				return "sunday"
			}
		}

	case "linux":
		cmd := exec.Command("locale", "first_weekday")
		out, err := cmd.Output()
		if err == nil {
			res := strings.TrimSpace(string(out))
			if res == "2" {
				return "monday"
			}
			if res == "1" {
				return "sunday"
			}
		}
	}

	// Safe structural fallback
	return "sunday"
}

// POST /api/shutdown -> triggers clean process exit
func shutdownHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if ShutdownProcessFunc == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "Process shutdown is not available in this mode.",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"success": true})

	go func() {
		time.Sleep(350 * time.Millisecond)
		if err := ShutdownProcessFunc(); err != nil {
			Log("error", fmt.Sprintf("Failed to shut down process: %v", err))
		}
	}()
}

func Serve(path string, addr string, webUIDir ...string) error {
	weekStartDay = DetectOSWeekStartDay()

	// If path doesnt end with / add it
	if path[len(path)-1:] != "/" {
		mediaPath = path + "/"
	} else {
		mediaPath = path
	}

	// Determine staticDir: use configured webUIDir if provided, otherwise default to <exeDir>/static
	var staticDir string
	if len(webUIDir) > 0 && strings.TrimSpace(webUIDir[0]) != "" {
		staticDir = filepath.Clean(webUIDir[0])
	} else {
		exePath, err := os.Executable()
		if err != nil {
			return err
		}
		staticDir = filepath.Join(filepath.Dir(exePath), "static")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/images/", serveImages)
	mux.HandleFunc("/rec/", rangeVideo)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	})

	fileServer := http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir)))
	mux.HandleFunc("/static/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fileServer.ServeHTTP(w, r)
	})

	mux.HandleFunc("/api", promptHandler)
    mux.HandleFunc("/api/browse", browseHandler)
	mux.HandleFunc("/api/config", configHandler)
	mux.HandleFunc("/api/snapshot", snapshotHandler)
	mux.HandleFunc("/api/restart", restartHandler)
	mux.HandleFunc("/api/logs", logsHandler)
    mux.HandleFunc("/api/shutdown", shutdownHandler)
	mux.HandleFunc("/api/stream", func(w http.ResponseWriter, r *http.Request) {
		if LiveStreamHandler == nil {
			http.Error(w, "Live output stream is disabled in configuration", http.StatusServiceUnavailable)
			return
		}
		LiveStreamHandler.ServeHTTP(w, r)
	})


	Log("info", fmt.Sprintf("Serving files from %s at %s (static dir: %s)", mediaPath, addr, staticDir))

	return http.ListenAndServe(addr, mux)
}

func browseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reqPath := strings.TrimSpace(r.URL.Query().Get("path"))
	mode := strings.TrimSpace(r.URL.Query().Get("mode")) // "dir" or "file"

	if reqPath == "" {
		reqPath = "."
	}

	absPath, err := filepath.Abs(reqPath)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
		return
	}

	// If the user passed a file path, browse its parent directory
	if info, err := os.Stat(absPath); err == nil && !info.IsDir() {
		absPath = filepath.Dir(absPath)
	}

	entries, err := os.ReadDir(absPath)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
		return
	}

	type fsItem struct {
		Name  string `json:"name"`
		Path  string `json:"path"`
		IsDir bool   `json:"isDir"`
	}

	var items []fsItem
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		isDir := entry.IsDir()
		if !isDir {
			if mode == "dir" {
				continue
			}
			ext := strings.ToLower(filepath.Ext(name))
			switch mode {
			case "script":
				if ext != ".ps1" && ext != ".sh" && ext != ".bat" && ext != ".cmd" && ext != ".py" && ext != ".xx" {
					continue
				}
			default: // "file" (AI models)
				if ext != ".onnx" && ext != ".tflite" {
					continue
				}
			}
		}
		items = append(items, fsItem{
			Name:  name,
			Path:  filepath.ToSlash(filepath.Join(absPath, name)),
			IsDir: isDir,
		})
	}

	parent := filepath.ToSlash(filepath.Dir(absPath))
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"current": filepath.ToSlash(absPath),
		"parent":  parent,
		"items":   items,
	})
}

// func main() {
// 	Serve("../../rec/hi", ":8080")
// }
