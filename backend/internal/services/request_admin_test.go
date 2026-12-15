package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeEnrollmentAdminStore struct {
	deletedID int64
	err       error
	// what the service asked for
	listStatus    models.RequestStatus
	limit, offset int
	setID         int64
	setStatus     models.RequestStatus
	setCalls      int
}

func (f *fakeEnrollmentAdminStore) ListEnrollments(_ context.Context, status models.RequestStatus, limit, offset int) ([]models.EnrollmentInquiry, int, error) {
	f.listStatus, f.limit, f.offset = status, limit, offset
	return []models.EnrollmentInquiry{{ID: 1, CreatedAt: fixedNow, UpdatedAt: fixedNow}}, 3, f.err
}

func (f *fakeEnrollmentAdminStore) SetEnrollmentStatus(_ context.Context, id int64, status models.RequestStatus) (*models.EnrollmentInquiry, error) {
	f.setCalls++
	f.setID, f.setStatus = id, status
	if f.err != nil {
		return nil, f.err
	}
	return &models.EnrollmentInquiry{ID: id, Status: status, CreatedAt: fixedNow, UpdatedAt: fixedNow}, nil
}

type fakeContactAdminStore struct {
	deletedID  int64
	err        error
	listStatus models.RequestStatus
	setStatus  models.RequestStatus
	setCalls   int
}

func (f *fakeContactAdminStore) ListContacts(_ context.Context, status models.RequestStatus, _, _ int) ([]models.ContactMessage, int, error) {
	f.listStatus = status
	return []models.ContactMessage{{ID: 1, CreatedAt: fixedNow, UpdatedAt: fixedNow}}, 1, f.err
}

func (f *fakeContactAdminStore) SetContactStatus(_ context.Context, id int64, status models.RequestStatus) (*models.ContactMessage, error) {
	f.setCalls++
	f.setStatus = status
	if f.err != nil {
		return nil, f.err
	}
	return &models.ContactMessage{ID: id, Status: status, CreatedAt: fixedNow, UpdatedAt: fixedNow}, nil
}

func TestListEnrollments(t *testing.T) {
	store := &fakeEnrollmentAdminStore{}
	list, err := NewEnrollmentAdminService(store).List(context.Background(),
		ListInput{Status: " handled ", Limit: "10", Offset: "20"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.listStatus != models.RequestHandled || store.limit != 10 || store.offset != 20 {
		t.Errorf("asked %q, %d, %d; want handled, 10, 20", store.listStatus, store.limit, store.offset)
	}
	if list.Total != 3 || len(list.Enrollments) != 1 {
		t.Errorf("list = %+v", list)
	}
	// Ohio time, as the owner reads it.
	if got := list.Enrollments[0].CreatedAt.Location().String(); got != "America/New_York" {
		t.Errorf("created_at in %s, want America/New_York", got)
	}
}

func TestListRequestsInvalid(t *testing.T) {
	tests := []struct {
		name  string
		in    ListInput
		field string
	}{
		{"unknown status", ListInput{Status: "pending"}, "status"},
		{"limit too high", ListInput{Limit: "1000"}, "limit"},
		{"negative offset", ListInput{Offset: "-1"}, "offset"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for what, list := range map[string]func() error{
				"enrollments": func() error {
					_, err := NewEnrollmentAdminService(&fakeEnrollmentAdminStore{}).List(context.Background(), tt.in)
					return err
				},
				"contacts": func() error {
					_, err := NewContactAdminService(&fakeContactAdminStore{}).List(context.Background(), tt.in)
					return err
				},
			} {
				var invalid *ValidationError
				if err := list(); !errors.As(err, &invalid) || invalid.Fields[tt.field] == "" {
					t.Errorf("%s: error = %v, want a ValidationError on %q", what, err, tt.field)
				}
			}
		})
	}
}

func TestSetRequestStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		want    models.RequestStatus
		invalid bool
	}{
		{"handled", "handled", models.RequestHandled, false},
		{"back to new", " new ", models.RequestNew, false},
		{"empty", "", "", true},
		{"tour status", "confirmed", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enrollments := &fakeEnrollmentAdminStore{}
			e, err := NewEnrollmentAdminService(enrollments).SetStatus(context.Background(), 7, StatusUpdate{Status: tt.status})
			contacts := &fakeContactAdminStore{}
			m, err2 := NewContactAdminService(contacts).SetStatus(context.Background(), 7, StatusUpdate{Status: tt.status})

			if tt.invalid {
				var invalid *ValidationError
				if !errors.As(err, &invalid) || !errors.As(err2, &invalid) {
					t.Fatalf("errors = %v, %v; want ValidationErrors", err, err2)
				}
				if enrollments.setCalls != 0 || contacts.setCalls != 0 {
					t.Error("an invalid status reached the database")
				}
				return
			}
			if err != nil || err2 != nil {
				t.Fatalf("unexpected errors: %v, %v", err, err2)
			}
			if enrollments.setID != 7 || enrollments.setStatus != tt.want || contacts.setStatus != tt.want {
				t.Errorf("stored %d %q / %q; want 7 %q", enrollments.setID, enrollments.setStatus, contacts.setStatus, tt.want)
			}
			if e.CreatedAt.Location().String() != "America/New_York" || m.UpdatedAt.Location().String() != "America/New_York" {
				t.Error("answer not in Ohio time")
			}
		})
	}
}

func TestSetRequestStatusErrors(t *testing.T) {
	ctx := context.Background()
	handled := StatusUpdate{Status: "handled"}

	if _, err := NewEnrollmentAdminService(&fakeEnrollmentAdminStore{err: models.ErrNotFound}).SetStatus(ctx, 9, handled); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("enrollment not found: error = %v", err)
	}
	if _, err := NewContactAdminService(&fakeContactAdminStore{err: models.ErrNotFound}).SetStatus(ctx, 9, handled); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("contact not found: error = %v", err)
	}
	dbDown := errors.New("db down")
	if _, err := NewContactAdminService(&fakeContactAdminStore{err: dbDown}).SetStatus(ctx, 9, handled); !errors.Is(err, dbDown) {
		t.Errorf("database error not wrapped: %v", err)
	}
}

func (f *fakeTourAdminStore) DeleteTour(_ context.Context, id int64) error {
	f.deletedID = id
	return f.err
}

func (f *fakeEnrollmentAdminStore) DeleteEnrollment(_ context.Context, id int64) error {
	f.deletedID = id
	return f.err
}

func (f *fakeContactAdminStore) DeleteContact(_ context.Context, id int64) error {
	f.deletedID = id
	return f.err
}

func TestDeleteRequests(t *testing.T) {
	ctx := context.Background()
	tours := &fakeTourAdminStore{}
	enrollments := &fakeEnrollmentAdminStore{}
	contacts := &fakeContactAdminStore{}
	if err := NewTourAdminService(tours, nil).Delete(ctx, 3); err != nil || tours.deletedID != 3 {
		t.Errorf("tour: err %v, deleted %d", err, tours.deletedID)
	}
	if err := NewEnrollmentAdminService(enrollments).Delete(ctx, 4); err != nil || enrollments.deletedID != 4 {
		t.Errorf("enrollment: err %v, deleted %d", err, enrollments.deletedID)
	}
	if err := NewContactAdminService(contacts).Delete(ctx, 5); err != nil || contacts.deletedID != 5 {
		t.Errorf("contact: err %v, deleted %d", err, contacts.deletedID)
	}

	// Unknown id: ErrNotFound unchanged (404). Other errors are wrapped.
	if err := NewContactAdminService(&fakeContactAdminStore{err: models.ErrNotFound}).Delete(ctx, 9); err != models.ErrNotFound {
		t.Errorf("not found: error = %v, want ErrNotFound itself", err)
	}
	boom := errors.New("connection lost")
	if err := NewTourAdminService(&fakeTourAdminStore{err: boom}, nil).Delete(ctx, 9); !errors.Is(err, boom) || err == boom {
		t.Errorf("store failure: error = %v, want it wrapped", err)
	}
}

func (f *fakeTourAdminStore) ListToursReceivedBetween(_ context.Context, from, to time.Time) ([]models.TourRequest, error) {
	f.from, f.to = from, to
	return f.tours, f.err
}
