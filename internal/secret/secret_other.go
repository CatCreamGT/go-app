// Package secret melindungi token dan API key yang disimpan di disk.
//go:build !windows

package secret

// Di luar Windows token hanya dilindungi izin berkas (0600).
func Protect(b []byte) ([]byte, error)   { return b, nil }
func Unprotect(b []byte) ([]byte, error) { return b, nil }
