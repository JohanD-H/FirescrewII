#!/usr/bin/env bash

# ==============================================================================
# USER CONFIGURATION (Customize your settings here!)
# ==============================================================================

# Define what to play during a motion-start/started event
DO_WAVE=true
WAV_FILE="./sounds/doorbell.wav"
WAV_GAIN=1.0

DO_MP3=false
MP3_FILE="./sounds/alert.mp3"

DO_SOUNDS=false

# Text-to-speech settings
DO_SPEECH=false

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

# Helper to boost and cache a .wav file in /tmp before playing
play_boosted_wav_cache() {
    local file="$1"
    local gain="${2:-1.0}"

    if [[ ! -f "$file" ]]; then
        echo "[SCRIPT ERROR] Audio file not found: $file"
        return 1
    fi

    # Skip processing if gain is 1.0 (unmodified) or 0.0
    if awk "BEGIN { exit !($gain == 1.0 || $gain == 0.0) }"; then
        play_audio "$file"
        return $?
    fi

    # Build cache filename matching PowerShell: <BaseName>_<Size>_<Mtime>_g<Gain>.wav
    local base_name size mtime cache_file
    base_name=$(basename "${file%.*}")
    if [[ "$DISTRO" == "macos" ]]; then
        size=$(stat -f%z "$file")
        mtime=$(stat -f%m "$file")
    else
        size=$(stat -c%s "$file")
        mtime=$(stat -c%Y "$file")
    fi
    cache_file="${TMPDIR:-/tmp}/${base_name}_${size}_${mtime}_g${gain}.wav"

    # Generate boosted WAV once and cache it
    if [[ ! -f "$cache_file" ]]; then
        if command -v ffmpeg >/dev/null 2>&1; then
            if ! ffmpeg -y -loglevel error -i "$file" -af "volume=${gain}" "$cache_file"; then
                echo "[SCRIPT ERROR] Failed to boost WAV with ffmpeg; falling back to original."
                play_audio "$file"
                return $?
            fi
        elif command -v sox >/dev/null 2>&1; then
            if ! sox -v "$gain" "$file" "$cache_file"; then
                echo "[SCRIPT ERROR] Failed to boost WAV with sox; falling back to original."
                play_audio "$file"
                return $?
            fi
        else
            echo "[SCRIPT ERROR] Neither ffmpeg nor sox found to boost WAV; playing original."
            play_audio "$file"
            return $?
        fi
    fi

    play_audio "$cache_file"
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
            if play_boosted_wav_cache "$WAV_FILE" "$WAV_GAIN"; then
                [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] Played $WAV_FILE (gain: $WAV_GAIN) successfully."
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

    storage_purge)
        [[ "$DO_INFO" == true ]]  && echo "[SCRIPT INFO] Storage purge event detected."
        [[ "$DO_DEBUG" == true ]] && echo "[SCRIPT DEBUG] JSON: $JSON_INPUT"

        TIMESTAMP=$(printf '%s' "$JSON_INPUT"         | jq -r '.timestamp // ""')
        CAMERA_NAME=$(printf '%s' "$JSON_INPUT"       | jq -r '.camera_name // ""')
        PURGED_FILE_COUNT=$(printf '%s' "$JSON_INPUT" | jq -r '.purged_files_count // 0')

        if [[ "$DO_INFO" == true ]]; then
            echo "[SCRIPT INFO] Timestamp: $TIMESTAMP"
            echo "[SCRIPT INFO] Camera Name: $CAMERA_NAME"
            echo "[SCRIPT INFO] Purged file count: $PURGED_FILE_COUNT"
        fi
        ;;

    *)
        echo "[SCRIPT ERROR] Unknown event type: $EVENT_TYPE, JSON: $JSON_INPUT"
        ;;
esac
