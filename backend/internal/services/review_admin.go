package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// ReviewAdminStore reads and moderates reviews. The repository implements it.
type ReviewAdminStore interface {
	ListReviews(ctx context.Context, status models.ReviewStatus, limit, offset int) ([]models.Review, int, error)
	SetReviewStatus(ctx context.Context, id int64, status models.ReviewStatus) (*models.Review, error)
}

// ReviewList is one page of reviews, and how many there are in all.
type ReviewList struct {
	Reviews []models.Review `json:"reviews"`
	Total   int             `json:"total"`
}

// ReviewAdminService lets the owner moderate reviews: a review is shown on
// the site only once she approves it.
type ReviewAdminService struct {
	store ReviewAdminStore
}

// NewReviewAdminService returns a ReviewAdminService using store.
func NewReviewAdminService(store ReviewAdminStore) *ReviewAdminService {
	return &ReviewAdminService{store: store}
}

// List returns one page of reviews of any status, newest first.
func (s *ReviewAdminService) List(ctx context.Context, in ListInput) (*ReviewList, error) {
	v := newValidator()
	status := models.ReviewStatus(strings.TrimSpace(in.Status))
	if status != "" && !status.Valid() {
		v.add("status", "Choose pending, approved or rejected.")
	}
	limit, offset := parsePage(v, in)
	if err := v.err(); err != nil {
		return nil, err
	}

	reviews, total, err := s.store.ListReviews(ctx, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list reviews: %w", err)
	}
	for i := range reviews {
		reviews[i].CreatedAt = reviews[i].CreatedAt.In(centerLocation)
		reviews[i].UpdatedAt = reviews[i].UpdatedAt.In(centerLocation)
	}
	return &ReviewList{Reviews: reviews, Total: total}, nil
}

// SetStatus approves (publishes) or rejects a review. Either can be
// changed later: an approved review can be taken down, a rejected one
// published. A review never goes back to "pending".
func (s *ReviewAdminService) SetStatus(ctx context.Context, id int64, in StatusUpdate) (*models.Review, error) {
	v := newValidator()
	status := models.ReviewStatus(strings.TrimSpace(in.Status))
	if status != models.ReviewApproved && status != models.ReviewRejected {
		v.add("status", "Choose approved or rejected.")
	}
	if err := v.err(); err != nil {
		return nil, err
	}

	rev, err := s.store.SetReviewStatus(ctx, id, status)
	if errors.Is(err, models.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("update review %d: %w", id, err)
	}
	rev.CreatedAt = rev.CreatedAt.In(centerLocation)
	rev.UpdatedAt = rev.UpdatedAt.In(centerLocation)
	return rev, nil
}
