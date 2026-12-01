$inPath  = (Resolve-Path ".\Sounds\Doorbell.wav").Path
$outPath = Join-Path $env:TEMP "Doorbell-boosted.wav"
$gain    = 1.0  # Multiplier (try 2.0 to 5.0)

$bytes = [System.IO.File]::ReadAllBytes($inPath)
# Amplify 16-bit PCM samples starting after the 44-byte WAV header
for ($i = 44; $i -lt $bytes.Length - 1; $i += 2) {
    $sample = [BitConverter]::ToInt16($bytes, $i)
    $boosted = [Math]::Clamp([int]($sample * $gain), -32768, 32767)
    $newBytes = [BitConverter]::GetBytes([int16]$boosted)
    $bytes[$i] = $newBytes[0]
    $bytes[$i + 1] = $newBytes[1]
}
[System.IO.File]::WriteAllBytes($outPath, $bytes)

$player = New-Object System.Media.SoundPlayer $outPath
$player.PlaySync()