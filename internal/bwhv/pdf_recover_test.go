package bwhv

import "testing"

// Ein kaputtes PDF liefert einen Fehler statt eines Panics (der Scheduler
// käme sonst nie bis MarkFailed).
func TestExtract_KaputtesPDFPanictNicht(t *testing.T) {
	for _, raw := range [][]byte{
		[]byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\ntrailer\n<< /Root 1 0 R /Size 3 >>\nstartxref\n9\n%%EOF"),
		[]byte("%PDF-1.7\nxref\n0 1\n0000000000 65535 f \ntrailer<</Size 1/Root 9 0 R>>\nstartxref\n9\n%%EOF"),
		[]byte("kein pdf"),
	} {
		if _, err := extract(raw); err == nil {
			t.Errorf("erwartet Fehler für %q", raw[:8])
		}
	}
}
