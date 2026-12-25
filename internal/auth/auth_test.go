package auth

import "testing"

func TestHashVerify(t *testing.T) {
	h, err := Hash("rahasia-uji-123")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, password, hash string
		want                 bool
	}{
		{"benar", "rahasia-uji-123", h, true},
		{"salah", "rahasia-uji-124", h, false},
		{"hash rusak", "rahasia-uji-123", "bukan-hash", false},
		{"hash kosong", "rahasia-uji-123", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Verify(tt.password, tt.hash); got != tt.want {
				t.Errorf("Verify = %v, mau %v", got, tt.want)
			}
		})
	}
	h2, _ := Hash("rahasia-uji-123")
	if h == h2 {
		t.Error("salt harus acak: dua hash dari password sama tidak boleh identik")
	}
}
