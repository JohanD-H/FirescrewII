param(
    [int]$Runs = 50,
    [string]$Image = "./a.jpg",
    [string]$WebGPUScript = "./bench_webgpu.py",
    [string]$LibDir = "../../../lib",
    [string[]]$ModelDirs = @("../../../models.v8", "../../../models.v11", "../../../models.v26"),
    [string]$OutFile = "../../../bench_results.csv"
)

Write-Host "[*] Building benchmark binary..." -ForegroundColor Cyan
go build -o bench.exe .
if ($LASTEXITCODE -ne 0) {
    Write-Error "Build failed."
    exit 1
}

#
#$Backends = @(
#    @{ Name = "cpu";      DeviceID = 0 },
#    @{ Name = "dml";      DeviceID = 1 },  # Discrete GPU (e.g. NVIDIA T500)
#    @{ Name = "openvino"; DeviceID = -1 }, # AUTO:GPU,CPU (Intel iGPU priority)
#    @{ Name = "cuda";     DeviceID = 0 },
#    @{ Name = "webgpu";   DeviceID = -1 }
#)
# 
$Backends = @(
    @{ Name = "webgpu";   DeviceID = 1 }
)


foreach ($dir in $ModelDirs) {
    if (-not (Test-Path $dir)) {
        Write-Warning "[!] Skipping missing directory: $dir"
        continue
    }

    Write-Host "`n##################################################" -ForegroundColor Yellow
    Write-Host "MODEL DIRECTORY: $dir" -ForegroundColor Yellow
    Write-Host "##################################################" -ForegroundColor Yellow

    $onnxFiles = Get-ChildItem -Path $dir -Filter "*.onnx" | Sort-Object Name

    foreach ($b in $Backends) {
        Write-Host "`n>>> Backend: $($b.Name.ToUpper()) (DeviceID: $($b.DeviceID)) <<<" -ForegroundColor Green
        foreach ($file in $onnxFiles) {
            if ($b.Name -eq "webgpu") {
                if ($b.DeviceID -ne -1) {
                    python $WebGPUScript `
                        --device-id $b.DeviceID `
                        --models-dir $dir `
                        --model $file.Name `
                        --image $Image `
                        --runs $Runs `
                        --out-file $OutFile
                } else {
                    python $WebGPUScript `
                        --models-dir $dir `
                        --model $file.Name `
                        --image $Image `
                        --runs $Runs `
                        --out-file $OutFile
                }
            } else {
                .\bench.exe `
                    -backend $b.Name `
                    -device-id $b.DeviceID `
                    -models-dir $dir `
                    -model $file.Name `
                    -lib-dir $LibDir `
                    -image $Image `
                    -runs $Runs `
                    -out-file $OutFile
                }
        }
    }
}

Write-Host "`n[*] All benchmarks complete!" -ForegroundColor Cyan
