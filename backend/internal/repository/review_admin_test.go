package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

func TestListAndSetReviewStatus(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "reviews")
	repo := NewReviewRepository(pool)
	ctx := context.Background()

	ids := make([]int64, 3)
	for i := range ids {
		r := &models.Review{AuthorName: "Parent", Rating: 5, Comment: "Lovely staff"}
		if err := repo.CreateReview(ctx, r); err != nil {
			t.Fatalf("CreateReview: %v", err)
		}
		ids[i] = r.ID
		if _, err := pool.Exec(ctx, `UPDATE reviews SET created_at = $2 WHERE id = $1`,
			r.ID, time.Now().Add(time.Duration(i-10)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	// Every status, newest first, paginated, every field read back.
	page, total, err := repo.ListReviews(ctx, "", 2, 0)
	if err != nil {
		t.Fatalf("ListReviews: %v", err)
	}
	if total != 3 || len(page) != 2 || page[0].ID != ids[2] || page[1].ID != ids[1] {
		t.Fatalf("page = %+v, total %d; want ids %d, %d of 3", page, total, ids[2], ids[1])
	}
	if r := page[0]; r.AuthorName != "Parent" || r.Rating != 5 || r.Comment != "Lovely staff" || r.Status != models.ReviewPending {
		t.Errorf("read back %+v", r)
	}

	// Approve one: it is published, and leaves the pending list.
	approved, err := repo.SetReviewStatus(ctx, ids[0], models.ReviewApproved)
	if err != nil || approved.Status != models.ReviewApproved || approved.AuthorName != "Parent" {
		t.Fatalf("approved = %+v, %v", approved, err)
	}
	if !approved.UpdatedAt.After(approved.CreatedAt) {
		t.Error("updated_at not refreshed by the trigger")
	}
	if public, _ := repo.ListApprovedReviews(ctx, 50); len(public) != 1 || public[0].ID != ids[0] {
		t.Errorf("public list = %+v, want the approved review only", public)
	}
	if _, total, _ := repo.ListReviews(ctx, models.ReviewPending, 50, 0); total != 2 {
		t.Errorf("pending = %d, want 2", total)
	}

	// Taken down later: no longer public.
	if _, err := repo.SetReviewStatus(ctx, ids[0], models.ReviewRejected); err != nil {
		t.Fatal(err)
	}
	if public, _ := repo.ListApprovedReviews(ctx, 50); len(public) != 0 {
		t.Errorf("rejected review still public: %+v", public)
	}
	if list, total, _ := repo.ListReviews(ctx, models.ReviewRejected, 50, 0); total != 1 || list[0].ID != ids[0] {
		t.Errorf("rejected list = %+v, total %d", list, total)
	}

	if _, err := repo.SetReviewStatus(ctx, 999999, models.ReviewApproved); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("unknown id: error = %v, want ErrNotFound", err)
	}
	if _, err := repo.SetReviewStatus(ctx, ids[0], "hidden"); err == nil {
		t.Error("unknown status accepted by the database")
	}
}
