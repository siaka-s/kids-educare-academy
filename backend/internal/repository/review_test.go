package repository

import (
	"context"
	"testing"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

func TestReviews(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "reviews")
	ctx := context.Background()
	repo := NewReviewRepository(pool)

	// No review yet: empty list and zero stats.
	list, err := repo.ListApprovedReviews(ctx, 50)
	if err != nil || len(list) != 0 {
		t.Fatalf("empty list = %v (err %v)", list, err)
	}
	if count, avg, err := repo.ApprovedReviewStats(ctx); err != nil || count != 0 || avg != 0 {
		t.Fatalf("empty stats = %d, %v (err %v)", count, avg, err)
	}

	// Four reviews: they all start as pending.
	inputs := []struct {
		name   string
		rating int
		status models.ReviewStatus
	}{
		{"Old approved", 4, models.ReviewApproved},
		{"Still pending", 1, models.ReviewPending},
		{"Rejected", 2, models.ReviewRejected},
		{"New approved", 5, models.ReviewApproved},
	}
	for _, in := range inputs {
		r := &models.Review{AuthorName: in.name, Rating: in.rating, Comment: "text"}
		if err := repo.CreateReview(ctx, r); err != nil {
			t.Fatalf("CreateReview: %v", err)
		}
		if r.Status != models.ReviewPending {
			t.Errorf("new review status = %q, want pending", r.Status)
		}
		if _, err := pool.Exec(ctx, `UPDATE reviews SET status = $1 WHERE id = $2`, in.status, r.ID); err != nil {
			t.Fatalf("set status: %v", err)
		}
	}

	// Only approved reviews come out, newest first.
	list, err = repo.ListApprovedReviews(ctx, 50)
	if err != nil {
		t.Fatalf("ListApprovedReviews: %v", err)
	}
	if len(list) != 2 || list[0].AuthorName != "New approved" || list[1].AuthorName != "Old approved" {
		t.Fatalf("list = %+v, want [New approved, Old approved]", list)
	}

	// The limit is respected.
	if list, err = repo.ListApprovedReviews(ctx, 1); err != nil || len(list) != 1 {
		t.Errorf("limit 1 returned %d reviews (err %v)", len(list), err)
	}

	// Stats count approved reviews only: (4 + 5) / 2 = 4.5.
	count, avg, err := repo.ApprovedReviewStats(ctx)
	if err != nil || count != 2 || avg != 4.5 {
		t.Errorf("stats = %d, %v (err %v); want 2 and 4.5", count, avg, err)
	}
}
