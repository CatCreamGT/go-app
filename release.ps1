$ErrorActionPreference = "Stop"
$env:MYGO_UPDATER_PRIVATE_KEY = (Get-Content "$env:APPDATA\mygo\update-keys\mygo-update.key" -Raw).Trim()
npm run build
if ($LASTEXITCODE -ne 0) { throw "Build UI gagal" }
go tool mygo build -upload