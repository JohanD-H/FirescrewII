# ==============================================================================
# USER CONFIGURATION (Fallback defaults if not provided in JSON payload)
# ==============================================================================
$defaultTargetFolder  = ".\rec\hi"
$defaultRetentionDays = 7

# Logging verbosity
$doInfo  = $true
$doDebug = $false
# ==============================================================================

# To test run outside of firescrew:
# '{"type":"storage_purge","camera_name":"Driveway","target_folder":".\rec\hi","retention_days":7}' | .\Scripts\Purge_Routine.ps1

# Read JSON payload directly from standard input (stdin)
$jsonInput = [Console]::In.ReadToEnd()

if ([string]::IsNullOrWhiteSpace($jsonInput)) {
    Write-Output "[PURGE ERROR] No JSON input received via stdin."
    exit 1
}

try {
    $event = ConvertFrom-Json $jsonInput

    if ($doDebug) { Write-Output "[PURGE DEBUG] JSON: $jsonInput" }

    $cameraName    = $event.camera_name
    $targetFolder  = if ($event.target_folder)  { $event.target_folder }       else { $defaultTargetFolder }
    $retentionDays = if ($event.retention_days) { [int]$event.retention_days } else { $defaultRetentionDays }

    if ($doInfo) {
        Write-Output "[PURGE INFO] Starting storage purge for camera '$cameraName'."
        Write-Output "[PURGE INFO] Target Folder: '$targetFolder', Retention: $retentionDays day(s)."
    }

    if (-not (Test-Path -Path $targetFolder)) {
        Write-Output "[PURGE ERROR] Target folder '$targetFolder' does not exist."
        exit 1
    }

    $limitDate = (Get-Date).AddDays(-$retentionDays)

    # Find all matching expired recording files (clip_*, meta_*, snap_*)
    $expiredFiles = Get-ChildItem -Path $targetFolder -Include "clip_*", "meta_*", "snap_*" -Recurse -File -ErrorAction SilentlyContinue |
        Where-Object { $_.LastWriteTime -lt $limitDate }

    $purgedCount = 0
    foreach ($file in $expiredFiles) {
        try {
            Remove-Item -LiteralPath $file.FullName -Force -ErrorAction Stop
            $purgedCount++
            if ($doDebug) { Write-Output "[PURGE DEBUG] Deleted: $($file.FullName)" }
        }
        catch {
            Write-Output "[PURGE WARNING] Failed to delete '$($file.FullName)': $_"
        }
    }

    if ($doInfo) {
        Write-Output "[PURGE INFO] Storage purge complete. Removed $purgedCount expired file(s)."
    }

    # Report purged count back to Firescrew's RuntimeStats
    Write-Output "[PURGED_COUNT] $purgedCount"
}
catch {
    Write-Output "[PURGE ERROR] Unexpected error during storage purge: $_"
    exit 1
}
