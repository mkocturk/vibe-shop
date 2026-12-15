package store

import "testing"

func TestFormatTL(t *testing.T) {
	tests := map[int]string{
		0:         "0,00 TL",
		5:         "0,05 TL",
		100:       "1,00 TL",
		8990:      "89,90 TL",
		99999:     "999,99 TL",
		100000:    "1.000,00 TL",
		199990:    "1.999,90 TL",
		123456789: "1.234.567,89 TL",
	}
	for kurus, want := range tests {
		if got := formatTL(kurus); got != want {
			t.Errorf("formatTL(%d) = %q, want %q", kurus, got, want)
		}
	}
}
