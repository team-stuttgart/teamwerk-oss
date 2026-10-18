package files

import (
	"mime"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
)

// Dokumente dürfen beliebige Formate haben (Office, PDF, Bilder, …). Der Typ
// kommt deshalb nie vom Client: beim Upload wird der Inhalt gesnifft, die
// Endung dient nur als Hinweis für Container-Formate (Office = ZIP/OLE), und
// beim Ausliefern entscheidet eine Allowlist, was inline laufen darf. Eine
// hochgeladene .html/.svg/.js mit behauptetem Typ würde sonst unter dem
// App-Origin ausgeführt (Stored XSS).

var safeExtRe = regexp.MustCompile(`^\.[a-z0-9]{1,10}$`)

// safeExt liefert die kleingeschriebene Endung des Dateinamens, wenn sie nur
// aus [a-z0-9] besteht, sonst "".
func safeExt(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if !safeExtRe.MatchString(ext) {
		return ""
	}
	return ext
}

// extOnlyTypes sind Formate, die DetectContentType nur als generischen
// Container erkennt; für sie gilt der Typ zur Endung, wenn der Inhalt passt.
var extOnlyTypes = map[string]string{
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".odt":  "application/vnd.oasis.opendocument.text",
	".ods":  "application/vnd.oasis.opendocument.spreadsheet",
	".odp":  "application/vnd.oasis.opendocument.presentation",
	".doc":  "application/msword",
	".xls":  "application/vnd.ms-excel",
	".ppt":  "application/vnd.ms-powerpoint",
	".csv":  "text/csv",
	".md":   "text/markdown",
}

// detectStoredType bestimmt den zu speichernden MIME-Typ aus den ersten
// Bytes des Inhalts und der (bereinigten) Endung.
func detectStoredType(head []byte, ext string) string {
	sniffed, _, _ := mime.ParseMediaType(http.DetectContentType(head))
	switch sniffed {
	case "application/zip", "application/octet-stream":
		if t, ok := extOnlyTypes[ext]; ok && !strings.HasPrefix(t, "text/") {
			return t
		}
		return sniffed
	case "text/plain":
		if t, ok := extOnlyTypes[ext]; ok && strings.HasPrefix(t, "text/") {
			return t
		}
		return sniffed
	}
	return sniffed
}

// inlineTypes dürfen mit Content-Disposition: inline ausgeliefert werden.
var inlineTypes = map[string]bool{
	"application/pdf": true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/gif":       true,
	"image/webp":      true,
	"text/plain":      true,
}

// activeTypes werden nie mit ihrem Typ ausgeliefert, auch nicht als
// Attachment (ein Browser-Sniffer oder eine spätere inline-Anzeige könnte sie
// sonst ausführen).
func isActiveType(t string) bool {
	switch {
	case t == "text/html", t == "image/svg+xml", t == "text/xml",
		t == "application/xml", t == "application/xhtml+xml",
		strings.Contains(t, "javascript"), strings.Contains(t, "ecmascript"),
		t == "text/css", t == "application/wasm":
		return true
	}
	return false
}

// servedType liefert Content-Type und ob inline erlaubt ist. Bestandsdaten
// aus der Zeit vor dem Sniffing laufen ebenfalls hier durch.
func servedType(stored string) (contentType string, inlineOK bool) {
	t, _, err := mime.ParseMediaType(stored)
	if err != nil || t == "" || isActiveType(t) {
		return "application/octet-stream", false
	}
	if t == "text/plain" {
		return "text/plain; charset=utf-8", true
	}
	return t, inlineTypes[t]
}
