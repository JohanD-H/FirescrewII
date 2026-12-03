#!/usr/bin/env bash

# ==============================================================================
# USER CONFIGURATION (Fallback defaults if not provided in JSON payload)
# ==============================================================================
DEFAULT_TARGET_FOLDER="./rec/hi"
DEFAULT_RETENTION_DAYS=7

# Logging verbosity
DO_INFO=true
DO_DEBUG=false
# ==============================================================================

# To run this for testing outside of firescrew:
# printf '%s' '{"type":"storage_purge","camera_name":"Driveway","target_folder":"./rec/hi","retention_days":7}' | ./Scripts/Purge_Routine.sh

# Read JSON payload directly from standard input (stdin)
JSON_INPUT=$(cat)

if [[ -z "${JSON_INPUT//[[:space:]]/}" ]]; then
    echo "[PURGE ERROR] No JSON input received via stdin."
    exit 1
fi

if ! command -v jq >/dev/null 2>&1; then
    echo "[PURGE ERROR] 'jq' is required to parse JSON but is not installed."
    exit 1
fi

[[ "$DO_DEBUG" == true ]] && echo "[PURGE DEBUG] JSON: $JSON_INPUT"

CAMERA_NAME=$(printf '%s' "$JSON_INPUT"   | jq -r '.camera_name // ""')
TARGET_FOLDER=$(printf '%s' "$JSON_INPUT" | jq -r --arg def "$DEFAULT_TARGET_FOLDER" '.target_folder // $def')
RETENTION_DAYS=$(printf '%s' "$JSON_INPUT"| jq -r --arg def "$DEFAULT_RETENTION_DAYS" '.retention_days // $def')

if [[ "$DO_INFO" == true ]]; then
    echo "[PURGE INFO] Starting storage purge for camera '$CAMERA_NAME'."
    echo "[PURGE INFO] Target Folder: '$TARGET_FOLDER', Retention: $RETENTION_DAYS day(s)."
fi

if [[ ! -d "$TARGET_FOLDER" ]]; then
    echo "[PURGE ERROR] Target folder '$TARGET_FOLDER' does not exist."
    exit 1
fi

# Find and delete expired files while counting each successful deletion
PURGED_COUNT=0
while IFS= read -r -d '' file; do
    if rm -f -- "$file"; then
        ((PURGED_COUNT++))
        [[ "$DO_DEBUG" == true ]] && echo "[PURGE DEBUG] Deleted: $file"
    else
        echo "[PURGE WARNING] Failed to delete '$file'"
    fi
done < <(find "$TARGET_FOLDER" -type f \( -name "clip_*" -o -name "meta_*" -o -name "snap_*" \) -mtime +"$RETENTION_DAYS" -print0)

if [[ "$DO_INFO" == true ]]; then
    echo "[PURGE INFO] Storage purge complete. Removed $PURGED_COUNT expired file(s)."
fi

# Report purged count back to Firescrew's RuntimeStats
echo "[PURGED_COUNT] $PURGED_COUNT"
