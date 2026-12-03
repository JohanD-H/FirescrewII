# ==============================================================================
# USER CONFIGURATION (Customize your storage backend here!)
# ==============================================================================
$doCsv      = $true
$csvFile    = ".\logs\firescrew_stats.csv"

# Optional: SQLite example (requires sqlite3.exe in PATH)
$doSqlite   = $false
$sqliteDb   = ".\logs\firescrew_stats.db"

# Logging verbosity
$doInfo     = $false
$doDebug    = $false
# ==============================================================================

# For quick testing run this script with:
# '{"type":"inferencing_avg","timestamp":"2026-12-02T19:29:00-05:00","camera_name":"Driveway","inference_avg":74.2,"inference_min":58,"inference_max":112,"ceiling":200,"frames_processed":750,"inference_count":750,"objects_detected":12,"uptime_seconds":300,"total_frames":750,"total_inferences":750,"total_objects":12}' | .\Scripts\Stats_Routine.ps1


# Read JSON payload directly from standard input (stdin)
$jsonInput = [Console]::In.ReadToEnd()

if ([string]::IsNullOrWhiteSpace($jsonInput)) {
    Write-Output "[STATS ERROR] No JSON input received via stdin."
    exit 1
}

try {
    $stats = ConvertFrom-Json $jsonInput

    if ($doDebug) { Write-Output "[STATS DEBUG] JSON: $jsonInput" }

    # Extract all interval & lifetime counters with safe defaults (due to Go omitempty)
    function ValOrZero($val) { if ($null -ne $val) { return $val } return 0 }

    $row = [PSCustomObject]@{
        timestamp           = $stats.timestamp
        camera_name         = $stats.camera_name
        uptime_seconds      = [int64](ValOrZero $stats.uptime_seconds)
        inference_avg_ms    = [double](ValOrZero $stats.inference_avg)
        inference_min_ms    = [double](ValOrZero $stats.inference_min)
        inference_max_ms    = [double](ValOrZero $stats.inference_max)
        ceiling_ms          = [int](ValOrZero $stats.ceiling)
        frames_processed    = [int](ValOrZero $stats.frames_processed)
        inference_count     = [int](ValOrZero $stats.inference_count)
        objects_detected    = [int](ValOrZero $stats.objects_detected)
        motion_events       = [int](ValOrZero $stats.motion_events)
        inference_warnings  = [int](ValOrZero $stats.inference_warnings)
        stream_restarts     = [int](ValOrZero $stats.stream_restarts)
        purged_files        = [int](ValOrZero $stats.purged_files)
        total_frames        = [int](ValOrZero $stats.total_frames)
        total_inferences    = [int](ValOrZero $stats.total_inferences)
        total_objects       = [int](ValOrZero $stats.total_objects)
        total_motion_events = [int](ValOrZero $stats.total_motion_events)
        total_warnings      = [int](ValOrZero $stats.total_warnings)
        total_restarts      = [int](ValOrZero $stats.total_restarts)
        total_purged_files  = [int](ValOrZero $stats.total_purged_files)
    }

    if ($doInfo) {
        Write-Output "[STATS INFO] [$($row.camera_name)] Avg: $($row.inference_avg_ms)ms | Frames: $($row.frames_processed) | Objects: $($row.objects_detected) | Restarts: $($row.stream_restarts)"
    }

    # 1. Append to CSV file (auto-creates directory & headers on first run)
    if ($doCsv) {
        $csvDir = Split-Path -Parent $csvFile
        if ($csvDir -and -not (Test-Path $csvDir)) {
            New-Item -ItemType Directory -Path $csvDir -Force | Out-Null
        }
        $row | Export-Csv -Path $csvFile -Append -NoTypeInformation
    }

    # 2. Optional SQLite insertion example
    if ($doSqlite) {
        $dbDir = Split-Path -Parent $sqliteDb
        if ($dbDir -and -not (Test-Path $dbDir)) {
            New-Item -ItemType Directory -Path $dbDir -Force | Out-Null
        }

        $safeCam = ($row.camera_name -replace "'", "''")
        $sql = @"
CREATE TABLE IF NOT EXISTS stats (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp TEXT,
    camera_name TEXT,
    uptime_seconds INTEGER,
    inference_avg_ms REAL,
    inference_min_ms REAL,
    inference_max_ms REAL,
    ceiling_ms INTEGER,
    frames_processed INTEGER,
    inference_count INTEGER,
    objects_detected INTEGER,
    motion_events INTEGER,
    inference_warnings INTEGER,
    stream_restarts INTEGER,
    purged_files INTEGER,
    total_frames INTEGER,
    total_inferences INTEGER,
    total_objects INTEGER,
    total_motion_events INTEGER,
    total_warnings INTEGER,
    total_restarts INTEGER,
    total_purged_files INTEGER
);
INSERT INTO stats (
    timestamp, camera_name, uptime_seconds,
    inference_avg_ms, inference_min_ms, inference_max_ms, ceiling_ms,
    frames_processed, inference_count, objects_detected, motion_events,
    inference_warnings, stream_restarts, purged_files,
    total_frames, total_inferences, total_objects, total_motion_events,
    total_warnings, total_restarts, total_purged_files
) VALUES (
    '$($row.timestamp)', '$safeCam', $($row.uptime_seconds),
    $($row.inference_avg_ms), $($row.inference_min_ms), $($row.inference_max_ms), $($row.ceiling_ms),
    $($row.frames_processed), $($row.inference_count), $($row.objects_detected), $($row.motion_events),
    $($row.inference_warnings), $($row.stream_restarts), $($row.purged_files),
    $($row.total_frames), $($row.total_inferences), $($row.total_objects), $($row.total_motion_events),
    $($row.total_warnings), $($row.total_restarts), $($row.total_purged_files)
);
"@
        $sql | sqlite3 $sqliteDb
    }
}
catch {
    Write-Output "[STATS ERROR] Error processing statistics payload: $_"
    exit 1
}
