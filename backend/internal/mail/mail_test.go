package mail

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConsoleSenderPrintsTheEmail(t *testing.T) {
	var out strings.Builder
	s := NewConsoleSender(&out, "no-reply@kidseducareacademy.com")
	s.now = func() time.Time { return time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC) }

	err := s.Send(context.Background(), Message{
		To:      []string{"owner1@example.com", "owner2@example.com"},
		ReplyTo: "jane@example.com",
		Subject: "New tour request",
		Text:    "Jane Doe would like to visit.",
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"printed, not sent",
		"From:     no-reply@kidseducareacademy.com",
		"To:       owner1@example.com, owner2@example.com",
		"Reply-To: jane@example.com",
		"Subject:  New tour request",
		"Jane Doe would like to visit.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output is missing %q:\n%s", want, got)
		}
	}
}

func TestConsoleSenderNoReplyToLine(t *testing.T) {
	var out strings.Builder
	_ = NewConsoleSender(&out, "a@b.com").Send(context.Background(), Message{To: []string{"x@y.com"}, Subject: "s", Text: "t"})
	if strings.Contains(out.String(), "Reply-To") {
		t.Error("Reply-To line printed although empty")
	}
}

func TestConsoleSenderRequiresRecipient(t *testing.T) {
	var out strings.Builder
	if err := NewConsoleSender(&out, "a@b.com").Send(context.Background(), Message{Subject: "s"}); err == nil {
		t.Fatal("want an error without recipient")
	}
	if out.Len() != 0 {
		t.Error("something was printed for an invalid message")
	}
}

func TestConsoleSenderNeverInterleaves(t *testing.T) {
	var out syncBuilder
	s := NewConsoleSender(&out, "a@b.com")

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = s.Send(context.Background(), Message{To: []string{"x@y.com"}, Subject: "s", Text: "BODY"})
		}()
	}
	wg.Wait()

	// Each e-mail is written in one piece: every header is followed by its own body.
	if n := strings.Count(out.String(), "Subject:  s\n"+strings.Repeat("-", 64)+"\nBODY\n"); n != 20 {
		t.Errorf("found %d intact e-mails, want 20", n)
	}
}

// syncBuilder is a strings.Builder safe for concurrent writes.
type syncBuilder struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuilder) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuilder) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func TestSingleLine(t *testing.T) {
	tests := map[string]string{
		"Hello":                    "Hello",
		"Jane\nBcc: x@y.com":       "Jane Bcc: x@y.com",
		"a\r\nb":                   "a b",
		"\nleading and trailing\n": "leading and trailing",
		"":                         "",
	}
	for in, want := range tests {
		if got := SingleLine(in); got != want {
			t.Errorf("SingleLine(%q) = %q, want %q", in, got, want)
		}
	}
}
