$wavFile  = (Resolve-Path ".\Sounds\Doorbell.wav").Path
$wavGain = 1.0

function Play-BoostedWav-Cache {
    param(
        [string]$Path,
        [double]$Gain = 1.0
    )

    if (-not (Test-Path $Path)) {
        Write-Output "[SCRIPT ERROR] Audio file not found: $Path"
        return
    }

    $item = Get-Item (Resolve-Path $Path).Path

    # Skip processing if gain is 1.0 (unmodified) or 0.0
    if ($Gain -eq 1.0 -or $Gain -eq 0.0) {
        (New-Object System.Media.SoundPlayer $item.FullName).PlaySync()
        return
    }

    $cacheName = "{0}_{1}_{2}_g{3}.wav" -f $item.BaseName, $item.Length, $item.LastWriteTimeUtc.Ticks, $Gain
    $outPath = Join-Path $env:TEMP $cacheName

    if (-not (Test-Path $outPath)) {
        $ffmpeg = Get-Command ffmpeg -ErrorAction SilentlyContinue
        if ($ffmpeg) {
            & $ffmpeg.Source -y -loglevel error -i $item.FullName -af "volume=$Gain" $outPath
            if ($LASTEXITCODE -ne 0 -or -not (Test-Path $outPath)) {
                Write-Output "[SCRIPT ERROR] Failed to boost WAV with ffmpeg; falling back to original."
                (New-Object System.Media.SoundPlayer $item.FullName).PlaySync()
                return
            }
        } else {
            Write-Output "[SCRIPT ERROR] ffmpeg not found in PATH; playing original WAV."
            (New-Object System.Media.SoundPlayer $item.FullName).PlaySync()
            return
        }
    }

    (New-Object System.Media.SoundPlayer $outPath).PlaySync()
}

function Play-BoostedWav-Cache-X {
    param(
        [string]$Path,
        [double]$Gain = 3.0
    )

    $item = Get-Item (Resolve-Path $Path).Path
    $cacheName = "{0}_{1}_{2}_g{3}.wav" -f $item.BaseName, $item.Length, $item.LastWriteTimeUtc.Ticks, $Gain
    $outPath = Join-Path $env:TEMP $cacheName

    if (-not (Test-Path $outPath) -and ($Gain -ne 0.0)) {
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

Play-BoostedWav-Cache-X $wavFile $wavGain

Play-BoostedWav-Cache $wavFile $wavGain
