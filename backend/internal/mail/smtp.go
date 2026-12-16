package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// ImplicitTLSPort is the SMTP port encrypted from the first byte. On any
// other port (587 is the usual one) the connection must switch to TLS with
// STARTTLS before the password is sent.
const ImplicitTLSPort = 465

// defaultSMTPTimeout bounds a send when the caller gave no deadline.
const defaultSMTPTimeout = 30 * time.Second

// SMTPConfig holds the settings of an SMTP provider (Resend, Brevo…).
type SMTPConfig struct {
	Host     string // e.g. smtp.resend.com
	Port     int    // 587 (STARTTLS) or 465 (implicit TLS)
	Username string
	Password string // secret: never logged, never sent unencrypted
	From     string // bare sender address, e.g. no-reply@kidseducareacademy.net
	FromName string // name shown to recipients, e.g. Kids Educare Academy
}

// SMTPSender sends e-mails through an SMTP provider, always encrypted.
type SMTPSender struct {
	cfg      SMTPConfig
	now      func() time.Time
	rootCAs  *x509.CertPool // nil = system certificates (tests replace it)
	dialAddr string         // "" = Host:Port (tests replace it)
}

// NewSMTPSender returns a sender for the given provider.
func NewSMTPSender(cfg SMTPConfig) *SMTPSender {
	return &SMTPSender{cfg: cfg, now: time.Now}
}

// Send delivers msg. Errors never quote an address or the content: they
// end up in the server logs.
func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	data, err := s.build(msg)
	if err != nil {
		return err
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultSMTPTimeout)
		defer cancel()
	}

	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	if s.dialAddr != "" {
		addr = s.dialAddr
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("smtp connect: %w", err)
	}
	// The deadline covers every exchange; cancelling ctx cuts the connection.
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	tlsConfig := &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12, RootCAs: s.rootCAs}
	if s.cfg.Port == ImplicitTLSPort {
		conn = tls.Client(conn, tlsConfig)
	}

	c, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp greeting: %w", err)
	}
	defer c.Close()

	if err := c.Hello(domainOf(s.cfg.From)); err != nil {
		return fmt.Errorf("smtp hello: %w", err)
	}
	if s.cfg.Port != ImplicitTLSPort {
		// Never fall back to plain text: the password would travel in clear.
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("smtp: the server does not offer STARTTLS, refusing to send unencrypted")
		}
		if err := c.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}
	if err := c.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err := c.Mail(s.cfg.From); err != nil {
		return fmt.Errorf("smtp sender refused: %w", err)
	}
	for i, to := range msg.To {
		if err := c.Rcpt(to); err != nil {
			// The server's reply usually repeats the address: keep the code only.
			return fmt.Errorf("smtp recipient %d of %d refused (code %s)", i+1, len(msg.To), replyCode(err))
		}
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp message refused: %w", err)
	}
	if err := c.Quit(); err != nil {
		return fmt.Errorf("smtp quit: %w", err)
	}
	return nil
}

// build writes msg in the e-mail format (RFC 5322): headers, a blank line,
// then the text in UTF-8, encoded as quoted-printable so it survives every
// server. Header values are kept on one line (no header injection).
func (s *SMTPSender) build(msg Message) ([]byte, error) {
	if len(msg.To) == 0 {
		return nil, errors.New("send e-mail: no recipient")
	}
	to := make([]string, len(msg.To))
	for i, address := range msg.To {
		if !isBareAddress(address) {
			return nil, fmt.Errorf("send e-mail: recipient %d of %d is not a valid address", i+1, len(msg.To))
		}
		to[i] = (&netmail.Address{Address: address}).String()
	}
	replyTo := SingleLine(msg.ReplyTo)
	if replyTo != "" && !isBareAddress(replyTo) {
		return nil, errors.New("send e-mail: reply-to is not a valid address")
	}

	var b bytes.Buffer
	header := func(name, value string) { fmt.Fprintf(&b, "%s: %s\r\n", name, value) }
	header("From", (&netmail.Address{Name: SingleLine(s.cfg.FromName), Address: s.cfg.From}).String())
	header("To", strings.Join(to, ", "))
	if replyTo != "" {
		header("Reply-To", (&netmail.Address{Address: replyTo}).String())
	}
	header("Subject", mime.QEncoding.Encode("utf-8", SingleLine(msg.Subject)))
	header("Date", s.now().Format(time.RFC1123Z))
	header("Message-ID", "<"+randomID()+"@"+domainOf(s.cfg.From)+">")
	header("MIME-Version", "1.0")

	if msg.HTML == "" {
		header("Content-Type", "text/plain; charset=utf-8")
		header("Content-Transfer-Encoding", "quoted-printable")
		b.WriteString("\r\n")
		if err := writeQuotedPrintable(&b, msg.Text); err != nil {
			return nil, err
		}
		b.WriteString("\r\n")
		return b.Bytes(), nil
	}

	for _, img := range msg.Images {
		if !isContentID(img.ContentID) || !isContentType(img.ContentType) || !isFilename(img.Filename) {
			return nil, errors.New("send e-mail: invalid embedded image")
		}
	}

	// multipart/alternative: the text version first, then the HTML version
	// (mail apps show the last one they can display). With images, the HTML
	// travels in a multipart/related with them.
	alt := multipart.NewWriter(&b)
	header("Content-Type", "multipart/alternative; boundary="+alt.Boundary())
	b.WriteString("\r\n")

	if err := writeTextPart(alt, "text/plain; charset=utf-8", msg.Text); err != nil {
		return nil, err
	}
	if len(msg.Images) == 0 {
		if err := writeTextPart(alt, "text/html; charset=utf-8", msg.HTML); err != nil {
			return nil, err
		}
	} else if err := writeRelated(alt, msg.HTML, msg.Images); err != nil {
		return nil, err
	}
	if err := alt.Close(); err != nil {
		return nil, fmt.Errorf("encode e-mail: %w", err)
	}
	return b.Bytes(), nil
}

// writeTextPart adds a quoted-printable text part to w.
func writeTextPart(w *multipart.Writer, contentType, text string) error {
	part, err := w.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {contentType},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return fmt.Errorf("encode e-mail: %w", err)
	}
	return writeQuotedPrintable(part, text)
}

// writeRelated adds a multipart/related part to w: the HTML, then each image.
func writeRelated(w *multipart.Writer, html string, images []Image) error {
	var body bytes.Buffer
	rel := multipart.NewWriter(&body)
	if err := writeTextPart(rel, "text/html; charset=utf-8", html); err != nil {
		return err
	}
	for _, img := range images {
		part, err := rel.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {img.ContentType},
			"Content-Transfer-Encoding": {"base64"},
			"Content-ID":                {"<" + img.ContentID + ">"},
			"Content-Disposition":       {`inline; filename="` + img.Filename + `"`},
		})
		if err != nil {
			return fmt.Errorf("encode e-mail: %w", err)
		}
		if err := writeBase64(part, img.Data); err != nil {
			return err
		}
	}
	if err := rel.Close(); err != nil {
		return fmt.Errorf("encode e-mail: %w", err)
	}

	part, err := w.CreatePart(textproto.MIMEHeader{
		"Content-Type": {`multipart/related; type="text/html"; boundary=` + rel.Boundary()},
	})
	if err != nil {
		return fmt.Errorf("encode e-mail: %w", err)
	}
	if _, err := part.Write(body.Bytes()); err != nil {
		return fmt.Errorf("encode e-mail: %w", err)
	}
	return nil
}

// writeQuotedPrintable writes text with CRLF line ends, quoted-printable encoded.
func writeQuotedPrintable(w io.Writer, text string) error {
	qp := quotedprintable.NewWriter(w)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if _, err := qp.Write([]byte(strings.ReplaceAll(text, "\n", "\r\n"))); err != nil {
		return fmt.Errorf("encode e-mail: %w", err)
	}
	if err := qp.Close(); err != nil {
		return fmt.Errorf("encode e-mail: %w", err)
	}
	return nil
}

// writeBase64 writes data in base64, in lines of 76 characters (RFC 2045).
func writeBase64(w io.Writer, data []byte) error {
	encoded := base64.StdEncoding.EncodeToString(data)
	for len(encoded) > 0 {
		n := min(76, len(encoded))
		if _, err := io.WriteString(w, encoded[:n]+"\r\n"); err != nil {
			return fmt.Errorf("encode e-mail: %w", err)
		}
		encoded = encoded[n:]
	}
	return nil
}

// isContentID accepts the simple IDs we use, such as "logo@kidseducareacademy.net".
func isContentID(s string) bool {
	return s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-@") == "" &&
		strings.Count(s, "@") == 1
}

// isContentType accepts "image/png", "image/jpeg"… (no parameters).
func isContentType(s string) bool {
	return strings.HasPrefix(s, "image/") && strings.Trim(s[len("image/"):], "abcdefghijklmnopqrstuvwxyz0123456789.+-") == "" && len(s) > len("image/")
}

// isFilename accepts simple file names such as "logo.png".
func isFilename(s string) bool {
	return s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-") == ""
}

// isBareAddress accepts "name@example.com" only (no display name, no line break).
func isBareAddress(s string) bool {
	addr, err := netmail.ParseAddress(s)
	return err == nil && addr.Address == s
}

// domainOf returns the part after the last "@".
func domainOf(address string) string {
	return address[strings.LastIndex(address, "@")+1:]
}

// randomID returns 16 random bytes in hex, for the Message-ID.
func randomID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf) // crypto/rand never fails on supported systems
	return hex.EncodeToString(buf)
}

// replyCode returns the SMTP reply code of err, or "unknown".
func replyCode(err error) string {
	var protoErr *textproto.Error
	if errors.As(err, &protoErr) {
		return strconv.Itoa(protoErr.Code)
	}
	return "unknown"
}
