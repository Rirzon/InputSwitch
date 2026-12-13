$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
$plugin = Join-Path $root 'plugin\com.rirzon.inputswitch.sdPlugin'
$dist = Join-Path $root 'dist'
New-Item -ItemType Directory -Path $dist -Force | Out-Null
Push-Location (Join-Path $root 'source')
try {
    go test ./...
    if ($LASTEXITCODE -ne 0) { throw 'Core tests failed.' }
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags '-s -w -H=windowsgui' -o (Join-Path $dist 'InputSwitch.exe') .
    if ($LASTEXITCODE -ne 0) { throw 'Build failed.' }
} finally {
    Pop-Location
}
Copy-Item (Join-Path $dist 'InputSwitch.exe') (Join-Path $plugin 'InputSwitch.exe') -Force
$archive = Join-Path $dist 'InputSwitch.zip'
Compress-Archive -Path $plugin -DestinationPath $archive -Force
Move-Item $archive (Join-Path $dist 'InputSwitch.streamDeckPlugin') -Force
