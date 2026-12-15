package services

import (
	"context"
	"errors"
	"testing"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeReviewAdminStore struct {
	err           error
	listStatus    models.ReviewStatus
	limit, offset int
	setID         int64
	setStatus     models.ReviewStatus
	setCalls      int
}

func (f *fakeReviewAdminStore) ListReviews(_ context.Context, status models.ReviewStatus, limit, offset int) ([]models.Review, int, error) {
	f.listStatus, f.limit, f.offset = status, limit, offset
	return []models.Review{{ID: 1, CreatedAt: fixedNow, UpdatedAt: fixedNow}}, 4, f.err
}

func (f *fakeReviewAdminStore) SetReviewStatus(_ context.Context, id int64, status models.ReviewStatus) (*models.Review, error) {
	f.setCalls++
	f.setID, f.setStatus = id, status
	if f.err != nil {
		return nil, f.err
	}
	return &models.Review{ID: id, Status: status, CreatedAt: fixedNow, UpdatedAt: fixedNow}, nil
}

func TestListReviewsAdmin(t *testing.T) {
	store := &fakeReviewAdminStore{}
	list, err := NewReviewAdminService(store).List(context.Background(),
		ListInput{Status: " pending ", Limit: "10", Offset: "5"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.listStatus != models.ReviewPending || store.limit != 10 || store.offset != 5 {
		t.Errorf("asked %q, %d, %d; want pending, 10, 5", store.listStatus, store.limit, store.offset)
	}
	if list.Total != 4 || len(list.Reviews) != 1 {
		t.Errorf("list = %+v", list)
	}
	if got := list.Reviews[0].CreatedAt.Location().String(); got != "America/New_York" {
		t.Errorf("created_at in %s, want America/New_York", got)
	}

	for _, in := range []ListInput{{Status: "new"}, {Limit: "1000"}, {Offset: "-1"}} {
		var invalid *ValidationError
		if _, err := NewReviewAdminService(&fakeReviewAdminStore{}).List(context.Background(), in); !errors.As(err, &invalid) {
			t.Errorf("List(%+v): error = %v, want a ValidationError", in, err)
		}
	}
}

func TestSetReviewStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		want    models.ReviewStatus
		invalid bool
	}{
		{"approve", "approved", models.ReviewApproved, false},
		{"reject", " rejected ", models.ReviewRejected, false},
		{"back to pending", "pending", "", true},
		{"empty", "", "", true},
		{"unknown", "hidden", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeReviewAdminStore{}
			rev, err := NewReviewAdminService(store).SetStatus(context.Background(), 7, StatusUpdate{Status: tt.status})
			if tt.invalid {
				var invalid *ValidationError
				if !errors.As(err, &invalid) || invalid.Fields["status"] == "" {
					t.Fatalf("error = %v, want a ValidationError on status", err)
				}
				if store.setCalls != 0 {
					t.Error("store called with an invalid status")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if store.setID != 7 || store.setStatus != tt.want || rev.Status != tt.want {
				t.Errorf("saved %d %q, got %+v; want 7 %q", store.setID, store.setStatus, rev, tt.want)
			}
			if rev.UpdatedAt.Location().String() != "America/New_York" {
				t.Error("updated_at not in Ohio time")
			}
		})
	}

	// Unknown review: ErrNotFound passes through unchanged.
	_, err := NewReviewAdminService(&fakeReviewAdminStore{err: models.ErrNotFound}).
		SetStatus(context.Background(), 9, StatusUpdate{Status: "approved"})
	if !errors.Is(err, models.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}
