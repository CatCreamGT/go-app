package tts

import "testing"

func TestChoose(t *testing.T) {
	if got := Choose("ardi_berat", Options{}); got != "ardi_berat" {
		t.Fatal("tanpa pilihan harus ikut karakter:", got)
	}
	if got := Choose("ardi_berat", Options{Default: "gadis"}); got != "gadis" {
		t.Fatal("default tidak dipakai:", got)
	}
	for range 50 {
		p, ok := find(Choose("guy", Options{Default: "gadis", Random: true}))
		if !ok || p.Lang != "id" {
			t.Fatal("suara acak harus satu bahasa dengan default:", p.ID)
		}
	}
}

func TestLang(t *testing.T) {
	if Lang("gadis") != "id" || Lang("guy") != "en" || Lang("") != "" {
		t.Fatal("bahasa preset salah")
	}
}
