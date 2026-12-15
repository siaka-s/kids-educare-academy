package repository

import (
	"context"
	"errors"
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

// reviewColumns lists the columns read by scanReview, in order.
const reviewColumns = `id, author_name, rating, comment, status, created_at, updated_at`

func scanReview(row pgx.Row, rev *models.Review) error {
	return row.Scan(&rev.ID, &rev.AuthorName, &rev.Rating, &rev.Comment, &rev.Status, &rev.CreatedAt, &rev.UpdatedAt)
}

// ListReviews returns reviews of every status (for moderation), newest
// first, and how many match in total. An empty status means every status.
func (r *ReviewRepository) ListReviews(ctx context.Context, status models.ReviewStatus, limit, offset int) ([]models.Review, int, error) {
	const where = `WHERE ($1::text = '' OR status = $1)`

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM reviews `+where, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count reviews: %w", err)
	}

	rows, err := r.pool.Query(ctx, `SELECT `+reviewColumns+` FROM reviews `+where+`
		ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list reviews: %w", err)
	}
	defer rows.Close()

	reviews := []models.Review{}
	for rows.Next() {
		var rev models.Review
		if err := scanReview(rows, &rev); err != nil {
			return nil, 0, fmt.Errorf("scan review: %w", err)
		}
		reviews = append(reviews, rev)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list reviews: %w", err)
	}
	return reviews, total, nil
}

// SetReviewStatus approves or rejects a review and returns it updated,
// or models.ErrNotFound.
func (r *ReviewRepository) SetReviewStatus(ctx context.Context, id int64, status models.ReviewStatus) (*models.Review, error) {
	var rev models.Review
	err := scanReview(r.pool.QueryRow(ctx, `
		UPDATE reviews SET status = $2
		WHERE id = $1
		RETURNING `+reviewColumns, id, status), &rev)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update review: %w", err)
	}
	return &rev, nil
}
