package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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

// tourColumns lists the columns read by scanTour, in order.
const tourColumns = `id, parent_name, email, phone, preferred_date, preferred_time,
	message, status, confirmed_at, created_at, updated_at`

func scanTour(row pgx.Row, t *models.TourRequest) error {
	return row.Scan(&t.ID, &t.ParentName, &t.Email, &t.Phone, &t.PreferredDate, &t.PreferredTime,
		&t.Message, &t.Status, &t.ConfirmedAt, &t.CreatedAt, &t.UpdatedAt)
}

// ListTours returns tour requests, newest first, and how many match in
// total. An empty status means every status.
func (r *TourRepository) ListTours(ctx context.Context, status models.TourStatus, limit, offset int) ([]models.TourRequest, int, error) {
	const where = `WHERE ($1::text = '' OR status = $1)`

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM tour_requests `+where, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tour requests: %w", err)
	}

	rows, err := r.pool.Query(ctx, `SELECT `+tourColumns+` FROM tour_requests `+where+`
		ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list tour requests: %w", err)
	}
	defer rows.Close()

	tours := []models.TourRequest{}
	for rows.Next() {
		var t models.TourRequest
		if err := scanTour(rows, &t); err != nil {
			return nil, 0, fmt.Errorf("scan tour request: %w", err)
		}
		tours = append(tours, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list tour requests: %w", err)
	}
	return tours, total, nil
}

// DecideTour sets the status and confirmed date of a tour request and
// returns it updated, or models.ErrNotFound.
func (r *TourRepository) DecideTour(ctx context.Context, id int64, status models.TourStatus, confirmedAt *time.Time) (*models.TourRequest, error) {
	var t models.TourRequest
	err := scanTour(r.pool.QueryRow(ctx, `
		UPDATE tour_requests SET status = $2, confirmed_at = $3
		WHERE id = $1
		RETURNING `+tourColumns, id, status, confirmedAt), &t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update tour request: %w", err)
	}
	return &t, nil
}

// DeleteTour deletes a tour request for good, or returns models.ErrNotFound.
func (r *TourRepository) DeleteTour(ctx context.Context, id int64) error {
	return deleteByID(ctx, r.pool, "tour_requests", id)
}

// ListToursReceivedBetween returns every tour request received in
// [from, to), oldest first, whatever its status. Used by the monthly report.
func (r *TourRepository) ListToursReceivedBetween(ctx context.Context, from, to time.Time) ([]models.TourRequest, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+tourColumns+` FROM tour_requests
		WHERE created_at >= $1 AND created_at < $2
		ORDER BY created_at, id`, from, to)
	if err != nil {
		return nil, fmt.Errorf("list tour requests of a period: %w", err)
	}
	defer rows.Close()

	tours := []models.TourRequest{}
	for rows.Next() {
		var t models.TourRequest
		if err := scanTour(rows, &t); err != nil {
			return nil, fmt.Errorf("scan tour request: %w", err)
		}
		tours = append(tours, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list tour requests of a period: %w", err)
	}
	return tours, nil
}
