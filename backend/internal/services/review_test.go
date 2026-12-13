package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeReviewStore struct {
	saved    *models.Review
	approved []models.Review
	count    int
	average  float64
	listErr  error
}

func (f *fakeReviewStore) CreateReview(_ context.Context, r *models.Review) error {
	r.ID = 1
	f.saved = r
	return nil
}

func (f *fakeReviewStore) ListApprovedReviews(_ context.Context, _ int) ([]models.Review, error) {
	return f.approved, f.listErr
}

func (f *fakeReviewStore) ApprovedReviewStats(_ context.Context) (int, float64, error) {
	return f.count, f.average, nil
}

func TestReviewCreateValid(t *testing.T) {
	store := &fakeReviewStore{}
	got, err := NewReviewService(store, nil).Create(context.Background(),
		ReviewInput{AuthorName: " Jane D. ", Rating: intPtr(5), Comment: "Wonderful staff!"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.saved == nil {
		t.Fatal("review was not saved")
	}
	if got.AuthorName != "Jane D." || got.Rating != 5 {
		t.Errorf("got %+v", got)
	}
	if got.Status != models.ReviewPending {
		t.Errorf("Status = %q, want pending (published only after approval)", got.Status)
	}
}

func TestReviewCreateInvalid(t *testing.T) {
	valid := func() ReviewInput {
		return ReviewInput{AuthorName: "Jane", Rating: intPtr(4), Comment: "Great"}
	}
	tests := []struct {
		name   string
		change func(*ReviewInput)
		field  string
	}{
		{"missing name", func(in *ReviewInput) { in.AuthorName = "" }, "author_name"},
		{"name too long", func(in *ReviewInput) { in.AuthorName = strings.Repeat("a", 61) }, "author_name"},
		{"missing rating", func(in *ReviewInput) { in.Rating = nil }, "rating"},
		{"rating 0", func(in *ReviewInput) { in.Rating = intPtr(0) }, "rating"},
		{"rating 6", func(in *ReviewInput) { in.Rating = intPtr(6) }, "rating"},
		{"missing comment", func(in *ReviewInput) { in.Comment = " " }, "comment"},
		{"comment too long", func(in *ReviewInput) { in.Comment = strings.Repeat("a", 1001) }, "comment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeReviewStore{}
			in := valid()
			tt.change(&in)

			_, err := NewReviewService(store, nil).Create(context.Background(), in)

			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if _, ok := invalid.Fields[tt.field]; !ok {
				t.Errorf("fields = %v, want an error on %q", invalid.Fields, tt.field)
			}
			if store.saved != nil {
				t.Error("an invalid review was saved")
			}
		})
	}
}

func TestReviewListPublic(t *testing.T) {
	// 23:30 in Ohio on January 10 is already January 11 in UTC.
	store := &fakeReviewStore{
		approved: []models.Review{{
			ID: 3, AuthorName: "Jane D.", Rating: 5, Comment: "Wonderful",
			Status: models.ReviewApproved, CreatedAt: time.Date(2027, time.January, 11, 4, 30, 0, 0, time.UTC),
		}},
		count:   3,
		average: 4.666666,
	}

	out, err := NewReviewService(store, nil).ListPublic(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Count != 3 || out.AverageRating != 4.7 {
		t.Errorf("Count = %d, AverageRating = %v; want 3 and 4.7", out.Count, out.AverageRating)
	}
	if len(out.Reviews) != 1 || out.Reviews[0].Date.String() != "2027-01-10" {
		t.Fatalf("reviews = %+v, want one review dated 2027-01-10 (Ohio time)", out.Reviews)
	}

	// Only public fields leave the API: no id, no status.
	raw, _ := json.Marshal(out.Reviews[0])
	for _, hidden := range []string{`"id"`, `"status"`, `"created_at"`} {
		if strings.Contains(string(raw), hidden) {
			t.Errorf("public review contains %s: %s", hidden, raw)
		}
	}
}

func TestReviewListPublicEmptyIsArray(t *testing.T) {
	out, err := NewReviewService(&fakeReviewStore{}, nil).ListPublic(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	raw, _ := json.Marshal(out)
	if !strings.Contains(string(raw), `"reviews":[]`) {
		t.Errorf("JSON = %s, want an empty array, not null", raw)
	}
}

func TestReviewListPublicStoreError(t *testing.T) {
	_, err := NewReviewService(&fakeReviewStore{listErr: errors.New("db down")}, nil).ListPublic(context.Background())
	if err == nil {
		t.Fatal("want an error")
	}
}
