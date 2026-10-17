package videos

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

// stripInitSdtp entfernt `sdtp`-Boxen aus dem fMP4-Init-Segment einer
// HEVC-Rendition. ffmpeg 5.1 (Debian 12, Prod-VPS) schreibt beim HLS-fMP4-Muxen
// eine leere `sdtp` (Sample Dependency Type, null Einträge) in die Sample-Tabelle
// des Init-Segments. Safari/AVFoundation (iPhone, Mac, Apple TV) lehnt das
// Init-Segment dann mit „Cannot Open – This media may be damaged“
// (CoreMedia -12848) ab; Chrome spielt es. Im Init-Segment gibt es keine
// Samples, die Box trägt also nie Information. Neuere ffmpeg-Versionen
// schreiben sie nicht mehr — die Funktion ist dann ein No-op.
//
// Die Datei wird atomar ersetzt (Temp-Datei + Rename) und nur angefasst, wenn
// sie eine `sdtp` enthält. Liefert die Zahl der entfernten Boxen.
func stripInitSdtp(path string) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	out, n, err := removeSdtpBoxes(b)
	if err != nil || n == 0 {
		return 0, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, fi.Mode().Perm()); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return 0, err
	}
	return n, nil
}

// sdtpContainers sind die Boxen auf dem Pfad moov/trak/mdia/minf/stbl, in dem
// eine `sdtp` liegt. Nur diese werden durchlaufen und in der Größe angepasst.
var sdtpContainers = map[string]bool{"moov": true, "trak": true, "mdia": true, "minf": true, "stbl": true}

var errBadBox = errors.New("videos: malformed mp4 box")

// removeSdtpBoxes ist der reine Kern von stripInitSdtp: entfernt jede `sdtp`
// unterhalb der sdtpContainers und baut die umschließenden Boxen mit
// angepasster Größe neu auf.
func removeSdtpBoxes(b []byte) ([]byte, int, error) {
	return stripLevel(b, false)
}

// stripLevel verarbeitet eine Folge von Geschwister-Boxen. inContainer gibt an,
// ob die Folge schon innerhalb von moov liegt (nur dort wird `sdtp` entfernt).
func stripLevel(b []byte, inContainer bool) ([]byte, int, error) {
	out := make([]byte, 0, len(b))
	removed := 0
	for off := 0; off < len(b); {
		if len(b)-off < 8 {
			return nil, 0, fmt.Errorf("%w: truncated header at %d", errBadBox, off)
		}
		size := int(binary.BigEndian.Uint32(b[off:]))
		typ := string(b[off+4 : off+8])
		if size == 0 {
			size = len(b) - off // Box reicht bis Dateiende
		}
		if size < 8 || off+size > len(b) {
			// size==1 (64-Bit-Größe) kommt im wenige KB großen Init-Segment nicht vor.
			return nil, 0, fmt.Errorf("%w: %q size %d at %d", errBadBox, typ, size, off)
		}
		box := b[off : off+size]
		switch {
		case inContainer && typ == "sdtp":
			removed++
		case sdtpContainers[typ]:
			body, n, err := stripLevel(box[8:], true)
			if err != nil {
				return nil, 0, err
			}
			hdr := make([]byte, 8)
			binary.BigEndian.PutUint32(hdr, uint32(8+len(body)))
			copy(hdr[4:], typ)
			out = append(append(out, hdr...), body...)
			removed += n
		default:
			out = append(out, box...)
		}
		off += size
	}
	return out, removed, nil
}
