# ==============================================================================
# USER CONFIGURATION (Customize your settings here!)
# ==============================================================================

# Define what will to play during a motion-start... event
$doWave         = $true                                             # Play a .wav file
$wavFile        = ".\sounds\doorbell.wav"                           # Path to .wav file to play
$wavGain        = 1.0                                               # The gain to increase the wav with before playing it.

$doMP3          = $false                                            # Play a .mp3 file
$mp3File        = ".\sounds\alert.mp3"                              # Path to .mp3 file to play

$doSounds       = $false                                            # Play system beep code(s), define codes in code!

# For text-to-speech during the motion-start... event, define a template, not the final text. Used variable names will then be replaced at runtime!
$doSpeech       = $false                                            # Use Text-To_Speech
$speechTemplate = { "Motion is detected on the $cameraName." }      # Template text to speak

# Below determines if (and how) video history is cleaned up automatically durint a motion-end.. event
$doClean        = $true                                             # Automatic cleanup when true!
$targetFolder   = ".\rec\hi"                                        # Directory to clean video history from!
$retentionDays  = 7                                                 # Keep exactly one week (7 days) of video security history!

# Define what level of information should be reported by the script, error are always shown!
$doInfo         = $true                                             # Informational message
$doDebug        = $false                                            # Debug messages

# ==============================================================================

# Read JSON payload directly from standard input (stdin)
$jsonInput = [Console]::In.ReadToEnd()

function Play-BoostedWav {
    param([string]$Path, [double]$Gain = 3.0)
    $inPath = (Resolve-Path $Path).Path
    $outPath = Join-Path $env:TEMP ("boosted_" + [IO.Path]::GetFileName($inPath))
    $bytes = [IO.File]::ReadAllBytes($inPath)
    for ($i = 44; $i -lt $bytes.Length - 1; $i += 2) {
        $sample = [BitConverter]::ToInt16($bytes, $i)
        $newBytes = [BitConverter]::GetBytes([int16][Math]::Clamp([int]($sample * $Gain), -32768, 32767))
        $bytes[$i] = $newBytes[0]; $bytes[$i + 1] = $newBytes[1]
    }
    [IO.File]::WriteAllBytes($outPath, $bytes)
    # Instantiates the native .NET SoundPlayer engine
    (New-Object System.Media.SoundPlayer $outPath).PlaySync()
}

function Play-BoostedWav-Cache {
    param(
        [string]$Path,
        [double]$Gain = 3.0
    )

    $item = Get-Item (Resolve-Path $Path).Path
    $cacheName = "{0}_{1}_{2}_g{3}.wav" -f $item.BaseName, $item.Length, $item.LastWriteTimeUtc.Ticks, $Gain
    $outPath = Join-Path $env:TEMP $cacheName

    if (-not (Test-Path $outPath)) {
        $bytes = [System.IO.File]::ReadAllBytes($item.FullName)
        for ($i = 44; $i -lt $bytes.Length - 1; $i += 2) {
            $sample = [BitConverter]::ToInt16($bytes, $i)
            $clamped = [Math]::Max(-32768, [Math]::Min(32767, [int]($sample * $Gain)))
            $newBytes = [BitConverter]::GetBytes([int16]$clamped)
            $bytes[$i] = $newBytes[0]
            $bytes[$i + 1] = $newBytes[1]
        }
        [System.IO.File]::WriteAllBytes($outPath, $bytes)
    }

    (New-Object System.Media.SoundPlayer $outPath).PlaySync()
}

# Exit early if stdin was completely empty
if ([string]::IsNullOrWhiteSpace($jsonInput)) {
    Write-Output "[SCRIPT ERROR] No JSON input received via stdin."
    exit 1
}

try {
    # Parse the JSON data 
    $event      = ConvertFrom-Json $jsonInput
    
    # Expected event data
    $eventType  = $event.type
    
    if ($doDebug) { Write-Output "[SCRIPT DEBUG] Event type: '$eventType'" }

    # Use -Regex mode to easily allow multiple string patterns with the '|' (OR) symbol
    switch -Regex ($eventType) {
        "^(motion_start|motion_started)$" {
            <#
                JSON: {"type":"motion_started","timestamp":"2026-11-09T14:24:20.8639516-05:00",
                        "motion_triggered_last":"2026-11-09T14:24:20.8639516-05:00","id":"wW5Zklbxh2npSWh",
                        "motion_start":"2026-11-09T14:24:20.8145215-05:00",
                        "Objects":[{"BBox":{"Min":{"X":86,"Y":227},"Max":{"X":311,"Y":348}},
                                    "Center":{"X":198,"Y":287},"Area":27225,
                                    "LastMoved":"2026-11-09T14:24:20.8145215-05:00","Class":"truck","Confidence":0.7822498}],
                        "camera_name":"Driveway"}
                In case Class returns more then one class item, one can use for example (not sure it ever will though):
                    foreach ($obj in $event.Objects) {
                        Write-Host "Detected a $($obj.Class) with confidence $($obj.Confidence)"
                    }   
            #>
            
            if ($doInfo)  { Write-Output "[SCRIPT INFO] Motion start/started event detected." }
            if ($doDebug) { Write-Output "[SCRIPT DEBUG] JSON: $jsonInput" }

            $timestamp   = $event.timestamp
            $id          = $event.id
            $cameraName  = $event.camera_name
            $classNames  = $event.Objects.Class
            $confidences = $event.Objects.Confidence

            if ($doInfo) {
                Write-Output "[SCRIPT INFO] Timestamp: $timestamp"
                Write-Output "[SCRIPT INFO] ID: $id"
                Write-Output "[SCRIPT INFO] Camera Name: $cameraName"
                Write-Output "[SCRIPT INFO] Classes: $($classNames -join ', ')"
                Write-Output "[SCRIPT INFO] Confidences: $($confidences -join ', ')"
            }
            
            if ($doSounds) {
                # Triggers a standard system frequency audio note (Frequency, Duration in ms)
                [Console]::Beep(880, 300)
                [Console]::Beep(1100, 400)
                if ($doDebug) { Write-Output "[SCRIPT DEBUG] Played hardware alert notes?" }
            }
            
            if ($doWave) {
                # Play a .WAV file
                try {
                    # Instantiates the native .NET SoundPlayer engine
                    #$player = New-Object System.Media.SoundPlayer
                    #$player.SoundLocation = $wavFile
                    #$player = New-Object System.Media.SoundPlayer $wavFile
                
                    # Synchronously blocks script execution until the sound finishes playing completely
                    #$player.PlaySync()
                    Play-BoostedWav-Cache $wavFile $wavGain
                
                    if ($doDebug) { Write-Output "[SCRIPT DEBUG] Played $wavFile successfully via PlaySync()." }
                }
                catch {
                    Write-Output "[SCRIPT ERROR] PlaySync Error: $_"
                }
            }
            
            if ($doMP3) {
                # Play a .MP3 file:
                try {
                    Add-Type -AssemblyName PresentationCore
                    $mediaPlayer = New-Object System.Windows.Media.MediaPlayer
                    $mediaPlayer.Open($mp3File)
                    $mediaPlayer.Play()
                    
                    # Crucial: Wait for the MP3 to finish loading and playing before exiting
                    while ($mediaPlayer.Position -lt $mediaPlayer.NaturalDuration.TimeSpan) {
                        Start-Sleep -Milliseconds 200
                    }
                    if ($doDebug) { Write-Output "[SCRIPT DEBUG] Played $mp3File successfully via PlaySync()." }
                }
                catch {
                    Write-Output "[SCRIPT ERROR] PlaySync Error: $_"
                }
            }
            
            if ($doSpeech) {
                # Text to Speech:
                try {
                    Add-Type -AssemblyName System.Speech
                    $speak = New-Object System.Speech.Synthesis.SpeechSynthesizer
                    # Resolve the script block once so you can use it for both speaking and logging!
                    $resolvedText = &$speechTemplate
                    # Synchronously blocks the process until it finishes speaking the sentence completely
                    $speak.Speak($resolvedText)
                    if ($doDebug) { Write-Output "[SCRIPT DEBUG] Text '$resolvedText' was spoken." }
                }
                catch {
                    Write-Output "[SCRIPT ERROR] PlaySync Error: $_"
                }
            }
        }
        "^(motion_end|motion_ended)$" {
            <#
                JSON: {"type":"motion_ended","timestamp":"2026-11-09T19:09:25.144772-05:00",
                        "motion_triggered_last":"2026-11-09T19:09:14.1121152-05:00","id":"VpE0j1yjMbcRBui",
                        "motion_start":"2026-11-09T19:09:14.1121152-05:00","motion_end":"2026-11-09T19:09:25.0415873-05:00",
                        "objects":[{"BBox":{"Min":{"X":264,"Y":477},"Max":{"X":332,"Y":513}},"Center":{"X":298,"Y":495},
                                    "Area":2448,"LastMoved":"2026-11-09T19:09:14.1121152-05:00","Class":"bear","Confidence":0.6004135}],
                                    "recoded_to_mp4":true,"snapshots":["snap_VpE0j1yjMbcRBui_qNL2.jpg"],
                        "video_file":"clip_VpE0j1yjMbcRBui.ts","camera_name":"Driveway","metadata_path":"rec\\hi\\meta_VpE0j1yjMbcRBui.json"}
            #>
            if ($doInfo)  { Write-Output "[SCRIPT INFO] Motion end/ended event detected." }
            if ($doDebug) { Write-Output "[SCRIPT DEBUG] JSON: $jsonInput" }
            
            $timestamp   = $event.timestamp
            $id          = $event.id
            $cameraName  = $event.camera_name
            $videoFile   = $event.video_file
            $classNames  = $event.objects.Class
            $confidences = $event.objects.Confidence
            
            if ($doInfo) {
                Write-Output "[SCRIPT INFO] Timestamp: $timestamp"
                Write-Output "[SCRIPT INFO] ID: $id"
                Write-Output "[SCRIPT INFO] Camera Name: $cameraName"
                Write-Output "[SCRIPT INFO] Video file: $videoFile"
                Write-Output "[SCRIPT INFO] Classes: $($classNames -join ', ')"
                Write-Output "[SCRIPT INFO] Confidences: $($confidences -join ', ')"
            }
            
            if ($doClean) {
                # AUTOMATIC STORAGE MAINTENANCE
                if ($doInfo) { Write-Output "[SCRIPT INFO] Storage cleanup starting." }
                
                if (Test-Path $targetFolder) {
                    # Find and target files older than 7 days
                    $limitDate = (Get-Date).AddDays(-$retentionDays)
                
                    # Natively sweep and erase old video and JSON metadata tracks
                    Get-ChildItem -Path $targetFolder -Include "clip_*","meta_*","snap_*" -Recurse | 
                        Where-Object { $_.LastWriteTime -lt $limitDate } | 
                        Remove-Item -Force -ErrorAction SilentlyContinue
                    
                    if ($doInfo) { Write-Output "[SCRIPT INFO] Storage cleanup complete. Purged clips older than $retentionDays days." }
                }
                else {
                    Write-Output "[SCRIPT ERROR] Folder path: '$targetFolder' not found!"
                }
            }
            
        }
        "^(motion_update|motion_updated)$" {
            <#
                JSON: {"type":"motion_update","timestamp":"2026-11-09T14:24:21.8372573-05:00",
                        "motion_triggered_last":"2026-11-09T14:24:21.8372573-05:00","id":"wW5Zklbxh2npSWh",
                        "motion_start":"2026-11-09T14:24:20.8145215-05:00",
                        "Objects":[{"BBox":{"Min":{"X":86,"Y":227},"Max":{"X":311,"Y":348}},
                                    "Center":{"X":198,"Y":287},"Area":27225,"LastMoved":"2026-11-09T14:24:20.8145215-05:00",
                                    "Class":"truck","Confidence":0.7822498},
                                   {"BBox":{"Min":{"X":149,"Y":216},"Max":{"X":355,"Y":339}},
                                    "Center":{"X":252,"Y":277},"Area":25338,"LastMoved":"2026-11-09T14:24:21.8367296-05:00",
                                    "Class":"truck","Confidence":0.7730635}],
                        "camera_name":"Driveway"}
            #>
            if ($doInfo)  { Write-Output "[SCRIPT INFO] Motion update event detected." }
            if ($doDebug) { Write-Output "[SCRIPT DEBUG] JSON: $jsonInput" }
            
            $timestamp   = $event.timestamp
            $id          = $event.id
            $cameraName  = $event.camera_name
            $classNames  = $event.Objects.Class
            $confidences = $event.Objects.Confidence
            
            if ($doInfo) {
                Write-Output "[SCRIPT INFO] Timestamp: $timestamp"
                Write-Output "[SCRIPT INFO] ID: $id"
                Write-Output "[SCRIPT INFO] Camera Name: $cameraName"
                Write-Output "[SCRIPT INFO] Classes: $($classNames -join ', ')"
                Write-Output "[SCRIPT INFO] Confidences: $($confidences -join ', ')"
            }
        }
        "^(objects_detected|objects_predicted)$" {
            <#
                JSON: {"type":"objects_predicted","timestamp":"2026-11-11T11:02:28.212132-05:00",
                        "event_id":"",
                        "predicted_objects":[{"object":7,"class_name":"truck","box":[139.57068,135.75723,238.08826,202.87845],
                                              "top":135,"bottom":202,"left":139,"right":238,"confidence":0.5484628,"took":49}]}
                            
                Note: 'predicted_objects' is a nested array. 
                PowerShell automatically extracts arrays into collections via member enumeration:
                    $classNames = $event.predicted_objects.class_name   # e.g. "bird" or @("bird", "cat")
                    $confidences = $event.predicted_objects.confidence  # e.g. 0.51044285 or @(0.510, 0.82)
                    $tookMs      = $event.predicted_objects.took        # Inference performance metric

            #>
            if ($doInfo)  { Write-Output "[SCRIPT INFO] Object detected/predicted event detected." }
            if ($doDebug) { Write-Output "[SCRIPT DEBUG] JSON: $jsonInput" }

            $timestamp   = $event.timestamp
            $classNames  = $event.predicted_objects.class_name
            $confidences = $event.predicted_objects.confidence
            
            if ($doInfo) {
                Write-Output "[SCRIPT INFO] Timestamp: $timestamp"
                Write-Output "[SCRIPT INFO] Classes: $($classNames -join ', ')"
                Write-Output "[SCRIPT INFO] Confidences: $($confidences -join ', ')"
            }
        }
        "inferencing_avg" {
        <#        
            JSON: {"type":"inferencing_avg","timestamp":"2026-11-13T16:26:24.136549805-05:00",
                    "inference_avg":134.7,"inference_min":118,
                    "inference_max":156,"ceiling":1000}
        #>
            if ($doDebug) { Write-Output "[SCRIPT DEBUG] PowerShell Stats Tracker: Model running stable" }
            if ($doDebug) { Write-Output "[SCRIPT DEBUG] JSON: $jsonInput" }
        }
        Default {
            Write-Output "[SCRIPT ERROR] Unknown event type: $eventType, JSON: $jsonInput"
        }
    }
}
catch {
    Write-Output "[SCRIPT ERROR] Error parsing JSON input: $_"
    exit 1
}
