package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// Admin lists: page size by default and at most.
const (
	DefaultListLimit = 50
	MaxListLimit     = 200
)

// confirmedAtLayout is what a browser's date-and-time field sends
// (<input type="datetime-local">), read in the center's time zone.
const confirmedAtLayout = "2006-01-02T15:04"

// TourAdminStore reads and updates tour requests for the admin area.
// The repository implements it.
type TourAdminStore interface {
	ListTours(ctx context.Context, status models.TourStatus, limit, offset int) ([]models.TourRequest, int, error)
	DecideTour(ctx context.Context, id int64, status models.TourStatus, confirmedAt *time.Time) (*models.TourRequest, error)
	DeleteTour(ctx context.Context, id int64) error
	ListToursReceivedBetween(ctx context.Context, from, to time.Time) ([]models.TourRequest, error)
}

// ListInput is the query string of an admin list: ?status=&limit=&offset=.
// Every field is optional.
type ListInput struct {
	Status string
	Limit  string
	Offset string
}

// TourList is one page of tour requests, and how many there are in all.
type TourList struct {
	Tours []models.TourRequest `json:"tours"`
	Total int                  `json:"total"`
}

// TourDecision is the owner's answer to a tour request.
type TourDecision struct {
	Status      string `json:"status"`       // "confirmed" or "declined"
	ConfirmedAt string `json:"confirmed_at"` // "2027-01-15T10:30", Ohio time; only to confirm
}

// TourAdminService lets the owner see and answer tour requests.
type TourAdminService struct {
	store  TourAdminStore
	notify Notifier
	now    func() time.Time
}

// NewTourAdminService returns a TourAdminService using store; notify
// e-mails the parent when a tour is confirmed.
func NewTourAdminService(store TourAdminStore, notify Notifier) *TourAdminService {
	return &TourAdminService{store: store, notify: notify, now: time.Now}
}

// List returns one page of tour requests, newest first.
func (s *TourAdminService) List(ctx context.Context, in ListInput) (*TourList, error) {
	v := newValidator()
	status := models.TourStatus(strings.TrimSpace(in.Status))
	if status != "" && !status.Valid() {
		v.add("status", "Choose pending, confirmed or declined.")
	}
	limit, offset := parsePage(v, in)
	if err := v.err(); err != nil {
		return nil, err
	}

	tours, total, err := s.store.ListTours(ctx, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list tours: %w", err)
	}
	for i := range tours {
		inCenterTime(&tours[i])
	}
	return &TourList{Tours: tours, Total: total}, nil
}

// Decide confirms a tour request with a date and time, or declines it.
// It returns models.ErrNotFound for an unknown ID.
func (s *TourAdminService) Decide(ctx context.Context, id int64, in TourDecision) (*models.TourRequest, error) {
	v := newValidator()
	status := models.TourStatus(strings.TrimSpace(in.Status))
	raw := strings.TrimSpace(in.ConfirmedAt)
	var confirmedAt *time.Time

	switch status {
	case models.TourConfirmed:
		confirmedAt = s.parseConfirmedAt(v, raw)
	case models.TourDeclined:
		if raw != "" {
			v.add("confirmed_at", "A declined tour has no date.")
		}
	default:
		// "pending" is not a decision: a request only leaves that state.
		v.add("status", "Choose confirmed or declined.")
	}
	if err := v.err(); err != nil {
		return nil, err
	}

	tour, err := s.store.DecideTour(ctx, id, status, confirmedAt)
	if errors.Is(err, models.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("decide tour %d: %w", id, err)
	}
	inCenterTime(tour)
	// Only once saved, and only for a confirmation: a declined or
	// cancelled visit is announced by the owner herself.
	if s.notify != nil && tour.Status == models.TourConfirmed {
		s.notify.TourConfirmed(ctx, tour)
	}
	return tour, nil
}

// parseConfirmedAt reads the date and time chosen by the owner, in the
// center's time zone. It must be in the future, and within a year.
func (s *TourAdminService) parseConfirmedAt(v *validator, raw string) *time.Time {
	if raw == "" {
		v.add("confirmed_at", "Choose the date and time of the visit.")
		return nil
	}
	t, err := time.ParseInLocation(confirmedAtLayout, raw, centerLocation)
	if err != nil {
		v.add("confirmed_at", "Use the format YYYY-MM-DDTHH:MM.")
		return nil
	}
	now := s.now()
	if !t.After(now) {
		v.add("confirmed_at", "Choose a date and time in the future.")
		return nil
	}
	if t.After(now.AddDate(1, 0, 0)) {
		v.add("confirmed_at", "Choose a date within the next year.")
		return nil
	}
	return &t
}

// parsePage reads limit and offset, with defaults.
func parsePage(v *validator, in ListInput) (limit, offset int) {
	limit, offset = DefaultListLimit, 0
	if raw := strings.TrimSpace(in.Limit); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > MaxListLimit {
			v.add("limit", fmt.Sprintf("Use a number between 1 and %d.", MaxListLimit))
		}
		limit = n
	}
	if raw := strings.TrimSpace(in.Offset); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			v.add("offset", "Use a number of 0 or more.")
		}
		offset = n
	}
	return limit, offset
}

// inCenterTime expresses the timestamps of a tour in Ohio time, as the
// owner reads them (e.g. 2027-01-15T10:30:00-05:00).
func inCenterTime(t *models.TourRequest) {
	t.CreatedAt = t.CreatedAt.In(centerLocation)
	t.UpdatedAt = t.UpdatedAt.In(centerLocation)
	if t.ConfirmedAt != nil {
		local := t.ConfirmedAt.In(centerLocation)
		t.ConfirmedAt = &local
	}
}
