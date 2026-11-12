# Compile the Go application
go build -o rtspServer/rtspServer.exe rtspServer/rtspServer.go

Write-Host "[*] Starting the independent RTSP servers..."
$Process1 = Start-Process -FilePath "rtspServer/rtspServer.exe" -ArgumentList ":8553" -NoNewWindow -PassThru
$Process2 = Start-Process -FilePath "rtspServer/rtspServer.exe" -ArgumentList ":8554" -NoNewWindow -PassThru

# Native trap block handles manual interruption (Ctrl+C)
trap {
    Write-Host "[*] Stopping RTSP servers..."
    if ($Process1 -and -not $Process1.HasExited) { Stop-Process -Id $Process1.Id -Force -ErrorAction SilentlyContinue }
    if ($Process2 -and -not $Process2.HasExited) { Stop-Process -Id $Process2.Id -Force -ErrorAction SilentlyContinue }
    exit
}

try {
    # Ensure directory exists
    New-Item -ItemType Directory -Force -Path "./samples" | Out-Null

    # Only download if the file doesn't already exist to save time
    if (-not (Test-Path "./samples/sample.mp4")) {
        Write-Host "[+] Downloading sample video..."
        Invoke-WebRequest -Uri "https://7ff.org" -OutFile "./samples/sample.mp4"
    } else {
        Write-Host "[*] Sample video already exists, skipping download."
    }

    Start-Sleep -Seconds 2

    Write-Host "[+] Launching FFmpeg live stream loop (Press Ctrl+C to stop)..."
    
    # Executing ffmpeg as an array of arguments to prevent backtick line-continuation parsing errors
    $ffmpegArgs = @(
        "-stream_loop", "-1",
        "-re",
        "-i", "./samples/sample.mp4",
        "-an", "-c:v", "libx264", "-preset", "veryfast", "-tune", "zerolatency", "-profile:v", "baseline", "-level", "3.1",
        "-g", "25", "-r", "25", "-x264-params", "keyint=25:min-keyint=25:scenecut=0",
        "-s", "640x360", "-b:v", "1500k", "-rtsp_transport", "tcp", "-f", "rtsp", "rtsp://127.0.0.1:8553/lo",
        "-an", "-c:v", "libx264", "-preset", "veryfast", "-tune", "zerolatency", "-profile:v", "baseline", "-level", "4.1",
        "-g", "25", "-r", "25", "-x264-params", "keyint=25:min-keyint=25:scenecut=0",
        "-s", "1920x1080", "-b:v", "5000k", "-rtsp_transport", "tcp", "-f", "rtsp", "rtsp://127.0.0.1:8554/hi"
    )

    & ffmpeg $ffmpegArgs
}
finally {
    Write-Host "[*] Cleaning up background processes..."
    if ($Process1 -and -not $Process1.HasExited) { Stop-Process -Id $Process1.Id -Force -ErrorAction SilentlyContinue }
    if ($Process2 -and -not $Process2.HasExited) { Stop-Process -Id $Process2.Id -Force -ErrorAction SilentlyContinue }
}
