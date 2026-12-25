$ErrorActionPreference = "Stop"
$env:MYGO_UPDATER_PRIVATE_KEY = (Get-Content "$env:APPDATA\mygo\update-keys\mygo-update.key" -Raw).Trim()
go tool mygo build -upload