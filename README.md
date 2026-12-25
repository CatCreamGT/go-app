# RoLive Go

Aplikasi game interaktif untuk TikTok LIVE. Chat, gift, like, dan follow penonton
menggerakkan game. Ini versi Go dari RoLive, memakai [MyGO](https://mygo.run).

> Versi Go masih dalam tahap percobaan.

## Kebutuhan

- Windows 10/11 dengan WebView2
- Go 1.27.3 atau lebih baru
- Node.js (untuk build tampilan)
- GitHub CLI (`gh`), hanya untuk merilis

## Menjalankan

```powershell
npm install
npm run build
go run .
```

`npm run build` wajib diulang setiap kali `ui/`, `games/`, atau `sdk/` berubah.

Mode browser, tanpa jendela app: `go run -tags preview .`, lalu buka
`http://127.0.0.1:17999`.

## Tes

```powershell
go test ./internal/...
go run ./cmd/tiktok-test nama_akun   # cek baca TikTok LIVE
```

`go test` membutuhkan folder `web/`, jadi jalankan `npm run build` dulu.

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
| `ui/` | tampilan lobby (React + TypeScript) |
| `games/<id>/` | game (JavaScript + three.js) |
| `sdk/` | pustaka yang dipakai game |
| `third_party/gotiktoklive` | salinan library TikTok dengan perbaikan RoLive |
| `core/` | alamat Supabase, kunci publik lisensi, paket langganan |

## Menambah game

1. Buat folder `games/nama-game/` berisi `manifest.json`, `index.html`, `game.js`,
   dan `thumb.png`.
2. Game berkomunikasi lewat `window.RoLive` dari `sdk/rolive-sdk.js`.
3. Jalankan `npm run build`.

Game baru otomatis terkunci untuk pelanggan. Daftar game gratis ada di
`internal/games/games.go`.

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
3. Jalankan:

```powershell
$env:MYGO_UPDATER_PRIVATE_KEY = (Get-Content "$env:APPDATA\mygo\update-keys\mygo-update.key" -Raw).Trim()
go tool mygo build -upload
```

4. Buka rilis **draft** di GitHub, cek, lalu **Publish release**

## Rahasia

Jangan pernah commit atau bagikan:

- `mygo-update.key` (kunci tanda tangan update; simpan cadangannya)
- kunci privat lisensi (`LICENSE_PRIVATE_KEY` di Supabase)
- token GitHub, API key AI, dan key Euler Stream

`core/auth.json` (kunci anon Supabase) dan `core/license.pub` memang publik.

## Batasan yang diketahui

- File game ada di dalam `.exe` dan bisa diambil orang yang niat
- Pengecekan langganan berjalan di komputer pengguna
- Belum ada batas jumlah perangkat per akun
- Android belum dikerjakan
