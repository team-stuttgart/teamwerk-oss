package mailer

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/config"
)

// fakeSMTP spielt einen minimalen SMTP-Server ohne STARTTLS und AUTH und
// liefert den empfangenen DATA-Teil über den Channel.
func fakeSMTP(t *testing.T) (addr string, got <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	ch := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		reply := func(s string) { conn.Write([]byte(s + "\r\n")) } //nolint:errcheck
		reply("220 fake")
		var data strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					ch <- data.String()
					reply("250 ok")
					continue
				}
				data.WriteString(line)
				continue
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				reply("250 fake")
			case cmd == "DATA":
				inData = true
				reply("354 go")
			case cmd == "QUIT":
				reply("221 bye")
				return
			default:
				reply("250 ok")
			}
		}
	}()
	return ln.Addr().String(), ch
}

func testMailer(t *testing.T, addr string) *Mailer {
	t.Helper()
	host, port, _ := net.SplitHostPort(addr)
	p, _ := strconv.Atoi(port)
	return New(config.SMTPConfig{Host: host, Port: p, User: "u", Password: "p", From: "Verein <noreply@example.org>"}, "https://example.org", "SV Musterstadt", false)
}

func TestSend_ZustellungUeberSMTP(t *testing.T) {
	addr, got := fakeSMTP(t)
	if err := testMailer(t, addr).Send("max@example.org", "Betreff", "Hallo Max"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	select {
	case data := <-got:
		if !strings.Contains(data, "To: max@example.org") {
			t.Fatalf("DATA ohne Empfänger-Kopf:\n%s", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Server hat keine Mail empfangen")
	}
}

// TestSend_SchweigenderServerLaeuftInTimeout: Ein Server, der die Verbindung
// annimmt und nie antwortet, darf den Versand nicht unbegrenzt festhalten.
func TestSend_SchweigenderServerLaeuftInTimeout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			time.Sleep(5 * time.Second)
		}
	}()

	old := smtpIOTimeout
	smtpIOTimeout = 200 * time.Millisecond
	defer func() { smtpIOTimeout = old }()

	start := time.Now()
	err = testMailer(t, ln.Addr().String()).Send("max@example.org", "Betreff", "Hallo")
	if err == nil {
		t.Fatal("Send gegen schweigenden Server: kein Fehler")
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("Send brauchte %v, erwartet Abbruch nach ~200ms", d)
	}
}
