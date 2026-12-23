package mailer

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html"
	"log/slog"
	"mime/quotedprintable"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/config"
)

//go:embed assets/icon-192.png
var logoPNG []byte

// UseInstanceLogo ersetzt das eingebaute Mail-Logo durch icons/icon-192.png
// aus dem Instanz-Verzeichnis (INSTANCE_ASSETS_DIR), falls vorhanden. Einmal
// beim Programmstart aufrufen.
func UseInstanceLogo(assetsDir string) {
	if assetsDir == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(assetsDir, "icons", "icon-192.png"))
	if err != nil {
		return
	}
	logoPNG = data
}

var urlRe = regexp.MustCompile(`https?://\S+`)

type Mailer struct {
	cfg      config.SMTPConfig
	fromAddr string
	baseURL  string
	clubName string
	disabled bool
	outbox   *Outbox
}

// New baut einen Mailer. clubName erscheint im Kopf jeder HTML-Mail.
func New(cfg config.SMTPConfig, baseURL, clubName string, disabled bool) *Mailer {
	fromAddr := cfg.User
	if addr, err := mail.ParseAddress(cfg.From); err == nil {
		fromAddr = addr.Address
	}
	return &Mailer{cfg: cfg, fromAddr: fromAddr, baseURL: baseURL, clubName: clubName, disabled: disabled}
}

// Message ist eine aufgezeichnete Mail (nur NewRecorder).
type Message struct {
	To, Subject, Body string
	Attachments       []Attachment
}

// Outbox sammelt Mails eines Recorder-Mailers, statt sie zu versenden.
type Outbox struct {
	mu   sync.Mutex
	msgs []Message
}

// Messages liefert eine Kopie der bisher aufgezeichneten Mails.
func (o *Outbox) Messages() []Message {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]Message(nil), o.msgs...)
}

func (o *Outbox) add(m Message) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.msgs = append(o.msgs, m)
}

// NewRecorder liefert einen Mailer, der nichts versendet, sondern jede Mail in
// der Outbox ablegt — für Tests, die Empfänger, Betreff, Text oder Anhänge
// prüfen.
func NewRecorder(baseURL, clubName string) (*Mailer, *Outbox) {
	o := &Outbox{}
	m := New(config.SMTPConfig{}, baseURL, clubName, true)
	m.outbox = o
	return m, o
}

// skip meldet, ob die Mail nicht über SMTP geht (MAILER_DISABLED oder
// Recorder), und zeichnet sie im Recorder-Fall auf.
func (m *Mailer) skip(to, subject, textBody string, attachments []Attachment) bool {
	if m.outbox != nil {
		m.outbox.add(Message{To: to, Subject: subject, Body: textBody, Attachments: attachments})
		return true
	}
	if m.disabled {
		slog.Info("mailer disabled", "to", to, "subject", subject, "attachments", len(attachments))
		return true
	}
	return false
}

func (m *Mailer) Send(to, subject, textBody string) error {
	if m.skip(to, subject, textBody, nil) {
		return nil
	}
	auth := smtp.PlainAuth("", m.cfg.User, m.cfg.Password, m.cfg.Host)

	b := make([]byte, 12)
	rand.Read(b)
	msgID := fmt.Sprintf("<%x@%s>", b, m.cfg.Host)
	relBoundary := fmt.Sprintf("=_%x_related", b)
	altBoundary := fmt.Sprintf("=_%x_alt", b)

	encodedSubject := "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?="

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: %s\r\n", m.cfg.From)
	fmt.Fprintf(&buf, "To: %s\r\n", to)
	fmt.Fprintf(&buf, "Subject: %s\r\n", encodedSubject)
	fmt.Fprintf(&buf, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&buf, "Message-ID: %s\r\n", msgID)
	fmt.Fprintf(&buf, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&buf, "Precedence: transactional\r\n")
	fmt.Fprintf(&buf, "X-Mailer: TeamWERK\r\n")
	fmt.Fprintf(&buf, "Content-Type: multipart/related; boundary=\"%s\"\r\n\r\n", relBoundary)

	// multipart/alternative block
	fmt.Fprintf(&buf, "--%s\r\n", relBoundary)
	fmt.Fprintf(&buf, "Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", altBoundary)

	// text/plain part
	fmt.Fprintf(&buf, "--%s\r\n", altBoundary)
	buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	qpw := quotedprintable.NewWriter(&buf)
	qpw.Write([]byte(textBody)) //nolint:errcheck
	qpw.Close()

	// text/html part
	fmt.Fprintf(&buf, "\r\n--%s\r\n", altBoundary)
	buf.WriteString("Content-Type: text/html; charset=utf-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	qpw = quotedprintable.NewWriter(&buf)
	qpw.Write([]byte(m.textToHTML(subject, textBody))) //nolint:errcheck
	qpw.Close()
	fmt.Fprintf(&buf, "\r\n--%s--\r\n", altBoundary)

	// inline logo as CID attachment
	fmt.Fprintf(&buf, "\r\n--%s\r\n", relBoundary)
	buf.WriteString("Content-Type: image/png\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n")
	buf.WriteString("Content-ID: <logo@teamwerk>\r\n")
	buf.WriteString("Content-Disposition: inline; filename=\"icon-192.png\"\r\n\r\n")
	enc := base64.NewEncoder(base64.StdEncoding, &buf)
	enc.Write(logoPNG) //nolint:errcheck
	enc.Close()
	buf.WriteString("\r\n")

	fmt.Fprintf(&buf, "\r\n--%s--\r\n", relBoundary)

	addr := fmt.Sprintf("%s:%d", m.cfg.Host, m.cfg.Port)
	return sendMail(addr, auth, m.fromAddr, []string{to}, buf.Bytes())
}

// actionButtonLabel returns a CTA label if the URL is a known action link, otherwise "".
func actionButtonLabel(u string) string {
	switch {
	case strings.Contains(u, "/register"):
		return "Konto erstellen"
	case strings.Contains(u, "/reset-password"):
		return "Passwort zurücksetzen"
	case strings.Contains(u, "/profile/email/confirm"):
		return "E-Mail-Adresse bestätigen"
	default:
		return ""
	}
}

// textToHTML converts a plain-text email body to a branded HTML version in the
// instance's colors and UI variant. Action URLs become CTA buttons; other URLs
// become inline links.
func (m *Mailer) textToHTML(subject, text string) string {
	c := mailColors
	matchday := mailVariant == "matchday"
	locs := urlRe.FindAllStringIndex(text, -1)
	var content strings.Builder
	prev := 0
	for _, loc := range locs {
		content.WriteString(html.EscapeString(text[prev:loc[0]]))
		u := text[loc[0]:loc[1]]
		uEsc := html.EscapeString(u)
		switch label := actionButtonLabel(u); {
		case label != "" && matchday:
			// Geschert wie .ui-btn-primary; die innere Spanne schert die Schrift
			// zurück. Clients ohne transform (Gmail, Outlook) zeigen ein Rechteck.
			fmt.Fprintf(&content,
				`<p style="text-align:center;margin:28px 0"><a href="%s" style="display:inline-block;background:%s;border:2px solid %s;color:%s;font-family:%s;font-style:italic;font-weight:800;font-size:18px;letter-spacing:.02em;text-transform:uppercase;padding:12px 28px;text-decoration:none;transform:skewX(-8deg)"><span style="display:inline-block;transform:skewX(8deg)">%s</span></a></p>`,
				uEsc, c["ink"], c["ink"], c["white"], mdDisplayFont, label,
			)
		case label != "":
			fmt.Fprintf(&content,
				`<p style="text-align:center;margin:24px 0"><a href="%s" style="display:inline-block;background:%s;color:%s;font-weight:700;padding:12px 28px;border-radius:6px;text-decoration:none;font-size:15px">%s</a></p>`,
				uEsc, c["accent"], c["ink"], label,
			)
		default:
			fmt.Fprintf(&content,
				`<a href="%s" style="color:%s;font-weight:600;word-break:break-all">%s</a>`,
				uEsc, c["ink"], uEsc,
			)
		}
		prev = loc[1]
	}
	content.WriteString(html.EscapeString(text[prev:]))

	var pTags []string
	for _, block := range strings.Split(content.String(), "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		if strings.HasPrefix(block, "<p") || strings.HasPrefix(block, "<div") {
			pTags = append(pTags, block)
		} else {
			pTags = append(pTags, "<p>"+strings.ReplaceAll(block, "\n", "<br>")+"</p>")
		}
	}

	body := strings.Join(pTags, "\n")
	if matchday {
		return m.matchdayHTML(subject, body)
	}
	return `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head>
<body style="font-family:Arial,Helvetica,sans-serif;background:#ffffff;margin:0;padding:24px">
<div style="max-width:520px;margin:0 auto;background:` + c["surface-card"] + `;border-radius:12px;overflow:hidden;border-top:4px solid ` + c["accent"] + `;box-shadow:0 1px 3px 0 rgba(0,0,0,.1),0 1px 2px -1px rgba(0,0,0,.1)">
  <div style="padding:20px 24px;border-bottom:1px solid ` + c["border-subtle"] + `">
    <table width="100%" cellpadding="0" cellspacing="0" border="0" role="presentation"><tr>
      <td width="52" style="vertical-align:middle">
        <img src="cid:logo@teamwerk" alt="` + html.EscapeString(m.clubName) + `" width="44" height="44" style="display:block;border-radius:6px">
      </td>
      <td style="vertical-align:middle;padding-left:12px">
        <span style="color:` + c["ink"] + `;font-weight:700;font-size:20px;display:block;letter-spacing:-.5px">TeamWERK</span>
        <span style="color:` + c["text-muted"] + `;font-size:12px;display:block;margin-top:1px">` + html.EscapeString(m.clubName) + `</span>
      </td>
    </tr></table>
  </div>
  <div style="padding:28px 24px;background:` + c["surface-card"] + `;color:` + c["text"] + `;font-size:15px;line-height:1.7">
` + body + `
  </div>
  <div style="padding:16px 24px;background:` + c["surface-card"] + `;border-top:1px solid ` + c["border-subtle"] + `;font-size:12px;color:` + c["text-muted"] + `">
    Diese E-Mail wurde von TeamWERK automatisch versandt.
  </div>
</div>
</body>
</html>`
}

// Schriften der Variante matchday. Clients mit @font-face (Apple Mail, iOS)
// laden Barlow von der Instanz, alle anderen fallen auf Impact/Arial zurück.
const (
	mdDisplayFont = `'Barlow Condensed',Impact,'Arial Narrow',sans-serif`
	mdBodyFont    = `Barlow,Arial,Helvetica,sans-serif`
)

// matchdayHTML rahmt body wie die App in der Variante matchday
// (web/src/matchday.css): App-Leiste in Ink, Seitenkopf in Akzent mit dem
// Betreff als Titel, Inhalt auf weißer Fläche, keine Rundungen. Tabellen
// statt Flexbox, Farben vorab gemischt: Mail-Clients kennen weder
// color-mix noch Masken.
func (m *Mailer) matchdayHTML(subject, body string) string {
	c := mailColors
	surface := mixHex(c["ink"], c["white"], 5)
	hair := mixHex(c["ink"], c["white"], 12)
	club := html.EscapeString(m.clubName)
	fonts := ""
	if m.baseURL != "" {
		base := html.EscapeString(strings.TrimRight(m.baseURL, "/"))
		fonts = `<style>
@font-face{font-family:'Barlow';font-weight:400;src:url('` + base + `/fonts/barlow-400.woff2') format('woff2')}
@font-face{font-family:'Barlow';font-weight:600;src:url('` + base + `/fonts/barlow-600.woff2') format('woff2')}
@font-face{font-family:'Barlow Condensed';font-weight:800;font-style:italic;src:url('` + base + `/fonts/barlow-condensed-800i.woff2') format('woff2')}
@font-face{font-family:'Barlow Condensed';font-weight:900;font-style:italic;src:url('` + base + `/fonts/barlow-condensed-900i.woff2') format('woff2')}
</style>`
	}
	return `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">` + fonts + `</head>
<body style="font-family:` + mdBodyFont + `;background:` + surface + `;margin:0;padding:24px 0">
<table width="100%" cellpadding="0" cellspacing="0" border="0" role="presentation"><tr><td align="center" style="padding:0 12px">
<table width="100%" cellpadding="0" cellspacing="0" border="0" role="presentation" style="max-width:520px;background:` + c["white"] + `;border-collapse:collapse">
  <tr><td style="background:` + c["ink"] + `;padding:12px 20px">
    <table cellpadding="0" cellspacing="0" border="0" role="presentation"><tr>
      <td width="40" style="vertical-align:middle">
        <img src="cid:logo@teamwerk" alt="` + club + `" width="40" height="40" style="display:block">
      </td>
      <td style="vertical-align:middle;padding-left:12px">
        <span style="display:block;color:` + c["white"] + `;font-family:` + mdDisplayFont + `;font-style:italic;font-weight:900;font-size:20px;line-height:1.1;text-transform:uppercase">TeamWERK</span>
        <span style="display:block;color:` + c["accent"] + `;font-size:12px;font-weight:600;margin-top:2px">` + club + `</span>
      </td>
    </tr></table>
  </td></tr>
  <tr><td style="background:` + c["accent"] + `;color:` + c["ink"] + `;padding:22px 20px 24px;font-family:` + mdDisplayFont + `;font-style:italic;font-weight:900;font-size:30px;line-height:1;text-transform:uppercase">` + html.EscapeString(subject) + `</td></tr>
  <tr><td style="padding:24px 20px;color:` + c["text"] + `;font-size:16px;line-height:1.6">
` + body + `
  </td></tr>
  <tr><td style="padding:14px 20px;border-top:1px solid ` + hair + `;font-size:12px;color:` + c["text-muted"] + `">
    Diese E-Mail wurde von TeamWERK automatisch versandt.
  </td></tr>
</table>
</td></tr></table>
</body>
</html>`
}
