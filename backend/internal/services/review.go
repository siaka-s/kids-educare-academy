package services

import (
	"context"
	"fmt"
	"math"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// PublicReviewLimit is the number of approved reviews shown on the site.
const PublicReviewLimit = 50

// ReviewStore saves and reads reviews. The repository implements it.
type ReviewStore interface {
	CreateReview(ctx context.Context, r *models.Review) error
	ListApprovedReviews(ctx context.Context, limit int) ([]models.Review, error)
	ApprovedReviewStats(ctx context.Context) (count int, average float64, err error)
}

// ReviewInput is the review form sent by a parent.
type ReviewInput struct {
	Honeypot
	AuthorName string `json:"author_name"`
	Rating     *int   `json:"rating"` // pointer: tells "missing" from a wrong value
	Comment    string `json:"comment"`
}

// PublicReview is what the site shows of an approved review: nothing more.
type PublicReview struct {
	AuthorName string      `json:"author_name"`
	Rating     int         `json:"rating"`
	Comment    string      `json:"comment"`
	Date       models.Date `json:"date"`
}

// PublicReviews is the answer of GET /reviews.
type PublicReviews struct {
	Reviews       []PublicReview `json:"reviews"`
	Count         int            `json:"count"`
	AverageRating float64        `json:"average_rating"`
}

// ReviewService handles reviews.
type ReviewService struct {
	store  ReviewStore
	notify Notifier
}

// NewReviewService returns a ReviewService using store and telling notify.
func NewReviewService(store ReviewStore, notify Notifier) *ReviewService {
	return &ReviewService{store: store, notify: notify}
}

// Create validates a review and saves it as pending.
// It is published only after the owner approves it.
func (s *ReviewService) Create(ctx context.Context, in ReviewInput) (*models.Review, error) {
	v := newValidator()

	authorName := clean(in.AuthorName)
	comment := clean(in.Comment)

	v.requiredText("author_name", authorName, 2, 60, "your name")
	v.singleLine("author_name", authorName)
	v.requiredText("comment", comment, 2, 1000, "your review")
	switch {
	case in.Rating == nil:
		v.add("rating", "Please choose a rating.")
	case *in.Rating < 1 || *in.Rating > 5:
		v.add("rating", "Please choose a rating from 1 to 5 stars.")
	}

	if err := v.err(); err != nil {
		return nil, err
	}

	review := &models.Review{
		AuthorName: authorName,
		Rating:     *in.Rating,
		Comment:    comment,
		Status:     models.ReviewPending,
	}
	if err := s.store.CreateReview(ctx, review); err != nil {
		return nil, fmt.Errorf("create review: %w", err)
	}
	if s.notify != nil {
		s.notify.ReviewCreated(ctx, review)
	}
	return review, nil
}

// ListPublic returns the latest approved reviews and their overall rating.
func (s *ReviewService) ListPublic(ctx context.Context) (*PublicReviews, error) {
	reviews, err := s.store.ListApprovedReviews(ctx, PublicReviewLimit)
	if err != nil {
		return nil, fmt.Errorf("list approved reviews: %w", err)
	}
	count, average, err := s.store.ApprovedReviewStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("approved review stats: %w", err)
	}

	out := &PublicReviews{
		Reviews:       make([]PublicReview, 0, len(reviews)), // [] in JSON, never null
		Count:         count,
		AverageRating: math.Round(average*10) / 10,
	}
	for _, r := range reviews {
		out.Reviews = append(out.Reviews, PublicReview{
			AuthorName: r.AuthorName,
			Rating:     r.Rating,
			Comment:    r.Comment,
			Date:       models.DateIn(r.CreatedAt, centerLocation),
		})
	}
	return out, nil
}
