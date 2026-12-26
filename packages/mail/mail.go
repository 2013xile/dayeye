// Package mail delivers plain text via Resend, SMTP or a private file.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"sync"
	"time"
)

type Message struct{ To, Subject, Text string }
type Mailer interface {
	Send(context.Context, Message) error
}
type mailFunc func(context.Context, Message) error

func (m mailFunc) Send(ctx context.Context, msg Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !mailbox(msg.To) || strings.ContainsAny(msg.Subject, "\r\n") {
		return errors.New("invalid mail headers")
	}
	return m(ctx, msg)
}

func mailbox(raw string) bool {
	a, err := mail.ParseAddress(raw)
	return err == nil && a.Address == raw && !strings.ContainsAny(raw, "\r\n")
}

func NewResendMailer(key, from string) Mailer {
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return mailFunc(func(ctx context.Context, msg Message) error {
		if !mailbox(from) || key == "" {
			return errors.New("invalid Resend configuration")
		}
		data, err := json.Marshal(map[string]any{"from": from, "to": []string{msg.To}, "subject": msg.Subject, "text": msg.Text})
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(data))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode/100 != 2 {
			return errors.New("mail rejected")
		}
		return nil
	})
}

// NewFileMailer appends private development mail in an operator-owned directory.
func NewFileMailer(path string) Mailer {
	var mu sync.Mutex
	return mailFunc(func(ctx context.Context, msg Message) error {
		mu.Lock()
		defer mu.Unlock()
		if err := ctx.Err(); err != nil {
			return err
		}
		if st, err := os.Lstat(path); err == nil && !st.Mode().IsRegular() {
			return errors.New("expected regular mail file")
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		defer f.Close()
		if err = f.Chmod(0600); err != nil {
			return err
		}
		_, err = fmt.Fprintln(f, msg.To, msg.Subject, msg.Text)
		return err
	})
}

type SMTPConfig struct{ Host, Port, User, Password, From string }

func NewSMTPMailer(c SMTPConfig) Mailer {
	if c.Port == "" {
		c.Port = "587"
	}
	return mailFunc(c.send)
}

func (c SMTPConfig) send(ctx context.Context, msg Message) error {
	if !mailbox(c.From) {
		return errors.New("invalid SMTP sender")
	}

	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(c.Host, c.Port))
	if err != nil {
		return err
	}
	defer conn.Close()
	raw := conn
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	cfg := &tls.Config{ServerName: c.Host, MinVersion: tls.VersionTLS12}
	if c.Port == "465" {
		conn = tls.Client(conn, cfg)
	}
	client, err := smtp.NewClient(conn, c.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if c.Port != "465" {
		if err = client.StartTLS(cfg); err != nil {
			return err
		}
	}
	if c.User != "" {
		if err = client.Auth(smtp.PlainAuth("", c.User, c.Password, c.Host)); err != nil {
			return err
		}
	}
	if err = client.Mail(c.From); err != nil {
		return err
	}
	if err = client.Rcpt(msg.To); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if err = writeMessage(w, c.From, msg); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func writeMessage(w io.Writer, from string, msg Message) error {
	if _, err := fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n", from, msg.To, mime.QEncoding.Encode("UTF-8", msg.Subject)); err != nil {
		return err
	}
	// Quoted-printable normalizes line endings and supports 7-bit transports.
	body := quotedprintable.NewWriter(w)
	if _, err := io.WriteString(body, msg.Text); err != nil {
		return err
	}
	return body.Close()
}
