// Package mail sends the announcement emails. It deliberately keeps the SMTP
// surface small: the rest of the application only depends on Mailer, which
// makes the log mailer and a fake in tests interchangeable.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Message is one already-rendered email.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

// Mailer sends messages one by one. Implementations must be safe to reuse for
// a whole campaign.
type Mailer interface {
	Send(ctx context.Context, msg Message) error
	Close() error
}

// Config holds the SMTP connection settings.
type Config struct {
	Host       string
	Port       int
	Username   string
	Password   string
	From       string
	Encryption string // starttls, tls or none
	Timeout    time.Duration
}

// New builds the mailer matching the configuration. An empty host selects the
// development log mailer.
func New(cfg Config) Mailer {
	if strings.TrimSpace(cfg.Host) == "" {
		return &LogMailer{}
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	return &SMTPMailer{cfg: cfg}
}

// LogMailer writes each message to the application log. It is used when no
// SMTP server is configured in development so the whole admin flow can be
// tested without sending anything.
type LogMailer struct{}

func (m *LogMailer) Send(_ context.Context, msg Message) error {
	log.Printf("mail (development log): to=%s subject=%q\n%s", msg.To, msg.Subject, msg.Text)
	return nil
}

func (m *LogMailer) Close() error { return nil }

// SMTPMailer keeps one connection open for a campaign. Reconnecting for every
// recipient is slow and many providers rate-limit new connections.
type SMTPMailer struct {
	cfg Config

	mu     sync.Mutex
	client *smtp.Client
	conn   net.Conn
}

func (m *SMTPMailer) Send(ctx context.Context, msg Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	// Providers close idle connections between two campaigns. The first attempt
	// on a stale socket fails before the payload is written, so reconnecting and
	// retrying once avoids marking a recipient as failed for a transient error.
	reusing := m.client != nil
	retryable, err := m.sendLocked(msg)
	if err != nil && retryable && reusing {
		m.reset()
		_, err = m.sendLocked(msg)
	}
	return err
}

// sendLocked writes one message over the shared connection. retryable reports
// whether the failure happened before the payload reached the server, the only
// case where retrying cannot deliver the message twice.
func (m *SMTPMailer) sendLocked(msg Message) (retryable bool, err error) {
	if err := m.ensureClient(); err != nil {
		return false, err
	}
	// Reuse the connection, but bound every individual message: a provider that
	// stops responding mid-campaign must surface as a recipient failure instead
	// of hanging the worker.
	if m.conn != nil {
		if err := m.conn.SetDeadline(time.Now().Add(m.cfg.Timeout)); err != nil {
			m.reset()
			return true, fmt.Errorf("smtp deadline: %w", err)
		}
	}

	from, err := mail.ParseAddress(m.cfg.From)
	if err != nil {
		return true, fmt.Errorf("invalid sender address: %w", err)
	}
	to, err := mail.ParseAddress(msg.To)
	if err != nil {
		return true, fmt.Errorf("invalid recipient address: %w", err)
	}

	if err := m.client.Mail(from.Address); err != nil {
		m.reset()
		return true, fmt.Errorf("smtp mail from: %w", err)
	}
	if err := m.client.Rcpt(to.Address); err != nil {
		m.reset()
		return true, fmt.Errorf("smtp rcpt to: %w", err)
	}
	writer, err := m.client.Data()
	if err != nil {
		m.reset()
		return true, fmt.Errorf("smtp data: %w", err)
	}
	// Past this point the server may have accepted a partial message: never
	// retry, otherwise the recipient could receive the email twice.
	if _, err := writer.Write(buildMessage(m.cfg.From, msg)); err != nil {
		m.reset()
		return false, fmt.Errorf("smtp write: %w", err)
	}
	if err := writer.Close(); err != nil {
		m.reset()
		return false, fmt.Errorf("smtp close data: %w", err)
	}
	return false, nil
}

func (m *SMTPMailer) ensureClient() error {
	if m.client != nil {
		return nil
	}

	address := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	conn, err := net.DialTimeout("tcp", address, m.cfg.Timeout)
	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}
	if err := conn.SetDeadline(time.Now().Add(m.cfg.Timeout)); err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp deadline: %w", err)
	}

	tlsConfig := &tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12}
	if m.cfg.Encryption == "tls" {
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.Handshake(); err != nil {
			_ = conn.Close()
			return fmt.Errorf("smtp tls handshake: %w", err)
		}
		conn = tlsConn
	}

	client, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp client: %w", err)
	}

	heloHost := "localhost"
	if addr, err := mail.ParseAddress(m.cfg.From); err == nil {
		if _, domain, ok := strings.Cut(addr.Address, "@"); ok && domain != "" {
			heloHost = domain
		}
	}
	if err := client.Hello(heloHost); err != nil {
		_ = client.Close()
		return fmt.Errorf("smtp hello: %w", err)
	}

	if m.cfg.Encryption == "starttls" {
		if err := client.StartTLS(tlsConfig); err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}
	if m.cfg.Username != "" {
		auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
		if err := client.Auth(auth); err != nil {
			_ = client.Close()
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	m.conn = conn
	m.client = client
	return nil
}

func (m *SMTPMailer) reset() {
	if m.client != nil {
		_ = m.client.Close()
	} else if m.conn != nil {
		_ = m.conn.Close()
	}
	m.client = nil
	m.conn = nil
}

func (m *SMTPMailer) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.client == nil {
		return nil
	}
	err := m.client.Quit()
	if err != nil {
		_ = m.client.Close()
	}
	m.client = nil
	m.conn = nil
	return err
}

// sanitizeHeader removes CR/LF so an admin-entered subject can never inject an
// extra header. Recipients come from the database but are normalised too.
func sanitizeHeader(value string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(value)
}

// buildMessage renders a multipart/alternative message with CRLF line endings.
func buildMessage(from string, msg Message) []byte {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	textHeader := textproto.MIMEHeader{
		"Content-Type":              {"text/plain; charset=UTF-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	}
	if part, err := writer.CreatePart(textHeader); err == nil {
		qp := quotedprintable.NewWriter(part)
		_, _ = qp.Write([]byte(toCRLF(msg.Text)))
		_ = qp.Close()
	}

	htmlHeader := textproto.MIMEHeader{
		"Content-Type":              {"text/html; charset=UTF-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	}
	if part, err := writer.CreatePart(htmlHeader); err == nil {
		qp := quotedprintable.NewWriter(part)
		_, _ = qp.Write([]byte(toCRLF(msg.HTML)))
		_ = qp.Close()
	}
	_ = writer.Close()

	var message bytes.Buffer
	fmt.Fprintf(&message, "From: %s\r\n", sanitizeHeader(from))
	fmt.Fprintf(&message, "To: %s\r\n", sanitizeHeader(msg.To))
	fmt.Fprintf(&message, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", sanitizeHeader(msg.Subject)))
	fmt.Fprintf(&message, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	message.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&message, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", writer.Boundary())
	message.Write(body.Bytes())

	return message.Bytes()
}

func toCRLF(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	return strings.ReplaceAll(value, "\n", "\r\n")
}
