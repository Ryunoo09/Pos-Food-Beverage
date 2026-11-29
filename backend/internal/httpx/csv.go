package httpx

import "strconv"

// CSVSanitize menetralkan sel yang bisa dieksekusi spreadsheet sebagai
// formula (CSV injection). Sel berbahaya diberi awalan apostrof sehingga
// Excel/LibreOffice memperlakukannya sebagai teks.
//
// Angka negatif ("-12.50") dibiarkan agar tetap terbaca sebagai angka.
func CSVSanitize(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '@', '\t', '\r':
		return "'" + s
	case '-':
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return "'" + s
		}
	}
	return s
}
