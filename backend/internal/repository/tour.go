package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// TourRepository reads and writes the tour_requests table.
type TourRepository struct {
	pool *pgxpool.Pool
}

// NewTourRepository returns a TourRepository using pool.
func NewTourRepository(pool *pgxpool.Pool) *TourRepository {
	return &TourRepository{pool: pool}
}

// CreateTour inserts a tour request and fills in its ID, status and timestamps.
func (r *TourRepository) CreateTour(ctx context.Context, t *models.TourRequest) error {
	const query = `
		INSERT INTO tour_requests (parent_name, email, phone, preferred_date, preferred_time, message)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, status, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		t.ParentName, t.Email, t.Phone, t.PreferredDate, t.PreferredTime, t.Message,
	).Scan(&t.ID, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert tour request: %w", err)
	}
	return nil
}
