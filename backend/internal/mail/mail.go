// Package mail sends the e-mails of the API.
//
// Every sender implements Sender. In development, ConsoleSender prints
// e-mails in the terminal instead of sending them. A real provider will be
// added as another Sender, without changing the rest of the code.
package mail

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// Message is a plain-text e-mail.
type Message struct {
	To      []string
	ReplyTo string // optional: where a reply goes (e.g. the parent's address)
	Subject string
	Text    string
}

// Sender sends e-mails.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// ConsoleSender prints e-mails instead of sending them (development only:
// the output contains personal data, which must never reach server logs).
type ConsoleSender struct {
	mu   sync.Mutex // one e-mail printed at a time, never interleaved
	out  io.Writer
	from string
	now  func() time.Time
}

// NewConsoleSender prints e-mails sent "from" the given address to out.
func NewConsoleSender(out io.Writer, from string) *ConsoleSender {
	return &ConsoleSender{out: out, from: from, now: time.Now}
}

// SingleLine removes line breaks, so a value can never add a header line
// to an e-mail (header injection). Senders apply it to every header.
func SingleLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == '\r' || r == '\n' }), " ")
}

// Send prints msg.
func (s *ConsoleSender) Send(_ context.Context, msg Message) error {
	// The error never quotes the subject: it may contain personal data.
	if len(msg.To) == 0 {
		return fmt.Errorf("send e-mail: no recipient")
	}
	msg.Subject = SingleLine(msg.Subject)
	msg.ReplyTo = SingleLine(msg.ReplyTo)

	var b strings.Builder
	line := strings.Repeat("=", 64)
	fmt.Fprintf(&b, "\n%s\n  E-MAIL (development: printed, not sent)\n%s\n", line, line)
	fmt.Fprintf(&b, "Date:     %s\n", s.now().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "From:     %s\n", s.from)
	fmt.Fprintf(&b, "To:       %s\n", strings.Join(msg.To, ", "))
	if msg.ReplyTo != "" {
		fmt.Fprintf(&b, "Reply-To: %s\n", msg.ReplyTo)
	}
	fmt.Fprintf(&b, "Subject:  %s\n%s\n%s\n%s\n", msg.Subject, strings.Repeat("-", 64), msg.Text, line)

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := io.WriteString(s.out, b.String()); err != nil {
		return fmt.Errorf("print e-mail: %w", err)
	}
	return nil
}
