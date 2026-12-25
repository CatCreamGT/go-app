module rolive

go 1.27.3

require (
	github.com/egoist/mygo v1.0.0-beta.15
	github.com/gorilla/websocket v1.5.3
	github.com/steampoweredtaco/gotiktoklive v0.0.4
	golang.org/x/sys v0.50.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/benbjohnson/clock v1.3.0 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/erni27/imcache v1.2.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/gobwas/httphead v0.1.0 // indirect
	github.com/gobwas/pool v0.2.1 // indirect
	github.com/gobwas/ws v1.1.0 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/tphakala/go-mp3 v0.4.0 // indirect
	github.com/tphakala/simd v1.16.0 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	go.uber.org/ratelimit v0.3.1 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	google.golang.org/protobuf v1.33.0 // indirect
)

// Salinan dengan perbaikan foto profil dan gambar gift.
replace github.com/steampoweredtaco/gotiktoklive => ./third_party/gotiktoklive

tool github.com/egoist/mygo/cmd/mygo
