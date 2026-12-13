package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeTourStore struct {
	saved *models.TourRequest
	err   error
}

func (f *fakeTourStore) CreateTour(_ context.Context, t *models.TourRequest) error {
	if f.err != nil {
		return f.err
	}
	t.ID = 1
	f.saved = t
	return nil
}

// fixedNow is 2027-01-10 at 23:30 in Ohio (already 2027-01-11 in UTC).
var fixedNow = time.Date(2027, time.January, 11, 4, 30, 0, 0, time.UTC)

func newTestTourService(store TourStore) *TourService {
	s := NewTourService(store, nil)
	s.now = func() time.Time { return fixedNow }
	return s
}

func validTourInput() TourInput {
	return TourInput{
		ParentName:    "  Jane Doe ",
		Email:         "jane@example.com",
		Phone:         "(614) 779-7283",
		PreferredDate: "2027-01-15",
		Message:       "We will come with our two kids.",
	}
}

func TestTourCreateValid(t *testing.T) {
	store := &fakeTourStore{}
	tour, err := newTestTourService(store).Create(context.Background(), validTourInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.saved == nil {
		t.Fatal("tour was not saved")
	}
	if tour.ParentName != "Jane Doe" {
		t.Errorf("ParentName = %q, want spaces trimmed", tour.ParentName)
	}
	if tour.Status != models.TourPending {
		t.Errorf("Status = %q, want pending (never confirmed automatically)", tour.Status)
	}
	if tour.PreferredTime != models.TimeNoPreference {
		t.Errorf("PreferredTime = %q, want no_preference by default", tour.PreferredTime)
	}
	if tour.ConfirmedAt != nil {
		t.Error("ConfirmedAt must stay empty")
	}
}

func TestTourCreateEmptyMessageIsNull(t *testing.T) {
	in := validTourInput()
	in.Message = "   "
	tour, err := newTestTourService(&fakeTourStore{}).Create(context.Background(), in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tour.Message != nil {
		t.Errorf("Message = %q, want nil", *tour.Message)
	}
}

func TestTourCreateInvalid(t *testing.T) {
	tests := []struct {
		name   string
		change func(*TourInput)
		field  string
	}{
		{"missing name", func(in *TourInput) { in.ParentName = " " }, "parent_name"},
		{"name too short", func(in *TourInput) { in.ParentName = "J" }, "parent_name"},
		{"name too long", func(in *TourInput) { in.ParentName = strings.Repeat("a", 101) }, "parent_name"},
		{"missing email", func(in *TourInput) { in.Email = "" }, "email"},
		{"invalid email", func(in *TourInput) { in.Email = "jane@" }, "email"},
		{"email without domain dot", func(in *TourInput) { in.Email = "jane@localhost" }, "email"},
		{"email with display name", func(in *TourInput) { in.Email = "Jane <jane@example.com>" }, "email"},
		{"missing phone", func(in *TourInput) { in.Phone = "" }, "phone"},
		{"phone too short", func(in *TourInput) { in.Phone = "779-7283" }, "phone"},
		{"phone with letters", func(in *TourInput) { in.Phone = "614-CALL-NOW" }, "phone"},
		{"missing date", func(in *TourInput) { in.PreferredDate = "" }, "preferred_date"},
		{"bad date format", func(in *TourInput) { in.PreferredDate = "01/15/2027" }, "preferred_date"},
		{"date in the past", func(in *TourInput) { in.PreferredDate = "2027-01-09" }, "preferred_date"},
		{"date over a year ahead", func(in *TourInput) { in.PreferredDate = "2028-01-11" }, "preferred_date"},
		{"unknown time", func(in *TourInput) { in.PreferredTime = "evening" }, "preferred_time"},
		{"message too long", func(in *TourInput) { in.Message = strings.Repeat("a", 1001) }, "message"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeTourStore{}
			in := validTourInput()
			tt.change(&in)

			_, err := newTestTourService(store).Create(context.Background(), in)

			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if _, ok := invalid.Fields[tt.field]; !ok {
				t.Errorf("fields = %v, want an error on %q", invalid.Fields, tt.field)
			}
			if store.saved != nil {
				t.Error("an invalid tour was saved")
			}
		})
	}
}

func TestTourCreateDateBoundaries(t *testing.T) {
	// In Ohio it is still 2027-01-10, even though UTC is already on the 11th.
	for _, date := range []string{"2027-01-10", "2028-01-10"} {
		in := validTourInput()
		in.PreferredDate = date
		if _, err := newTestTourService(&fakeTourStore{}).Create(context.Background(), in); err != nil {
			t.Errorf("date %s: unexpected error %v", date, err)
		}
	}
}

func TestTourCreateStoreError(t *testing.T) {
	store := &fakeTourStore{err: errors.New("database down")}
	_, err := newTestTourService(store).Create(context.Background(), validTourInput())
	var invalid *ValidationError
	if err == nil || errors.As(err, &invalid) {
		t.Fatalf("error = %v, want a non-validation error", err)
	}
}
