package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/mail"
	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// Notifier is told about every new request, and about tours the owner
// confirms. *Notifications implements it; tests use a fake. A nil Notifier
// sends nothing.
type Notifier interface {
	TourCreated(ctx context.Context, t *models.TourRequest)
	TourConfirmed(ctx context.Context, t *models.TourRequest)
	EnrollmentCreated(ctx context.Context, e *models.EnrollmentInquiry)
	ContactCreated(ctx context.Context, m *models.ContactMessage)
	ReviewCreated(ctx context.Context, r *models.Review)
}

// sendTimeout bounds each e-mail, so a slow provider cannot hold a request.
const sendTimeout = 10 * time.Second

// Notifications sends the e-mails that follow each new request:
// a notification to the owner and, when there is an address, a
// confirmation to the parent.
//
// An e-mail that fails is logged but never fails the request: the request
// is already saved and the owner will see it in the admin area.
type Notifications struct {
	sender mail.Sender
	owners []string // the owner's addresses
}

// NewNotifications sends through sender; owners receive every notification.
func NewNotifications(sender mail.Sender, owners []string) *Notifications {
	return &Notifications{sender: sender, owners: owners}
}

// TourCreated notifies the owner and confirms to the parent.
func (n *Notifications) TourCreated(ctx context.Context, t *models.TourRequest) {
	n.toOwner(ctx, "tour request", t.ID, t.Email, tourOwnerEmail(t))
	n.toParent(ctx, "tour request", t.ID, t.Email, tourParentEmail(t))
}

// TourConfirmed tells the parent the date and time the owner confirmed
// (also sent again when she changes the time).
func (n *Notifications) TourConfirmed(ctx context.Context, t *models.TourRequest) {
	e, ok := tourConfirmedEmail(t)
	if !ok {
		slog.Error("e-mail not sent", "email", "tour confirmed", "id", t.ID, "error", "no confirmed date")
		return
	}
	n.send(ctx, "tour confirmed", t.ID, mail.Message{
		To: []string{t.Email}, ReplyTo: n.owners[0], Subject: e.Subject, Text: e.Text,
	})
}

// EnrollmentCreated notifies the owner and confirms to the parent.
func (n *Notifications) EnrollmentCreated(ctx context.Context, e *models.EnrollmentInquiry) {
	n.toOwner(ctx, "enrollment inquiry", e.ID, e.Email, enrollmentOwnerEmail(e))
	n.toParent(ctx, "enrollment inquiry", e.ID, e.Email, enrollmentParentEmail(e))
}

// ContactCreated notifies the owner and confirms to the sender.
func (n *Notifications) ContactCreated(ctx context.Context, m *models.ContactMessage) {
	n.toOwner(ctx, "contact message", m.ID, m.Email, contactOwnerEmail(m))
	n.toParent(ctx, "contact message", m.ID, m.Email, contactSenderEmail(m))
}

// ReviewCreated notifies the owner. A review has no e-mail address.
func (n *Notifications) ReviewCreated(ctx context.Context, r *models.Review) {
	n.toOwner(ctx, "review", r.ID, "", reviewOwnerEmail(r))
}

// toOwner sends to the owner; "Reply" goes to the parent.
func (n *Notifications) toOwner(ctx context.Context, what string, id int64, parentEmail string, e email) {
	n.send(ctx, what+" owner notification", id, mail.Message{
		To: n.owners, ReplyTo: parentEmail, Subject: e.Subject, Text: e.Text,
	})
}

// toParent sends to the parent; "Reply" goes to the owner, since the
// sender address (no-reply) receives nothing.
func (n *Notifications) toParent(ctx context.Context, what string, id int64, parentEmail string, e email) {
	n.send(ctx, what+" confirmation", id, mail.Message{
		To: []string{parentEmail}, ReplyTo: n.owners[0], Subject: e.Subject, Text: e.Text,
	})
}

func (n *Notifications) send(ctx context.Context, kind string, id int64, msg mail.Message) {
	// Detached from the HTTP request: the e-mail must leave even if the
	// visitor closes the page; the timeout still bounds it.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
	defer cancel()

	// Only the kind and the ID are logged, never addresses or content.
	if err := n.sender.Send(ctx, msg); err != nil {
		slog.Error("e-mail not sent", "email", kind, "id", id, "error", err)
		return
	}
	slog.Info("e-mail sent", "email", kind, "id", id)
}
