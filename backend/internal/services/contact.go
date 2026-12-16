package services

import (
	"context"
	"fmt"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// ContactStore saves contact messages. The repository implements it.
type ContactStore interface {
	CreateContact(ctx context.Context, m *models.ContactMessage) error
}

// ContactInput is the contact form. Name, e-mail (for the automatic
// acknowledgment), phone and message are all required.
type ContactInput struct {
	Honeypot
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

// ContactService handles contact messages.
type ContactService struct {
	store  ContactStore
	notify Notifier
}

// NewContactService returns a ContactService saving to store and telling notify.
func NewContactService(store ContactStore, notify Notifier) *ContactService {
	return &ContactService{store: store, notify: notify}
}

// Create validates a contact message and saves it with the status "new".
func (s *ContactService) Create(ctx context.Context, in ContactInput) (*models.ContactMessage, error) {
	v := newValidator()

	name := clean(in.Name)
	email := clean(in.Email)
	phone := clean(in.Phone)
	message := clean(in.Message)

	v.requiredText("name", name, 2, 100, "your name")
	v.singleLine("name", name)
	v.email("email", email)
	v.phone("phone", phone, true)
	v.requiredText("message", message, 2, 2000, "your message")

	if err := v.err(); err != nil {
		return nil, err
	}

	msg := &models.ContactMessage{
		Name:    name,
		Email:   email,
		Phone:   optional(phone),
		Message: message,
		Status:  models.RequestNew,
	}
	if err := s.store.CreateContact(ctx, msg); err != nil {
		return nil, fmt.Errorf("create contact message: %w", err)
	}
	if s.notify != nil {
		s.notify.ContactCreated(ctx, msg)
	}
	return msg, nil
}
