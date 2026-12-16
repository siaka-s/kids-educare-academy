package mail

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

// session is what the fake server received during one connection.
type session struct {
	encrypted bool     // TLS was active when AUTH arrived
	auth      string   // decoded AUTH PLAIN credentials ("" if none)
	from      string   // MAIL FROM address
	rcpts     []string // RCPT TO addresses, in order
	data      string   // message as received (lines joined with \r\n)
}

// fakeSMTP is a minimal SMTP server for tests.
type fakeSMTP struct {
	t          *testing.T
	ln         net.Listener
	tlsConfig  *tls.Config
	roots      *x509.CertPool
	offerTLS   bool   // advertise STARTTLS
	implicit   bool   // TLS from the first byte (port 465 style)
	rejectRcpt string // RCPT address answered with 550
	got        chan session
}

func newFakeSMTP(t *testing.T, offerTLS, implicit bool) *fakeSMTP {
	t.Helper()
	cert, roots := selfSignedCert(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeSMTP{
		t: t, ln: ln, roots: roots, offerTLS: offerTLS, implicit: implicit,
		tlsConfig: &tls.Config{Certificates: []tls.Certificate{cert}},
		got:       make(chan session, 1),
	}
	t.Cleanup(func() { _ = ln.Close() })
	go f.serve()
	return f
}

// sender returns an SMTPSender pointed at the fake server.
func (f *fakeSMTP) sender() *SMTPSender {
	s := NewSMTPSender(SMTPConfig{
		Host: "127.0.0.1", Port: f.ln.Addr().(*net.TCPAddr).Port, Username: "resend", Password: "re_secret",
		From: "no-reply@kidseducareacademy.net", FromName: "Kids Educare Academy",
	})
	s.rootCAs = f.roots
	s.now = func() time.Time { return time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC) }
	return s
}

func (f *fakeSMTP) serve() {
	conn, err := f.ln.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	var s session
	defer func() { f.got <- s }()

	encrypted := false
	if f.implicit {
		conn = tls.Server(conn, f.tlsConfig)
		encrypted = true
	}
	tp := textproto.NewConn(conn)
	_ = tp.PrintfLine("220 fake ESMTP")
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return
		}
		verb := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch {
		case verb == "EHLO":
			_ = tp.PrintfLine("250-fake")
			if f.offerTLS && !encrypted {
				_ = tp.PrintfLine("250-STARTTLS")
			}
			// AUTH is offered even without TLS: the sender must refuse by itself.
			_ = tp.PrintfLine("250 AUTH PLAIN")
		case verb == "STARTTLS":
			_ = tp.PrintfLine("220 go ahead")
			tlsConn := tls.Server(conn, f.tlsConfig)
			if err := tlsConn.Handshake(); err != nil {
				return
			}
			conn, tp, encrypted = tlsConn, textproto.NewConn(tlsConn), true
		case verb == "AUTH":
			parts := strings.Fields(line)
			raw, _ := base64.StdEncoding.DecodeString(parts[len(parts)-1])
			s.auth, s.encrypted = string(raw), encrypted
			_ = tp.PrintfLine("235 ok")
		case strings.HasPrefix(strings.ToUpper(line), "MAIL FROM:"):
			s.from = between(line, "<", ">")
			_ = tp.PrintfLine("250 ok")
		case strings.HasPrefix(strings.ToUpper(line), "RCPT TO:"):
			address := between(line, "<", ">")
			if address == f.rejectRcpt {
				_ = tp.PrintfLine("550 5.1.1 <%s> no such user", address)
				continue
			}
			s.rcpts = append(s.rcpts, address)
			_ = tp.PrintfLine("250 ok")
		case verb == "DATA":
			_ = tp.PrintfLine("354 go")
			lines, err := tp.ReadDotLines()
			if err != nil {
				return
			}
			s.data = strings.Join(lines, "\r\n")
			_ = tp.PrintfLine("250 queued")
		case verb == "QUIT":
			_ = tp.PrintfLine("221 bye")
			return
		default:
			_ = tp.PrintfLine("502 unknown")
		}
	}
}

func between(s, open, close string) string {
	start := strings.Index(s, open)
	end := strings.Index(s, close)
	if start < 0 || end < start {
		return ""
	}
	return s[start+1 : end]
}

// selfSignedCert makes a certificate for 127.0.0.1 and a pool that trusts it.
func selfSignedCert(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, roots
}

var testMessage = Message{
	To:      []string{"owner1@example.com", "owner2@example.com"},
	ReplyTo: "jane@example.com",
	Subject: "New tour request from Zoé",
	Text:    "Jane would like to visit.\nShe prefers mornings.",
}

func TestSMTPSenderStartTLS(t *testing.T) {
	f := newFakeSMTP(t, true, false)
	if err := f.sender().Send(context.Background(), testMessage); err != nil {
		t.Fatalf("Send: %v", err)
	}
	s := <-f.got

	if !s.encrypted {
		t.Error("the password was sent before TLS was active")
	}
	if s.auth != "\x00resend\x00re_secret" {
		t.Errorf("auth = %q", s.auth)
	}
	if s.from != "no-reply@kidseducareacademy.net" {
		t.Errorf("MAIL FROM = %q", s.from)
	}
	if strings.Join(s.rcpts, ",") != "owner1@example.com,owner2@example.com" {
		t.Errorf("RCPT = %v", s.rcpts)
	}

	// The received message parses and reads back as sent.
	msg, err := netmail.ReadMessage(strings.NewReader(s.data))
	if err != nil {
		t.Fatalf("parse message: %v", err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || subject != testMessage.Subject {
		t.Errorf("Subject = %q (%v)", subject, err)
	}
	for header, want := range map[string]string{
		"From":                      `"Kids Educare Academy" <no-reply@kidseducareacademy.net>`,
		"To":                        "<owner1@example.com>, <owner2@example.com>",
		"Reply-To":                  "<jane@example.com>",
		"Date":                      "Sun, 10 Jan 2027 09:00:00 +0000",
		"Content-Type":              "text/plain; charset=utf-8",
		"Content-Transfer-Encoding": "quoted-printable",
	} {
		if got := msg.Header.Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	if id := msg.Header.Get("Message-ID"); !strings.HasSuffix(id, "@kidseducareacademy.net>") {
		t.Errorf("Message-ID = %q", id)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.ReplaceAll(string(body), "\r\n", "\n"); got != testMessage.Text {
		t.Errorf("body = %q", got)
	}
}

func TestSMTPSenderImplicitTLS(t *testing.T) {
	f := newFakeSMTP(t, false, true)
	s := f.sender()
	// Port 465 selects implicit TLS; the connection still goes to the fake server.
	s.dialAddr = f.ln.Addr().String()
	s.cfg.Port = ImplicitTLSPort

	if err := s.Send(context.Background(), testMessage); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got := <-f.got; !got.encrypted || got.auth == "" {
		t.Errorf("encrypted = %v, auth = %q", got.encrypted, got.auth)
	}
}

func TestSMTPSenderRefusesUnencryptedServer(t *testing.T) {
	f := newFakeSMTP(t, false, false)
	err := f.sender().Send(context.Background(), testMessage)
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("err = %v, want a STARTTLS refusal", err)
	}
	if s := <-f.got; s.auth != "" || s.from != "" {
		t.Errorf("credentials or message sent without TLS: auth=%q from=%q", s.auth, s.from)
	}
}

func TestSMTPSenderRejectedRecipientHidesAddress(t *testing.T) {
	f := newFakeSMTP(t, true, false)
	f.rejectRcpt = "owner2@example.com"
	err := f.sender().Send(context.Background(), testMessage)
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "@") {
		t.Errorf("error quotes an address (it goes to the logs): %v", err)
	}
	if !strings.Contains(err.Error(), "recipient 2 of 2") || !strings.Contains(err.Error(), "550") {
		t.Errorf("err = %v", err)
	}
	<-f.got
}

func TestSMTPSenderTimeout(t *testing.T) {
	// A server that accepts the connection but never answers.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			time.Sleep(2 * time.Second)
		}
	}()

	s := NewSMTPSender(SMTPConfig{
		Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port,
		Username: "u", Password: "p", From: "no-reply@kidseducareacademy.net",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := s.Send(ctx, testMessage); err == nil {
		t.Fatal("expected a timeout error")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Send took %v, want it to stop at the deadline", elapsed)
	}
}

func TestSMTPBuildRejectsBadInput(t *testing.T) {
	s := NewSMTPSender(SMTPConfig{From: "no-reply@kidseducareacademy.net"})
	tests := []struct {
		name string
		msg  Message
		want string
	}{
		{"no recipient", Message{Subject: "Hi"}, "no recipient"},
		{"invalid recipient", Message{To: []string{"ok@example.com", "a@b.com\r\nBcc: x@y.com"}}, "recipient 2 of 2"},
		{"display name as recipient", Message{To: []string{"Jane <jane@example.com>"}}, "recipient 1 of 1"},
		{"invalid reply-to", Message{To: []string{"ok@example.com"}, ReplyTo: "nope"}, "reply-to"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.build(tt.msg)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "@") {
				t.Errorf("error quotes an address: %v", err)
			}
		})
	}
}

func TestSMTPBuildNoHeaderInjection(t *testing.T) {
	s := NewSMTPSender(SMTPConfig{From: "no-reply@kidseducareacademy.net", FromName: "Kids\r\nBcc: x@y.com"})
	data, err := s.build(Message{
		To:      []string{"owner@example.com"},
		Subject: "Hello\r\nBcc: spy@example.com",
		Text:    "Line one\n.\nLine three",
	})
	if err != nil {
		t.Fatal(err)
	}
	headers, _, _ := bytes.Cut(data, []byte("\r\n\r\n"))
	for _, line := range strings.Split(string(headers), "\r\n") {
		if strings.HasPrefix(strings.ToLower(line), "bcc:") {
			t.Errorf("injected header line: %q", line)
		}
	}
}

// readPart decodes a MIME part's body according to its transfer encoding.
func readPart(t *testing.T, p *multipart.Part) []byte {
	t.Helper()
	var r io.Reader = p
	switch p.Header.Get("Content-Transfer-Encoding") {
	case "base64":
		r = base64.NewDecoder(base64.StdEncoding, p)
	case "quoted-printable":
		// multipart.Reader already decodes quoted-printable and drops the header.
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// An HTML e-mail reads back, as a mail app would, as: text version, then
// a multipart/related holding the HTML and the logo.
func TestSMTPBuildHTMLWithImage(t *testing.T) {
	s := NewSMTPSender(SMTPConfig{From: "no-reply@kidseducareacademy.net"})
	logo := []byte("\x89PNG fake image bytes, long enough to need several base64 lines ................")
	data, err := s.build(Message{
		To:      []string{"parent@example.com"},
		Subject: "We received your request",
		Text:    "Hi Jane,\nThank you!",
		HTML:    `<p>Hi Jane, café</p><img src="cid:logo@kidseducareacademy.net">`,
		Images:  []Image{{ContentID: "logo@kidseducareacademy.net", ContentType: "image/png", Filename: "logo.png", Data: logo}},
	})
	if err != nil {
		t.Fatal(err)
	}

	msg, err := netmail.ReadMessage(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("Content-Type = %q, want multipart/alternative", msg.Header.Get("Content-Type"))
	}
	alt := multipart.NewReader(msg.Body, params["boundary"])

	text, err := alt.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	if got := string(readPart(t, text)); got != "Hi Jane,\r\nThank you!" {
		t.Errorf("text part = %q", got)
	}

	related, err := alt.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	mediaType, params, _ = mime.ParseMediaType(related.Header.Get("Content-Type"))
	if mediaType != "multipart/related" {
		t.Fatalf("second part = %q, want multipart/related", mediaType)
	}
	rel := multipart.NewReader(related, params["boundary"])

	html, err := rel.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	if got := string(readPart(t, html)); !strings.Contains(got, "café") || !strings.Contains(got, "cid:logo@") {
		t.Errorf("HTML part = %q", got)
	}

	img, err := rel.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	if img.Header.Get("Content-ID") != "<logo@kidseducareacademy.net>" || img.Header.Get("Content-Type") != "image/png" {
		t.Errorf("image headers = %v", img.Header)
	}
	if got := readPart(t, img); !bytes.Equal(got, logo) {
		t.Errorf("image bytes differ after decoding")
	}
	if _, err := rel.NextPart(); err != io.EOF {
		t.Errorf("unexpected extra part in multipart/related: %v", err)
	}
	if _, err := alt.NextPart(); err != io.EOF {
		t.Errorf("unexpected extra part in multipart/alternative: %v", err)
	}
}

// Image fields go into MIME headers: anything unusual is refused.
func TestSMTPBuildRejectsBadImage(t *testing.T) {
	s := NewSMTPSender(SMTPConfig{From: "no-reply@kidseducareacademy.net"})
	good := Image{ContentID: "logo@kidseducareacademy.net", ContentType: "image/png", Filename: "logo.png", Data: []byte("x")}
	bad := []Image{
		{ContentID: "logo>\r\nBcc: x@y.com", ContentType: good.ContentType, Filename: good.Filename},
		{ContentID: good.ContentID, ContentType: "text/html", Filename: good.Filename},
		{ContentID: good.ContentID, ContentType: good.ContentType, Filename: `a".png`},
	}
	for i, img := range bad {
		_, err := s.build(Message{To: []string{"a@example.com"}, HTML: "<p>x</p>", Images: []Image{img}})
		if err == nil || !strings.Contains(err.Error(), "invalid embedded image") {
			t.Errorf("bad image %d: err = %v", i, err)
		}
	}
}
