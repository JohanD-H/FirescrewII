#!/usr/bin/env bash

# ==============================================================================
# USER CONFIGURATION (Customize your settings here!)
# ==============================================================================

# Define what to play during a motion-start/started event
DO_WAVE=true
WAV_FILE="./sounds/doorbell.wav"

DO_MP3=false
MP3_FILE="./sounds/alert.mp3"

DO_SOUNDS=false

# Text-to-speech settings
DO_SPEECH=false

# Automatic storage cleanup during motion-end/ended event
DO_CLEAN=true
TARGET_FOLDER="./rec/hi"
RETENTION_DAYS=7

# Logging verbosity
DO_INFO=true
DO_DEBUG=false

# ==============================================================================

# Read JSON payload directly from stdin
JSON_INPUT=$(cat)

if [[ -z "${JSON_INPUT//[[:space:]]/}" ]]; then
    echo "[SCRIPT ERROR] No JSON input received via stdin."
    exit 1
fi

# Verify jq is installed
if ! command -v jq >/dev/null 2>&1; then
    echo "[SCRIPT ERROR] 'jq' is required to parse JSON but is not installed."
    exit 1
fi

# Validate JSON syntax
if ! EVENT_TYPE=$(printf '%s' "$JSON_INPUT" | jq -er '.type' 2>/dev/null); then
    echo "[SCRIPT ERROR] Error parsing JSON input: $JSON_INPUT"
    exit 1
fi

# Detect Linux distribution (fedora, ubuntu, debian, macos, etc.)
DISTRO="unknown"
if [[ -r /etc/os-release ]]; then
    # Load ID and ID_LIKE in a subshell or read directly
    DISTRO=$(. /etc/os-release && printf '%s' "${ID:-unknown}")
elif [[ "$(uname -s)" == "Darwin" ]]; then
    DISTRO="macos"
fi

[[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Detected OS/Distro: '$DISTRO'"

[[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Event type: '$EVENT_TYPE'"

# Helper to check if an audio output device/server is available
has_audio_device() {
    # Native macOS always has audio output
    [[ "$DISTRO" == "macos" ]] && return 0
    # Linux ALSA sound cards present
    [[ -d /dev/snd ]] && [[ -n "$(ls -A /dev/snd 2>/dev/null)" ]] && return 0
    # PulseAudio or PipeWire socket active (e.g., WSLg or desktop Linux)
    [[ -n "$PULSE_SERVER" || -S "${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/pulse/native" || -S "${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/pipewire-0" ]] && return 0
    return 1
}

# Helper to play audio files cross-platform (Linux ALSA/Pulse/FFmpeg or macOS)
play_audio() {
    local file="$1"
    if [[ ! -f "$file" ]]; then
        echo "[SCRIPT ERROR] Audio file not found: $file"
        return 1
    fi

    if ! has_audio_device; then
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] No audio device available (headless/container); skipping $file."
        return 0
    fi

    # On WSL or Fedora, prefer paplay first to route cleanly through WSLg PulseAudio
    if [[ -n "$WSL_DISTRO_NAME" || "$DISTRO" == "fedora" ]] && command -v paplay >/dev/null 2>&1; then
        paplay "$file"
    elif command -v pw-play >/dev/null 2>&1; then
        pw-play "$file"
    elif command -v paplay >/dev/null 2>&1; then
        paplay "$file"
    elif command -v aplay >/dev/null 2>&1 && [[ "$file" == *.wav ]]; then
        aplay -q "$file"
    elif command -v mpg123 >/dev/null 2>&1 && [[ "$file" == *.mp3 ]]; then
        mpg123 -q "$file"
    elif command -v ffplay >/dev/null 2>&1; then
        ffplay -nodisp -autoexit -loglevel quiet "$file"
    elif command -v afplay >/dev/null 2>&1; then
        afplay "$file"
    else
        echo "[SCRIPT ERROR] No supported audio player found for $DISTRO."
        return 1
    fi
}

# Helper for Text-to-Speech
speak_text() {
    local text="$1"
    if ! has_audio_device; then
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] No audio device available (headless/container); skipping TTS."
        return 0
    fi

    if command -v espeak-ng >/dev/null 2>&1; then
        espeak-ng "$text"
    elif command -v espeak >/dev/null 2>&1; then
        espeak "$text"
    elif command -v spd-say >/dev/null 2>&1; then
        spd-say -w "$text"
    elif command -v say >/dev/null 2>&1; then
        say "$text"
    else
        echo "[SCRIPT ERROR] No TTS engine found (espeak-ng, spd-say, say)."
        return 1
    fi
}

case "$EVENT_TYPE" in
    motion_start|motion_started)
        [[ "$DO_INFO" == true ]]  && echo "[SCRIPT INFO] Motion start/started event detected."
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] JSON: $JSON_INPUT"

        TIMESTAMP=$(printf '%s' "$JSON_INPUT"   | jq -r '.timestamp // ""')
        ID=$(printf '%s' "$JSON_INPUT"          | jq -r '.id // ""')
        CAMERA_NAME=$(printf '%s' "$JSON_INPUT" | jq -r '.camera_name // ""')
        CLASSES=$(printf '%s' "$JSON_INPUT"     | jq -r '[.objects[]?.Class // .Objects[]?.Class] | join(", ")')
        CONFIDENCES=$(printf '%s' "$JSON_INPUT" | jq -r '[.objects[]?.Confidence // .Objects[]?.Confidence] | join(", ")')

        if [[ "$DO_INFO" == true ]]; then
            echo "[SCRIPT INFO] Timestamp: $TIMESTAMP"
            echo "[SCRIPT INFO] ID: $ID"
            echo "[SCRIPT INFO] Camera Name: $CAMERA_NAME"
            echo "[SCRIPT INFO] Classes: $CLASSES"
            echo "[SCRIPT INFO] Confidences: $CONFIDENCES"
        fi

        if [[ "$DO_SOUNDS" == true ]]; then
            printf '\a'
            [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Played terminal bell alert."
        fi

        if [[ "$DO_WAVE" == true ]]; then
            if play_audio "$WAV_FILE"; then
                [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Played $WAV_FILE successfully."
            fi
        fi

        if [[ "$DO_MP3" == true ]]; then
            if play_audio "$MP3_FILE"; then
                [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Played $MP3_FILE successfully."
            fi
        fi

        if [[ "$DO_SPEECH" == true ]]; then
            RESOLVED_TEXT="Motion is detected on the ${CAMERA_NAME}."
            if speak_text "$RESOLVED_TEXT"; then
                [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Text '$RESOLVED_TEXT' was spoken."
            fi
        fi
        ;;

    motion_end|motion_ended)
        [[ "$DO_INFO" == true ]]  && echo "[SCRIPT INFO] Motion end/ended event detected."
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] JSON: $JSON_INPUT"

        TIMESTAMP=$(printf '%s' "$JSON_INPUT"   | jq -r '.timestamp // ""')
        ID=$(printf '%s' "$JSON_INPUT"          | jq -r '.id // ""')
        CAMERA_NAME=$(printf '%s' "$JSON_INPUT" | jq -r '.camera_name // ""')
        VIDEO_FILE=$(printf '%s' "$JSON_INPUT"  | jq -r '.video_file // ""')
        CLASSES=$(printf '%s' "$JSON_INPUT"     | jq -r '[.objects[]?.Class // .Objects[]?.Class] | join(", ")')
        CONFIDENCES=$(printf '%s' "$JSON_INPUT" | jq -r '[.objects[]?.Confidence // .Objects[]?.Confidence] | join(", ")')

        if [[ "$DO_INFO" == true ]]; then
            echo "[SCRIPT INFO] Timestamp: $TIMESTAMP"
            echo "[SCRIPT INFO] ID: $ID"
            echo "[SCRIPT INFO] Camera Name: $CAMERA_NAME"
            echo "[SCRIPT INFO] Video file: $VIDEO_FILE"
            echo "[SCRIPT INFO] Classes: $CLASSES"
            echo "[SCRIPT INFO] Confidences: $CONFIDENCES"
        fi

        if [[ "$DO_CLEAN" == true ]]; then
            [[ "$DO_INFO" == true ]] && echo "[SCRIPT INFO] Storage cleanup starting."
            if [[ -d "$TARGET_FOLDER" ]]; then
                find "$TARGET_FOLDER" -type f \( -name "clip_*" -o -name "meta_*" -o -name "snap_*" \) -mtime +"$RETENTION_DAYS" -delete
                [[ "$DO_INFO" == true ]] && echo "[SCRIPT INFO] Storage cleanup complete. Purged clips older than $RETENTION_DAYS days."
            else
                echo "[SCRIPT ERROR] Folder path: '$TARGET_FOLDER' not found!"
            fi
        fi
        ;;

    motion_update|motion_updated)
        [[ "$DO_INFO" == true ]]  && echo "[SCRIPT INFO] Motion update event detected."
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] JSON: $JSON_INPUT"

        TIMESTAMP=$(printf '%s' "$JSON_INPUT"   | jq -r '.timestamp // ""')
        ID=$(printf '%s' "$JSON_INPUT"          | jq -r '.id // ""')
        CAMERA_NAME=$(printf '%s' "$JSON_INPUT" | jq -r '.camera_name // ""')
        CLASSES=$(printf '%s' "$JSON_INPUT"     | jq -r '[.objects[]?.Class // .Objects[]?.Class] | join(", ")')
        CONFIDENCES=$(printf '%s' "$JSON_INPUT" | jq -r '[.objects[]?.Confidence // .Objects[]?.Confidence] | join(", ")')

        if [[ "$DO_INFO" == true ]]; then
            echo "[SCRIPT INFO] Timestamp: $TIMESTAMP"
            echo "[SCRIPT INFO] ID: $ID"
            echo "[SCRIPT INFO] Camera Name: $CAMERA_NAME"
            echo "[SCRIPT INFO] Classes: $CLASSES"
            echo "[SCRIPT INFO] Confidences: $CONFIDENCES"
        fi
        ;;

    objects_detected|objects_predicted)
        [[ "$DO_INFO" == true ]]  && echo "[SCRIPT INFO] Object detected/predicted event detected."
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] JSON: $JSON_INPUT"

        TIMESTAMP=$(printf '%s' "$JSON_INPUT"   | jq -r '.timestamp // ""')
        CLASSES=$(printf '%s' "$JSON_INPUT"     | jq -r '[.predicted_objects[]?.class_name] | join(", ")')
        CONFIDENCES=$(printf '%s' "$JSON_INPUT" | jq -r '[.predicted_objects[]?.confidence] | join(", ")')

        if [[ "$DO_INFO" == true ]]; then
            echo "[SCRIPT INFO] Timestamp: $TIMESTAMP"
            echo "[SCRIPT INFO] Classes: $CLASSES"
            echo "[SCRIPT INFO] Confidences: $CONFIDENCES"
        fi
        ;;

    inferencing_avg)
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Bash Stats Tracker: Model running stable"
        ;;

    *)
        echo "[SCRIPT ERROR] Unknown event type: $EVENT_TYPE, JSON: $JSON_INPUT"
        ;;
esac
