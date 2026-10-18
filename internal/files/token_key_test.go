package files

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
)

// Download-Tokens hängen an einem abgeleiteten Schlüssel: dieselbe Payload,
// direkt mit JWT_SECRET signiert, gilt nicht.
func TestDownloadToken_EigenerSchluessel(t *testing.T) {
	tok := generateDownloadToken(7, 3, "geheim-geheim-geheim-geheim-1234")
	if uid, err := validateDownloadToken(tok, 7, "geheim-geheim-geheim-geheim-1234"); err != nil || uid != 3 {
		t.Fatalf("gültiges Token abgelehnt: uid=%d err=%v", uid, err)
	}
	payload := strings.SplitN(tok, ".", 2)[0]
	mac := hmac.New(sha256.New, []byte("geheim-geheim-geheim-geheim-1234"))
	mac.Write([]byte(payload))
	forged := payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if _, err := validateDownloadToken(forged, 7, "geheim-geheim-geheim-geheim-1234"); err == nil {
		t.Error("mit dem Roh-Secret signiertes Token darf nicht gelten")
	}
}
