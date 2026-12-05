$ErrorActionPreference = "Stop"
$dot = "C:\Program Files\Graphviz\bin\dot.exe"
if (-not (Test-Path $dot)) {
    throw "Graphviz dot.exe not found at $dot"
}

$outDir = Join-Path $PSScriptRoot "go-diagrams"
if (-not (Test-Path $outDir)) {
    throw "Run: go run ./cmd/generate  first"
}

Push-Location $outDir
try {
    Get-ChildItem -Filter "*.dot" | ForEach-Object {
        $png = $_.BaseName + ".png"
        Write-Host "Rendering $($_.Name) -> $png"
        & $dot -Tpng $_.Name -o $png
    }
} finally {
    Pop-Location
}

Write-Host "Done."
