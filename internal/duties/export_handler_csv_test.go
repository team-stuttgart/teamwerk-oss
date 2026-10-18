package duties

import "testing"

func TestCsvSafeRow(t *testing.T) {
	got := csvSafeRow([]string{"=HYPERLINK(\"https://evil\")", "+1", "-2", "@SUM(A1)", "\tx", "Kasse", "", "13:00"})
	want := []string{"'=HYPERLINK(\"https://evil\")", "'+1", "'-2", "'@SUM(A1)", "'\tx", "Kasse", "", "13:00"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Zelle %d: %q, want %q", i, got[i], want[i])
		}
	}
}
