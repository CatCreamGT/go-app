param([ValidateSet("pc", "android", "semua")][string]$target = "semua")

$ErrorActionPreference = "Stop"
$repo = "CatCreamGT/Rolive-Update"
$version = (Get-Content mygo.json -Raw | ConvertFrom-Json).version
$tag = "v$version"  # mygo menamai rilis dengan awalan v
function Cek($pesan) { if ($LASTEXITCODE -ne 0) { throw $pesan } }

# Android dibuild dulu, supaya kalau gagal belum ada yang ter-upload
if ($target -ne "pc") {
    $env:MYGO_ANDROID_KEYSTORE_PASSWORD = Read-Host "Password keystore"
    go tool mygo build -platform android
    Cek "Build Android gagal"
    $apk = (Get-Item "dist\android\*-$version.apk").FullName
}

if ($target -ne "android") {
    $env:MYGO_UPDATER_PRIVATE_KEY = (Get-Content "$env:APPDATA\mygo\update-keys\mygo-update.key" -Raw).Trim()
    go tool mygo build -upload
    Cek "Build atau upload PC gagal"
}

if ($target -ne "pc") {
    # Kalau rilis versi ini belum ada, buat dulu sebagai draft
    $ada = gh release list --repo $repo --json tagName | ConvertFrom-Json | Where-Object tagName -eq $tag
    if (-not $ada) {
        gh release create $tag --repo $repo --draft --title $tag --notes "RoLive $version"
        Cek "Gagal membuat rilis"
    }
    gh release upload $tag $apk --repo $repo --clobber
    Cek "Upload APK gagal"
}

gh release edit $tag --repo $repo --draft=false --latest
Cek "Gagal menerbitkan rilis"