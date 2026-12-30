# RoLive Go

Aplikasi game interaktif untuk TikTok LIVE. Chat, gift, like, dan follow penonton
menggerakkan game. Ini versi Go dari RoLive, memakai [MyGO](https://mygo.run).

> Versi Go masih dalam tahap percobaan.

## Install untuk pengguna

Ambil file terbaru di [Releases](https://github.com/CatCreamGT/Rolive-Update/releases/latest).

- **Windows 10/11:** unduh installer Windows lalu jalankan. Butuh WebView2 (umumnya sudah ada di Windows 11).
- **Android:** unduh file `.apk` di HP, buka, lalu izinkan "Instal aplikasi tidak dikenal".

## Setup development (Windows)

1. Pasang [Git](https://git-scm.com/download/win) dan [Go](https://go.dev/dl/) 1.27.3 atau lebih baru.
2. Pasang [GitHub CLI](https://cli.github.com/) (hanya untuk merilis).
3. Buka PowerShell baru, lalu:

```powershell
git clone https://github.com/CatCreamGT/go-app
cd go-app
go mod download
go tool mygo doctor   # cek apa yang masih kurang
go run .
```

Tampilan app memakai native UI MyGO. Hanya game yang berjalan sebagai halaman web.

## Android

### Alat yang dibutuhkan

1. Pasang [Android Studio](https://developer.android.com/studio).
2. Buka **SDK Manager > SDK Tools**, centang **NDK (Side by side)** dan **Android SDK Platform-Tools** (berisi `adb`), lalu **Apply**.
3. JDK bawaan Android Studio sudah cukup.
4. Jalankan `go tool mygo doctor` untuk memastikan semuanya terdeteksi.

Kalau `adb` tidak dikenali di PowerShell, jalankan ini (berlaku untuk jendela itu saja):

```powershell
$env:Path += ";$env:LOCALAPPDATA\Android\Sdk\platform-tools"
```

### Siapkan HP (USB)

1. **Setelan > Tentang ponsel**, ketuk **Nomor versi (Build number)** 7 kali.
2. Buka **Opsi pengembang**, nyalakan **Debugging USB**.
3. Colok HP pakai kabel data, lalu pilih **Izinkan** pada dialog di HP.
4. Cek sambungan:

```powershell
adb devices   # status harus "device"
```

Kalau daftar kosong, ganti kabel atau pasang driver USB dari pembuat HP. Kalau `unauthorized`, cabut-colok lalu izinkan lagi.

### Tes langsung di HP

```powershell
go tool mygo dev -platform android
```

Terpasang sebagai **RoLive Dev**, berdampingan dengan versi rilis. Perubahan kode langsung dibangun ulang.

### Build APK dan pasang lewat USB

Keystore `rolive-release.keystore` (alias `rolive`) harus ada **satu folder di atas** `go-app`.

```powershell
$env:MYGO_ANDROID_KEYSTORE_PASSWORD = Read-Host "Password keystore"
go tool mygo build -platform android
adb install -r (Get-Item dist\android\*.apk | Sort-Object LastWriteTime | Select-Object -Last 1).FullName
```

Kalau muncul `INSTALL_FAILED_UPDATE_INCOMPATIBLE`, app di HP ditandatangani key lain. Uninstall dulu dengan `adb uninstall app.rolive.go` (data app ikut terhapus).

## Tes

```powershell
go test ./internal/...
go run ./cmd/tiktok-test nama_akun   # cek baca TikTok LIVE
```

## Susunan folder

| Folder / file | Isi |
|---|---|
| `main.go` | jendela aplikasi |
| `assets.go` | merakit semua modul |
| `internal/server` | server lokal, API, dan WebSocket ke game |
| `internal/tiktok` | koneksi TikTok LIVE |
| `internal/tts` | suara NPC (Edge TTS) |
| `internal/ai` | jawaban AI untuk NPC |
| `internal/license` | login dan langganan (Supabase) |
| `internal/settings` | pengaturan yang disimpan |
| `internal/native` | tampilan app (native UI MyGO) |
| `locales/` | teks bahasa Indonesia dan Inggris |
| `resources/` | ikon dan gambar app |
| `sdk/` | pustaka yang dipakai game |
| `third_party/gotiktoklive` | salinan library TikTok dengan perbaikan RoLive |
| `core/` | alamat Supabase, kunci publik lisensi, paket langganan |

## Menambah game

Game ada di repo `rolive-backend`, folder `games/`. Panduannya: [docs/developer.md](docs/developer.md).

## Build installer

```powershell
go tool mygo build
```

Hasilnya di `dist/windows-amd64/`. Nama, versi, dan ikon diatur di `mygo.json`
(ikon: `resources/icon.png`).

## Rilis dan update otomatis

Bagian ini berlaku kalau `mygo.json` sudah punya blok `updates`.

1. Login sekali: `gh auth login`
2. Naikkan `version` di `mygo.json`
3. Jalankan `.\release.ps1` (PC dan Android), `.\release.ps1 pc`, atau `.\release.ps1 android`.
   `android` saja hanya untuk versi yang file PC-nya sudah dirilis.

Script ini langsung menerbitkan rilis sebagai Latest, jadi tes build dulu.

## Rahasia

Jangan pernah commit atau bagikan:

- `mygo-update.key` (kunci tanda tangan update; simpan cadangannya)
- kunci privat lisensi (`LICENSE_PRIVATE_KEY` di Supabase)
- `rolive-release.keystore` dan password-nya (tanda tangan APK)
- token GitHub, API key AI, dan key Euler Stream

`core/auth.json` (kunci anon Supabase) dan `core/license.pub` memang publik.

## Batasan yang diketahui

- File game diunduh ke memori, tetapi tetap bisa diambil orang yang niat
- Pengecekan langganan berjalan di komputer pengguna
- Belum ada batas jumlah perangkat per akun
- Android: update tidak otomatis penuh; app membuka APK baru di browser untuk dipasang sendiri