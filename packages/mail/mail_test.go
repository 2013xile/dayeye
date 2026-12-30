package mail

import (
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestMailSink(t *testing.T) {
	path := t.TempDir() + "/mail.log"
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	m := NewFileMailer(path)
	if err := m.Send(t.Context(), Message{"a@example.org", "Verify", "link"}); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal(err)
	}
	if err := m.Send(t.Context(), Message{"a@example.org", "Verify\r\nCc: bad", "link"}); err == nil {
		t.Fatal("accepted header injection")
	}
}

func TestConcurrentFileMail(t *testing.T) {
	path := t.TempDir() + "/mail.log"
	sink := NewFileMailer(path)
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			if err := sink.Send(t.Context(), Message{"a@example.org", "Verify", fmt.Sprint(i)}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 100 {
		if strings.Count(string(data), fmt.Sprintf("a@example.org Verify %d\n", i)) != 1 {
			t.Fatal(i)
		}
	}
}

func TestMIME(t *testing.T) {
	msg := Message{"a@example.org", "Verify café", "Line 1 — naïve\nLine 2\r\nLine 3\rlink"}
	var out strings.Builder
	if err := writeMessage(&out, "from@example.org", msg); err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(strings.ReplaceAll(out.String(), "\r\n", ""), "\r\n") {
		t.Fatal("bare newline")
	}
	m, err := mail.ReadMessage(strings.NewReader(out.String()))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil || subject != msg.Subject || m.Header.Get("MIME-Version") != "1.0" || m.Header.Get("Content-Type") != "text/plain; charset=UTF-8" || m.Header.Get("Content-Transfer-Encoding") != "quoted-printable" {
		t.Fatal(m.Header, err)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(m.Body))
	if err != nil || string(body) != "Line 1 — naïve\r\nLine 2\r\nLine 3\r\nlink" {
		t.Fatal(string(body), err)
	}
}
