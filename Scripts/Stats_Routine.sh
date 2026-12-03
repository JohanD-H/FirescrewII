#!/usr/bin/env bash

# ==============================================================================
# USER CONFIGURATION (Customize your storage backend here!)
# ==============================================================================
DO_CSV=true
CSV_FILE="./logs/firescrew_stats.csv"

# Optional: SQLite example (requires sqlite3 installed)
DO_SQLITE=false
SQLITE_DB="./logs/firescrew_stats.db"

# Logging verbosity
DO_INFO=false
DO_DEBUG=false
# ==============================================================================

# For quick testing, run script with command:
# printf '%s' '{"type":"inferencing_avg","timestamp":"2026-12-02T19:20:00-05:00","camera_name":"Driveway","inference_avg":74.2,"inference_min":58,"inference_max":112,"ceiling":200,"frames_processed":750,"inference_count":750,"objects_detected":12,"uptime_seconds":300,"total_frames":750,"total_inferences":750,"total_objects":12}' | ./Scripts/Stats_Routine.sh


# Read JSON payload directly from stdin
JSON_INPUT=$(cat)

if [[ -z "${JSON_INPUT//[[:space:]]/}" ]]; then
    echo "[STATS ERROR] No JSON input received via stdin."
    exit 1
fi

if ! command -v jq >/dev/null 2>&1; then
    echo "[STATS ERROR] 'jq' is required to parse JSON but is not installed."
    exit 1
fi

[[ "$DO_DEBUG" == true ]] && echo "[STATS DEBUG] JSON: $JSON_INPUT"

# Extract all fields in a single jq invocation (handles Go omitempty defaults cleanly)
IFS=$'\t' read -r \
    TIMESTAMP CAMERA_NAME UPTIME_SECONDS \
    INF_AVG INF_MIN INF_MAX CEILING \
    FRAMES INF_COUNT OBJECTS MOTION_EVENTS \
    INF_WARNINGS RESTARTS PURGED_FILES \
    TOT_FRAMES TOT_INFERENCES TOT_OBJECTS TOT_MOTION_EVENTS \
    TOT_WARNINGS TOT_RESTARTS TOT_PURGED_FILES < <(
    printf '%s' "$JSON_INPUT" | jq -r '[
        (.timestamp // ""),
        (.camera_name // ""),
        (.uptime_seconds // 0),
        (.inference_avg // 0),
        (.inference_min // 0),
        (.inference_max // 0),
        (.ceiling // 0),
        (.frames_processed // 0),
        (.inference_count // 0),
        (.objects_detected // 0),
        (.motion_events // 0),
        (.inference_warnings // 0),
        (.stream_restarts // 0),
        (.purged_files // 0),
        (.total_frames // 0),
        (.total_inferences // 0),
        (.total_objects // 0),
        (.total_motion_events // 0),
        (.total_warnings // 0),
        (.total_restarts // 0),
        (.total_purged_files // 0)
    ] | @tsv'
)

if [[ "$DO_INFO" == true ]]; then
    echo "[STATS INFO] [$CAMERA_NAME] Avg: ${INF_AVG}ms | Frames: $FRAMES | Objects: $OBJECTS | Restarts: $RESTARTS"
fi

# 1. Append to CSV file (auto-creates directory & header on first run)
if [[ "$DO_CSV" == true ]]; then
    mkdir -p "$(dirname "$CSV_FILE")"
    if [[ ! -f "$CSV_FILE" ]]; then
        echo "timestamp,camera_name,uptime_seconds,inference_avg_ms,inference_min_ms,inference_max_ms,ceiling_ms,frames_processed,inference_count,objects_detected,motion_events,inference_warnings,stream_restarts,purged_files,total_frames,total_inferences,total_objects,total_motion_events,total_warnings,total_restarts,total_purged_files" > "$CSV_FILE"
    fi
    SAFE_CAM_CSV="${CAMERA_NAME//\"/\"\"}"
    printf '"%s","%s",%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s\n' \
        "$TIMESTAMP" "$SAFE_CAM_CSV" "$UPTIME_SECONDS" \
        "$INF_AVG" "$INF_MIN" "$INF_MAX" "$CEILING" \
        "$FRAMES" "$INF_COUNT" "$OBJECTS" "$MOTION_EVENTS" \
        "$INF_WARNINGS" "$RESTARTS" "$PURGED_FILES" \
        "$TOT_FRAMES" "$TOT_INFERENCES" "$TOT_OBJECTS" "$TOT_MOTION_EVENTS" \
        "$TOT_WARNINGS" "$TOT_RESTARTS" "$TOT_PURGED_FILES" >> "$CSV_FILE"
fi

# 2. Optional SQLite insertion example
if [[ "$DO_SQLITE" == true ]]; then
    if command -v sqlite3 >/dev/null 2>&1; then
        mkdir -p "$(dirname "$SQLITE_DB")"
        SAFE_CAM_SQL="${CAMERA_NAME//\'/\'\'}"
        sqlite3 "$SQLITE_DB" <<SQL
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
    '$TIMESTAMP', '$SAFE_CAM_SQL', $UPTIME_SECONDS,
    $INF_AVG, $INF_MIN, $INF_MAX, $CEILING,
    $FRAMES, $INF_COUNT, $OBJECTS, $MOTION_EVENTS,
    $INF_WARNINGS, $RESTARTS, $PURGED_FILES,
    $TOT_FRAMES, $TOT_INFERENCES, $TOT_OBJECTS, $TOT_MOTION_EVENTS,
    $TOT_WARNINGS, $TOT_RESTARTS, $TOT_PURGED_FILES
);
SQL
    else
        echo "[STATS ERROR] DO_SQLITE is true, but 'sqlite3' is not installed."
    fi
fi
