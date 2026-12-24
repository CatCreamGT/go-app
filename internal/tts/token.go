package tts

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"strings"
	"time"
)

// Sec-MS-GEC v2: "<checksum CS64>-<SHA-256>" dari teks hak cipta Edge,
// waktu (dibulatkan 5 menit), dan token. Dipindahkan dari msedge-tts 2.1.1.
const edgeCopyright = "Copyright (C) Microsoft Corporation. All rights reserved."

func secToken(now time.Time) string {
	sec := now.Unix() + 11644473600
	sec -= sec % 300
	msg := fmt.Appendf(nil, "%s%d%s", edgeCopyright, sec*10_000_000, token)
	sum := sha256.Sum256(msg)
	return strings.ToUpper(fmt.Sprintf("%x-%x", cs64(msg, sum[:]), sum))
}

func swap(v uint32) uint32 { return bits.RotateLeft32(v, 16) }

func term(word, key, a, b, c uint32) uint32 {
	sum := word*key + swap(word)*a
	product := swap(sum) * b
	return swap(product)*c + product
}

func mixWord(v uint32, m [4]uint32) uint32 {
	for _, x := range m {
		v = swap(v) * x
	}
	return v
}

func cs64(message, digest []byte) []byte {
	le := binary.LittleEndian
	first, second := le.Uint32(digest)|1, le.Uint32(digest[4:])|1
	// Pesan dibaca per pasang kata 32-bit, diisi nol sampai genap.
	padded := make([]byte, (len(message)+7)/8*8)
	copy(padded, message)
	var swapSum, lastSwap, mix, mixSum uint32
	for i := 0; i < len(padded); i += 8 {
		a, b := le.Uint32(padded[i:]), le.Uint32(padded[i+4:])
		firstSwap := term(a, first, 0xEF0569FB, 0x76F50F34, 0xC3EFEA97)
		lastSwap = term(b, second, 0xC31713DB, 0x1881CE3C, 0x35BD1EC9)
		swapSum += firstSwap + lastSwap
		mix = mixWord((mix+a)*first, [4]uint32{0xCF98B111, 0x87085B9F, 0x12CEB96D, 0x257E1D83})
		mixSum += mix
		mix = mixWord((mix+b)*second, [4]uint32{0xA27416F5, 0xD38396FF, 0x7C932B89, 0xBFA49F69})
		mixSum += mix
	}
	out := le.AppendUint32(nil, lastSwap^mix)
	return le.AppendUint32(out, swapSum^mixSum)
}
