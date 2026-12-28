# Membuat game untuk RoLive (API versi 1)

Game adalah halaman web. Game hanya berbicara dengan `window.RoLive`;
game tidak perlu tahu soal TikTok dan tidak boleh memegang API key.

## Isi folder game

```
nama-game/
  manifest.json
  index.html
  game.js
  thumb.png
```

`index.html` memuat SDK:

```html
<script src="/sdk/rolive-sdk.js"></script>
<script src="game.js"></script>
```

Script harus berupa file terpisah. Script inline diblokir.

## Event

```js
RoLive.on('chat',   e => { /* e.message */ });
RoLive.on('gift',   e => { if (e.isFinal) { /* e.giftName, e.count, e.diamonds */ } });
RoLive.on('like',   e => { /* e.count */ });
RoLive.on('follow', e => { });
RoLive.on('action', a => { /* a.id, a.name, a.user, a.ev */ });
```

| Field | Ada di | Isi |
|---|---|---|
| `type` | semua | `chat`, `gift`, `like`, `follow` |
| `senderUid`, `sender` | semua | ID dan nama penonton |
| `avatar` | semua | URL `https://`, bisa kosong |
| `timestamp` | semua | milidetik |
| `sim` | semua | `true` untuk event uji |
| `message` | chat | maksimal 120 karakter |
| `giftName`, `giftImage` | gift | nama dan gambar gift |
| `count` | gift, like | jumlah |
| `diamonds` | gift | total diamond |
| `isFinal` | gift | `true` saat rentetan gift selesai |

`on` mengembalikan fungsi untuk berhenti mendengarkan.
Event lain: `event` (semua event), `settings`, `status`, `lang`, `connection`.

## Aksi

Aksi adalah efek yang dipicu gift. Streamer bisa mengganti gift pemicunya di app.
Nama gift didahulukan dari jumlah diamond, dan satu gift memicu paling banyak satu aksi.

## manifest.json

```json
{
  "apiVersion": 1,
  "id": "nama-game",
  "name": "Nama Game",
  "description": "Penjelasan singkat.",
  "version": "1.0.0",
  "type": "web",
  "entry": "index.html",
  "thumb": "thumb.png",
  "aspect": "9:16",
  "tags": ["chat"],
  "events": ["chat", "gift"],
  "capabilities": { "ai": false, "tts": false },
  "actions": [
    { "id": "boss", "label": "Panggil boss", "default": { "gift": "Lion", "minDiamonds": 500 } }
  ],
  "settings": [
    { "id": "suara", "label": "Suara", "type": "boolean", "default": true }
  ]
}
```

- `id`: huruf kecil, angka, `-`, maksimal 40, sama dengan nama folder.
- `apiVersion`: kalau kosong dianggap 1.
- `events`: hanya `chat`, `gift`, `like`, `follow`.
- `settings[].type`: `boolean`, `number`, `select`, `text`.
- `free: true` membuat game bisa dimainkan tanpa langganan.

## Fungsi lain

```js
RoLive.settings.get('suara', true);
RoLive.t('Halo', 'Hello');                 // ikut bahasa app
const jawab = await RoLive.ai.decide({ system: '...', user: '...' }); // null = pakai aturan sendiri
await RoLive.voice.speak('Selamat datang');
```

## Tes tanpa live

```js
RoLive.simulate({ type: 'gift', sender: 'Budi', giftName: 'Lion', diamonds: 500 });
```
