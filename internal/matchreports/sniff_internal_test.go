package matchreports

import "testing"

// Der Typ kommt aus dem Inhalt: eine HTML-Datei mit .png-Namen und
// image/png-Header ist kein Bild.
func TestSniffedImageExt(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	jpg := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00")
	cases := []struct {
		in   []byte
		ext  string
		isOK bool
	}{
		{png, "png", true},
		{jpg, "jpg", true},
		{[]byte("<html><script>alert(1)</script>"), "", false},
		{[]byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>"), "", false},
	}
	for _, c := range cases {
		ext, ok := sniffedImageExt(c.in)
		if ext != c.ext || ok != c.isOK {
			t.Errorf("sniffedImageExt(%q) = %q,%v; want %q,%v", c.in[:8], ext, ok, c.ext, c.isOK)
		}
	}
}
