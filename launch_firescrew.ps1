Write-Host "[*] Launching Main AI Predictor Engine..."
Start-Sleep -Seconds 1
# 1. Launch the Main AI Predictor Engine and track its process
$FirescrewMain = Start-Process -FilePath ".\firescrew.exe" -ArgumentList "config.json" -NoNewWindow -PassThru

# Wait 2 seconds to let the ONNX model load into memory cleanly
Start-Sleep -Seconds 2

Write-Host "[*] Launching Static WebUI Server..."
Start-Sleep -Seconds 1
# 2. Launch the Static WebUI Server Instance and track its process
$FirescrewWeb  = Start-Process -FilePath ".\firescrew.exe" -ArgumentList "-s ./rec/hi :8080" -NoNewWindow -PassThru

# Native trap block handles manual interruption (Ctrl+C)
trap {
    Write-Host "`n[*] Stopping all Firescrew processes..."
    Start-Sleep -Seconds 1
    if ($FirescrewMain -and -not $FirescrewMain.HasExited) { Stop-Process -Id $FirescrewMain.Id -Force -ErrorAction SilentlyContinue }
    if ($FirescrewWeb  -and -not $FirescrewWeb.HasExited)  { Stop-Process -Id $FirescrewWeb.Id -Force -ErrorAction SilentlyContinue }
    exit
}

Start-Sleep -Seconds 2
try {
    Write-Output "`n[SYSTEM] Both Firescrew processes launched concurrently!"
    Write-Output "[SYSTEM] Main feed active on :8040 | WebUI History dashboard running at http://localhost:8080"
    Write-Output "[SYSTEM] Keep this window open. Press Ctrl+C to terminate everything cleanly.`n"

    # Keeps the script alive and monitors the background tasks
    while ($true) {
        # Optional: Break out of the loop if the main AI process crashes unexpectedly
        if ($FirescrewMain.HasExited) {
            Write-Warning "[!] Firescrew Main engine stopped unexpectedly."
            break
        }
        Start-Sleep -Seconds 1
    }
}
finally {
    # Guarantees cleanup even if the script loops or errors out
    Write-Host "[*] Executing final structural cleanup..."
    if ($FirescrewMain -and -not $FirescrewMain.HasExited) { Stop-Process -Id $FirescrewMain.Id -Force -ErrorAction SilentlyContinue }
    if ($FirescrewWeb  -and -not $FirescrewWeb.HasExited)  { Stop-Process -Id $FirescrewWeb.Id -Force -ErrorAction SilentlyContinue }
}
