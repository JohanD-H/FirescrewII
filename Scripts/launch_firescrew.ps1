param (
    [string]$Config = "./Configs/config.json"
)

if ([string]::IsNullOrWhiteSpace($Config)) {
    $Config = "./Configs/config.json"
}

$FirescrewWeb = $null

# 0. Clean up any orphaned firescrew instances from a previous session
Get-Process -Name "firescrew" -ErrorAction SilentlyContinue | ForEach-Object {
    Write-Warning "[!] Stopping leftover firescrew process (PID $($_.Id))..."
    & taskkill /PID $_.Id /T /F 2>$null | Out-Null
}

Write-Host "[*] Launching Main AI Predictor Engine..."
Start-Sleep -Seconds 1
# 1. Launch the Main AI Predictor Engine and track its process
$FirescrewMain = Start-Process -FilePath ".\firescrew.exe" -ArgumentList $Config -NoNewWindow -PassThru

# Wait 2 seconds to let the ONNX model load into memory cleanly
#Start-Sleep -Seconds 2

Write-Host "[*] Launching Static WebUI Server..."
Start-Sleep -Seconds 1
# 2. Launch the Static WebUI Server Instance and track its process
#$FirescrewWeb = Start-Process -FilePath ".\firescrew.exe" -ArgumentList "-s ./rec/hi :8080" -NoNewWindow -PassThru

Start-Sleep -Seconds 2

# Capture Ctrl+C as a regular keystroke so the loop exits cleanly into finally{}
$origTreatCtrlC = [Console]::TreatControlCAsInput
[Console]::TreatControlCAsInput = $true

try {
    Write-Output "`n[SYSTEM] Firescrew proces launched!"
    #Write-Output "[SYSTEM] Main feed active on :8040 | WebUI History dashboard running at http://localhost:8080"
    Write-Output "[SYSTEM] Keep this window open. Press Ctrl+C to terminate everything cleanly.`n"

    # Keeps the script alive and monitors the background tasks
    while ($true) {
        # Check for Ctrl+C keystroke
        if ([Console]::KeyAvailable) {
            $key = [Console]::ReadKey($true)
            if (($key.Modifiers -band [ConsoleModifiers]::Control) -and ($key.Key -eq [ConsoleKey]::C)) {
                Write-Host "`n[*] Ctrl+C detected — shutting down..."
                break
            }
        }

        if ($FirescrewMain.HasExited) {
            Write-Warning "[!] Firescrew Main engine stopped unexpectedly (exit code $($FirescrewMain.ExitCode))."
            break
        }

        if ($FirescrewWeb.HasExited) {
            Write-Warning "[!] Firescrew WebUI server stopped unexpectedly (exit code $($FirescrewWeb.ExitCode))."
            break
        }

        Start-Sleep -Milliseconds 250
    }
}
finally {
    [Console]::TreatControlCAsInput = $origTreatCtrlC
    # Guarantees cleanup even if the script loops or errors out
    Write-Host "[*] Executing final structural cleanup..."
    Start-Sleep -Seconds 1
    foreach ($proc in @($FirescrewMain, $FirescrewWeb)) {
        if ($proc -and -not $proc.HasExited) {
            & taskkill /PID $proc.Id /T /F 2>$null | Out-Null
        }
    }
    Write-Host "[*] All Firescrew processes terminated cleanly."
}
