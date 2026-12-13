package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// ReviewRepository reads and writes the reviews table.
type ReviewRepository struct {
	pool *pgxpool.Pool
}

// NewReviewRepository returns a ReviewRepository using pool.
func NewReviewRepository(pool *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{pool: pool}
}

// CreateReview inserts a review and fills in its ID, status and timestamps.
func (r *ReviewRepository) CreateReview(ctx context.Context, rev *models.Review) error {
	const query = `
		INSERT INTO reviews (author_name, rating, comment)
		VALUES ($1, $2, $3)
		RETURNING id, status, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, rev.AuthorName, rev.Rating, rev.Comment).
		Scan(&rev.ID, &rev.Status, &rev.CreatedAt, &rev.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert review: %w", err)
	}
	return nil
}

// ListApprovedReviews returns the latest approved reviews, newest first.
func (r *ReviewRepository) ListApprovedReviews(ctx context.Context, limit int) ([]models.Review, error) {
	const query = `
		SELECT id, author_name, rating, comment, status, created_at, updated_at
		FROM reviews
		WHERE status = 'approved'
		ORDER BY created_at DESC, id DESC
		LIMIT $1`

	rows, err := r.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query approved reviews: %w", err)
	}
	reviews, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Review, error) {
		var rev models.Review
		err := row.Scan(&rev.ID, &rev.AuthorName, &rev.Rating, &rev.Comment,
			&rev.Status, &rev.CreatedAt, &rev.UpdatedAt)
		return rev, err
	})
	if err != nil {
		return nil, fmt.Errorf("read approved reviews: %w", err)
	}
	return reviews, nil
}

// ApprovedReviewStats returns the number of approved reviews and their average rating
// (0 when there is none).
func (r *ReviewRepository) ApprovedReviewStats(ctx context.Context) (int, float64, error) {
	const query = `
		SELECT count(*), COALESCE(avg(rating), 0)::float8
		FROM reviews
		WHERE status = 'approved'`

	var (
		count   int
		average float64
	)
	if err := r.pool.QueryRow(ctx, query).Scan(&count, &average); err != nil {
		return 0, 0, fmt.Errorf("approved review stats: %w", err)
	}
	return count, average, nil
}
