package mail

import (
	"bytes"
	stdmail "net/mail"
	"strings"
	"testing"
)

func TestBuildMessageSanitizesHeadersAndBuildsAlternativeParts(t *testing.T) {
	raw := buildMessage("ElectTN <no-reply@example.com>", Message{
		To:      "alice@example.com",
		Subject: "Annonce\r\nBcc: attacker@example.com",
		Text:    "Version texte",
		HTML:    "<p>Version HTML</p>",
	})
	message := string(raw)

	parsed, err := stdmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("read message: %v", err)
	}
	if parsed.Header.Get("Bcc") != "" {
		t.Fatalf("subject header injection created a Bcc header")
	}
	if !strings.Contains(parsed.Header.Get("Subject"), "Annonce") {
		t.Fatalf("unexpected subject: %q", parsed.Header.Get("Subject"))
	}
	if strings.Contains(message, "\r\nBcc: attacker@example.com") {
		t.Fatalf("subject header injection was not sanitized:\n%s", message)
	}
	if !strings.Contains(message, `Content-Type: multipart/alternative`) {
		t.Fatalf("missing multipart content type:\n%s", message)
	}
	if !strings.Contains(message, "text/plain") || !strings.Contains(message, "text/html") {
		t.Fatalf("missing alternative body parts:\n%s", message)
	}
	if !bytes.Contains(raw, []byte("Version texte")) {
		t.Fatalf("plain text body missing")
	}
}

func TestToCRLFNormalizesMixedLineEndings(t *testing.T) {
	got := toCRLF("a\nb\r\nc")
	if got != "a\r\nb\r\nc" {
		t.Fatalf("unexpected line endings: %q", got)
	}
}
