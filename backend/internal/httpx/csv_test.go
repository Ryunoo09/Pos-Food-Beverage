package httpx

import "testing"

func TestCSVSanitize(t *testing.T) {
	tests := map[string]string{
		"":                   "",
		"Ayam Geprek":        "Ayam Geprek",
		"=1+1":               "'=1+1",
		"+62812":             "'+62812",
		"@SUM(A1)":           "'@SUM(A1)",
		"\tcmd":              "'\tcmd",
		"\rcmd":              "'\rcmd",
		"-1+2":               "'-1+2",
		"-12.50":             "-12.50",
		"-":                  "'-",
		"2026-11-19":         "2026-11-19",
		"=cmd|' /C calc'!A0": "'=cmd|' /C calc'!A0",
		"kasir.andi":         "kasir.andi",
	}
	for in, want := range tests {
		if got := CSVSanitize(in); got != want {
			t.Errorf("CSVSanitize(%q) = %q, mau %q", in, got, want)
		}
	}
}
