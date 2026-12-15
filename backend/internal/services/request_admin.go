package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// Enrollment inquiries and contact messages share the same follow-up in
// the admin area: a list, and a status the owner sets to "handled" once
// she has answered (or back to "new" if she clicked by mistake).

// StatusUpdate is the body of PATCH /admin/enrollments/:id and
// /admin/contacts/:id.
type StatusUpdate struct {
	Status string `json:"status"` // "new" or "handled"
}

// listStatus reads the optional ?status= filter of a list.
func listStatus(v *validator, raw string) models.RequestStatus {
	status := models.RequestStatus(strings.TrimSpace(raw))
	if status != "" && !status.Valid() {
		v.add("status", "Choose new or handled.")
	}
	return status
}

// newStatus reads the status the owner sets.
func newStatus(v *validator, in StatusUpdate) models.RequestStatus {
	status := models.RequestStatus(strings.TrimSpace(in.Status))
	if !status.Valid() {
		v.add("status", "Choose new or handled.")
	}
	return status
}

// ---------- enrollment inquiries ----------

// EnrollmentAdminStore reads and updates enrollment inquiries. The
// repository implements it.
type EnrollmentAdminStore interface {
	ListEnrollments(ctx context.Context, status models.RequestStatus, limit, offset int) ([]models.EnrollmentInquiry, int, error)
	SetEnrollmentStatus(ctx context.Context, id int64, status models.RequestStatus) (*models.EnrollmentInquiry, error)
	DeleteEnrollment(ctx context.Context, id int64) error
}

// EnrollmentList is one page of enrollment inquiries, and how many there are in all.
type EnrollmentList struct {
	Enrollments []models.EnrollmentInquiry `json:"enrollments"`
	Total       int                        `json:"total"`
}

// EnrollmentAdminService lets the owner follow up enrollment inquiries.
type EnrollmentAdminService struct {
	store EnrollmentAdminStore
}

// NewEnrollmentAdminService returns an EnrollmentAdminService using store.
func NewEnrollmentAdminService(store EnrollmentAdminStore) *EnrollmentAdminService {
	return &EnrollmentAdminService{store: store}
}

// List returns one page of enrollment inquiries, newest first.
func (s *EnrollmentAdminService) List(ctx context.Context, in ListInput) (*EnrollmentList, error) {
	v := newValidator()
	status := listStatus(v, in.Status)
	limit, offset := parsePage(v, in)
	if err := v.err(); err != nil {
		return nil, err
	}

	items, total, err := s.store.ListEnrollments(ctx, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list enrollment inquiries: %w", err)
	}
	for i := range items {
		items[i].CreatedAt = items[i].CreatedAt.In(centerLocation)
		items[i].UpdatedAt = items[i].UpdatedAt.In(centerLocation)
	}
	return &EnrollmentList{Enrollments: items, Total: total}, nil
}

// SetStatus marks an enrollment inquiry as handled, or new again.
func (s *EnrollmentAdminService) SetStatus(ctx context.Context, id int64, in StatusUpdate) (*models.EnrollmentInquiry, error) {
	v := newValidator()
	status := newStatus(v, in)
	if err := v.err(); err != nil {
		return nil, err
	}

	item, err := s.store.SetEnrollmentStatus(ctx, id, status)
	if errors.Is(err, models.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("update enrollment inquiry %d: %w", id, err)
	}
	item.CreatedAt = item.CreatedAt.In(centerLocation)
	item.UpdatedAt = item.UpdatedAt.In(centerLocation)
	return item, nil
}

// ---------- contact messages ----------

// ContactAdminStore reads and updates contact messages. The repository
// implements it.
type ContactAdminStore interface {
	ListContacts(ctx context.Context, status models.RequestStatus, limit, offset int) ([]models.ContactMessage, int, error)
	SetContactStatus(ctx context.Context, id int64, status models.RequestStatus) (*models.ContactMessage, error)
	DeleteContact(ctx context.Context, id int64) error
}

// ContactList is one page of contact messages, and how many there are in all.
type ContactList struct {
	Contacts []models.ContactMessage `json:"contacts"`
	Total    int                     `json:"total"`
}

// ContactAdminService lets the owner follow up contact messages.
type ContactAdminService struct {
	store ContactAdminStore
}

// NewContactAdminService returns a ContactAdminService using store.
func NewContactAdminService(store ContactAdminStore) *ContactAdminService {
	return &ContactAdminService{store: store}
}

// List returns one page of contact messages, newest first.
func (s *ContactAdminService) List(ctx context.Context, in ListInput) (*ContactList, error) {
	v := newValidator()
	status := listStatus(v, in.Status)
	limit, offset := parsePage(v, in)
	if err := v.err(); err != nil {
		return nil, err
	}

	items, total, err := s.store.ListContacts(ctx, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list contact messages: %w", err)
	}
	for i := range items {
		items[i].CreatedAt = items[i].CreatedAt.In(centerLocation)
		items[i].UpdatedAt = items[i].UpdatedAt.In(centerLocation)
	}
	return &ContactList{Contacts: items, Total: total}, nil
}

// SetStatus marks a contact message as handled, or new again.
func (s *ContactAdminService) SetStatus(ctx context.Context, id int64, in StatusUpdate) (*models.ContactMessage, error) {
	v := newValidator()
	status := newStatus(v, in)
	if err := v.err(); err != nil {
		return nil, err
	}

	item, err := s.store.SetContactStatus(ctx, id, status)
	if errors.Is(err, models.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("update contact message %d: %w", id, err)
	}
	item.CreatedAt = item.CreatedAt.In(centerLocation)
	item.UpdatedAt = item.UpdatedAt.In(centerLocation)
	return item, nil
}

// ---------- deletion ----------

// deleteRequest deletes one request for good. models.ErrNotFound passes
// through unchanged, so the handler can answer 404.
func deleteRequest(ctx context.Context, what string, id int64, del func(context.Context, int64) error) error {
	err := del(ctx, id)
	if err == nil || errors.Is(err, models.ErrNotFound) {
		return err
	}
	return fmt.Errorf("delete %s %d: %w", what, id, err)
}

// Delete removes a tour request for good. Nothing is ever deleted
// automatically: only the owner does it, from the admin area.
func (s *TourAdminService) Delete(ctx context.Context, id int64) error {
	return deleteRequest(ctx, "tour request", id, s.store.DeleteTour)
}

// Delete removes an enrollment inquiry for good.
func (s *EnrollmentAdminService) Delete(ctx context.Context, id int64) error {
	return deleteRequest(ctx, "enrollment inquiry", id, s.store.DeleteEnrollment)
}

// Delete removes a contact message for good.
func (s *ContactAdminService) Delete(ctx context.Context, id int64) error {
	return deleteRequest(ctx, "contact message", id, s.store.DeleteContact)
}
