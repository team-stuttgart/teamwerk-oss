package videos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// box baut eine MP4-Box aus Typ und Inhalt.
func box(typ string, body ...[]byte) []byte {
	payload := bytes.Join(body, nil)
	b := make([]byte, 8, 8+len(payload))
	binary.BigEndian.PutUint32(b, uint32(8+len(payload)))
	copy(b[4:], typ)
	return append(b, payload...)
}

// initSegment baut ein minimales Init-Segment wie ffmpeg 5.1: Video-Track mit
// leerer sdtp in der Sample-Tabelle, Audio-Track ohne.
func initSegment(withSdtp bool) []byte {
	empty := []byte{0, 0, 0, 0} // version/flags, null Einträge
	videoStbl := [][]byte{box("stsd", empty), box("stts", empty, empty)}
	if withSdtp {
		videoStbl = append(videoStbl, box("sdtp", empty))
	}
	videoStbl = append(videoStbl, box("stsz", empty, empty, empty))
	trak := func(stbl ...[]byte) []byte {
		return box("trak", box("tkhd", empty), box("mdia", box("mdhd", empty), box("minf", box("stbl", stbl...))))
	}
	return bytes.Join([][]byte{
		box("ftyp", []byte("iso5")),
		box("moov",
			box("mvhd", empty),
			trak(videoStbl...),
			trak(box("stsd", empty), box("stsz", empty, empty, empty)),
			box("mvex", box("trex", empty))),
	}, nil)
}

func TestRemoveSdtpBoxes_EntferntLeereSdtpUndPasstGroessenAn(t *testing.T) {
	got, n, err := removeSdtpBoxes(initSegment(true))
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("removed = %d, want 1", n)
	}
	// Ergebnis muss byte-gleich dem Segment sein, das nie eine sdtp hatte —
	// das beweist zugleich, dass alle Elterngrößen korrekt verkleinert wurden.
	if want := initSegment(false); !bytes.Equal(got, want) {
		t.Fatalf("result differs from segment without sdtp:\n got %x\nwant %x", got, want)
	}
}

func TestStripInitSdtp_OhneSdtpBleibtDateiUnveraendert(t *testing.T) {
	path := filepath.Join(t.TempDir(), "init.mp4")
	orig := initSegment(false)
	if err := os.WriteFile(path, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := stripInitSdtp(path)
	if err != nil || n != 0 {
		t.Fatalf("stripInitSdtp = %d, %v; want 0, nil", n, err)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, orig) {
		t.Fatal("file changed although it had no sdtp")
	}
}

func TestStripInitSdtp_ErsetztDateiUndBehaeltRechte(t *testing.T) {
	path := filepath.Join(t.TempDir(), "init.mp4")
	if err := os.WriteFile(path, initSegment(true), 0o640); err != nil {
		t.Fatal(err)
	}
	if n, err := stripInitSdtp(path); err != nil || n != 1 {
		t.Fatalf("stripInitSdtp = %d, %v; want 1, nil", n, err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, initSegment(false)) {
		t.Fatal("sdtp not removed from file")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %v, want 0640", fi.Mode().Perm())
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}
}

func TestStripInitSdtp_KaputteBoxFehlerUndDateiUnangetastet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "init.mp4")
	broken := initSegment(true)
	binary.BigEndian.PutUint32(broken[len(box("ftyp", []byte("iso5"))):], 1<<20) // moov größer als Datei
	if err := os.WriteFile(path, broken, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := stripInitSdtp(path); !errors.Is(err, errBadBox) {
		t.Fatalf("err = %v, want errBadBox", err)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, broken) {
		t.Fatal("broken file was modified")
	}
}
