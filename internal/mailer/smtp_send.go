package mailer

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"time"
)

// Zeitgrenzen für den SMTP-Versand. smtp.SendMail kennt keine: ein Server, der
// die Verbindung annimmt und dann schweigt, hielt den Versand-Job unbegrenzt
// fest (und damit background.Wait beim Herunterfahren). Variablen, damit Tests
// sie verkürzen können.
var (
	smtpDialTimeout = 10 * time.Second
	smtpIOTimeout   = 60 * time.Second
)

// sendMail entspricht smtp.SendMail (STARTTLS, wenn angeboten; AUTH, wenn
// angeboten), aber mit Dial-Timeout und einer Frist für das ganze Gespräch.
func sendMail(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", addr, smtpDialTimeout)
	if err != nil {
		return err
	}
	if err := conn.SetDeadline(time.Now().Add(smtpIOTimeout)); err != nil {
		conn.Close()
		return err
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()

	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	if a != nil {
		if ok, _ := c.Extension("AUTH"); ok {
			if err := c.Auth(a); err != nil {
				return err
			}
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, rcpt := range to {
		if err := c.Rcpt(rcpt); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	return c.Quit()
}
