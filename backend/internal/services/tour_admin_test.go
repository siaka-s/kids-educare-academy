package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeTourAdminStore struct {
	from, to  time.Time
	deletedID int64
	tours     []models.TourRequest
	total     int
	err       error

	// what the service asked for
	listStatus    models.TourStatus
	limit, offset int
	decidedID     int64
	decidedStatus models.TourStatus
	decidedAt     *time.Time
	decideCalls   int
}

func (f *fakeTourAdminStore) ListTours(_ context.Context, status models.TourStatus, limit, offset int) ([]models.TourRequest, int, error) {
	f.listStatus, f.limit, f.offset = status, limit, offset
	return f.tours, f.total, f.err
}

func (f *fakeTourAdminStore) DecideTour(_ context.Context, id int64, status models.TourStatus, at *time.Time) (*models.TourRequest, error) {
	f.decideCalls++
	f.decidedID, f.decidedStatus, f.decidedAt = id, status, at
	if f.err != nil {
		return nil, f.err
	}
	return &models.TourRequest{ID: id, Status: status, ConfirmedAt: at, CreatedAt: fixedNow}, nil
}

func newTestTourAdmin(store TourAdminStore) *TourAdminService {
	s := NewTourAdminService(store, nil)
	s.now = func() time.Time { return fixedNow } // 2027-01-10 23:30 in Ohio
	return s
}

func TestListToursDefaults(t *testing.T) {
	confirmed := fixedNow.Add(48 * time.Hour)
	store := &fakeTourAdminStore{
		tours: []models.TourRequest{{ID: 1, CreatedAt: fixedNow, ConfirmedAt: &confirmed}},
		total: 7,
	}
	list, err := newTestTourAdmin(store).List(context.Background(), ListInput{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.listStatus != "" || store.limit != DefaultListLimit || store.offset != 0 {
		t.Errorf("asked status %q, limit %d, offset %d; want all, %d, 0",
			store.listStatus, store.limit, store.offset, DefaultListLimit)
	}
	if list.Total != 7 || len(list.Tours) != 1 {
		t.Errorf("list = %+v", list)
	}
	// Timestamps come back in Ohio time.
	got := list.Tours[0]
	if got.CreatedAt.Location() != centerLocation || got.ConfirmedAt.Location() != centerLocation {
		t.Errorf("time zones = %v, %v; want America/New_York", got.CreatedAt.Location(), got.ConfirmedAt.Location())
	}
}

func TestListToursFilters(t *testing.T) {
	store := &fakeTourAdminStore{}
	_, err := newTestTourAdmin(store).List(context.Background(), ListInput{Status: "pending", Limit: "20", Offset: "40"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.listStatus != models.TourPending || store.limit != 20 || store.offset != 40 {
		t.Errorf("asked %q, %d, %d", store.listStatus, store.limit, store.offset)
	}
}

func TestListToursInvalid(t *testing.T) {
	tests := []struct {
		name  string
		in    ListInput
		field string
	}{
		{"unknown status", ListInput{Status: "maybe"}, "status"},
		{"limit zero", ListInput{Limit: "0"}, "limit"},
		{"limit too high", ListInput{Limit: "201"}, "limit"},
		{"limit not a number", ListInput{Limit: "ten"}, "limit"},
		{"negative offset", ListInput{Offset: "-1"}, "offset"},
		{"offset not a number", ListInput{Offset: "1.5"}, "offset"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeTourAdminStore{}
			_, err := newTestTourAdmin(store).List(context.Background(), tt.in)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if _, ok := invalid.Fields[tt.field]; !ok {
				t.Errorf("fields = %v, want %q", invalid.Fields, tt.field)
			}
		})
	}
}

func TestConfirmTour(t *testing.T) {
	store := &fakeTourAdminStore{}
	tour, err := newTestTourAdmin(store).Decide(context.Background(), 12,
		TourDecision{Status: "confirmed", ConfirmedAt: "2027-01-15T10:30"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 10:30 in Ohio in January (EST, UTC-5) is 15:30 UTC.
	want := time.Date(2027, time.January, 15, 15, 30, 0, 0, time.UTC)
	if store.decidedID != 12 || store.decidedStatus != models.TourConfirmed || store.decidedAt == nil || !store.decidedAt.Equal(want) {
		t.Errorf("stored id %d, %q at %v; want 12, confirmed at %v", store.decidedID, store.decidedStatus, store.decidedAt, want)
	}
	if got := tour.ConfirmedAt.Format(time.RFC3339); got != "2027-01-15T10:30:00-05:00" {
		t.Errorf("returned confirmed_at = %s, want Ohio time", got)
	}
}

// In summer Ohio is UTC-4: the same wall-clock time is stored correctly.
func TestConfirmTourSummerTime(t *testing.T) {
	store := &fakeTourAdminStore{}
	_, err := newTestTourAdmin(store).Decide(context.Background(), 1,
		TourDecision{Status: "confirmed", ConfirmedAt: "2027-07-01T09:00"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := time.Date(2027, time.July, 1, 13, 0, 0, 0, time.UTC); !store.decidedAt.Equal(want) {
		t.Errorf("stored %v, want %v", store.decidedAt, want)
	}
}

func TestDeclineTour(t *testing.T) {
	store := &fakeTourAdminStore{}
	if _, err := newTestTourAdmin(store).Decide(context.Background(), 5, TourDecision{Status: " declined "}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.decidedStatus != models.TourDeclined || store.decidedAt != nil {
		t.Errorf("stored %q at %v; want declined with no date", store.decidedStatus, store.decidedAt)
	}
}

func TestDecideTourInvalid(t *testing.T) {
	tests := []struct {
		name  string
		in    TourDecision
		field string
	}{
		{"back to pending", TourDecision{Status: "pending"}, "status"},
		{"empty status", TourDecision{}, "status"},
		{"unknown status", TourDecision{Status: "maybe"}, "status"},
		{"confirm without date", TourDecision{Status: "confirmed"}, "confirmed_at"},
		{"confirm bad format", TourDecision{Status: "confirmed", ConfirmedAt: "15/01/2027 10:30"}, "confirmed_at"},
		{"confirm with seconds and zone", TourDecision{Status: "confirmed", ConfirmedAt: "2027-01-15T10:30:00Z"}, "confirmed_at"},
		// now is 2027-01-10 23:30 in Ohio
		{"confirm in the past", TourDecision{Status: "confirmed", ConfirmedAt: "2027-01-10T23:00"}, "confirmed_at"},
		{"confirm more than a year ahead", TourDecision{Status: "confirmed", ConfirmedAt: "2028-01-11T09:00"}, "confirmed_at"},
		{"decline with a date", TourDecision{Status: "declined", ConfirmedAt: "2027-01-15T10:30"}, "confirmed_at"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeTourAdminStore{}
			_, err := newTestTourAdmin(store).Decide(context.Background(), 1, tt.in)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if _, ok := invalid.Fields[tt.field]; !ok {
				t.Errorf("fields = %v, want %q", invalid.Fields, tt.field)
			}
			if store.decideCalls != 0 {
				t.Error("an invalid decision reached the database")
			}
		})
	}
}

func TestDecideTourJustAfterNow(t *testing.T) {
	// 23:31 the same evening is in the future: accepted.
	_, err := newTestTourAdmin(&fakeTourAdminStore{}).Decide(context.Background(), 1,
		TourDecision{Status: "confirmed", ConfirmedAt: "2027-01-10T23:31"})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestDecideTourNotFound(t *testing.T) {
	store := &fakeTourAdminStore{err: models.ErrNotFound}
	_, err := newTestTourAdmin(store).Decide(context.Background(), 99, TourDecision{Status: "declined"})
	if !errors.Is(err, models.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

// ---------- e-mail to the parent ----------

// The parent is e-mailed only for a confirmation that was saved.
func TestDecideTourNotifiesOnlySavedConfirmations(t *testing.T) {
	tests := []struct {
		name     string
		storeErr error
		in       TourDecision
		want     int // e-mails
	}{
		{"confirmed", nil, TourDecision{Status: "confirmed", ConfirmedAt: "2027-01-15T10:30"}, 1},
		{"declined", nil, TourDecision{Status: "declined"}, 0},
		{"invalid", nil, TourDecision{Status: "confirmed", ConfirmedAt: "yesterday"}, 0},
		{"not found", models.ErrNotFound, TourDecision{Status: "confirmed", ConfirmedAt: "2027-01-15T10:30"}, 0},
		{"database error", errors.New("db down"), TourDecision{Status: "confirmed", ConfirmedAt: "2027-01-15T10:30"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notify := &fakeNotifier{}
			s := NewTourAdminService(&fakeTourAdminStore{err: tt.storeErr}, notify)
			s.now = func() time.Time { return fixedNow }
			_, _ = s.Decide(context.Background(), 12, tt.in)
			if len(notify.confirmed) != tt.want {
				t.Fatalf("parent e-mails = %d, want %d", len(notify.confirmed), tt.want)
			}
			if tt.want == 1 {
				got := notify.confirmed[0]
				if got.ID != 12 || got.ConfirmedAt == nil || got.ConfirmedAt.Format(time.RFC3339) != "2027-01-15T10:30:00-05:00" {
					t.Errorf("notified tour %d at %v, want 12 at 10:30 Ohio time", got.ID, got.ConfirmedAt)
				}
			}
		})
	}
}
