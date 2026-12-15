package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// EnrollmentRepository reads and writes the enrollment_inquiries table.
type EnrollmentRepository struct {
	pool *pgxpool.Pool
}

// NewEnrollmentRepository returns an EnrollmentRepository using pool.
func NewEnrollmentRepository(pool *pgxpool.Pool) *EnrollmentRepository {
	return &EnrollmentRepository{pool: pool}
}

// CreateEnrollment inserts an inquiry and fills in its ID, status and timestamps.
func (r *EnrollmentRepository) CreateEnrollment(ctx context.Context, e *models.EnrollmentInquiry) error {
	const query = `
		INSERT INTO enrollment_inquiries
			(parent_name, email, phone, child_first_name, child_age_months, program, desired_start_date, message)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, status, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		e.ParentName, e.Email, e.Phone, e.ChildFirstName, e.ChildAgeMonths,
		e.Program, e.DesiredStartDate, e.Message,
	).Scan(&e.ID, &e.Status, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert enrollment inquiry: %w", err)
	}
	return nil
}

// enrollmentColumns lists the columns read by scanEnrollment, in order.
const enrollmentColumns = `id, parent_name, email, phone, child_first_name, child_age_months, program,
	desired_start_date, message, status, created_at, updated_at`

func scanEnrollment(row pgx.Row, e *models.EnrollmentInquiry) error {
	return row.Scan(&e.ID, &e.ParentName, &e.Email, &e.Phone, &e.ChildFirstName, &e.ChildAgeMonths, &e.Program,
		&e.DesiredStartDate, &e.Message, &e.Status, &e.CreatedAt, &e.UpdatedAt)
}

// ListEnrollments returns enrollment inquiries, newest first, and how many match in
// total. An empty status means every status.
func (r *EnrollmentRepository) ListEnrollments(ctx context.Context, status models.RequestStatus, limit, offset int) ([]models.EnrollmentInquiry, int, error) {
	const where = `WHERE ($1::text = '' OR status = $1)`

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM enrollment_inquiries `+where, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count enrollment inquiries: %w", err)
	}

	rows, err := r.pool.Query(ctx, `SELECT `+enrollmentColumns+` FROM enrollment_inquiries `+where+`
		ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list enrollment inquiries: %w", err)
	}
	defer rows.Close()

	items := []models.EnrollmentInquiry{}
	for rows.Next() {
		var e models.EnrollmentInquiry
		if err := scanEnrollment(rows, &e); err != nil {
			return nil, 0, fmt.Errorf("scan enrollment inquiry: %w", err)
		}
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list enrollment inquiries: %w", err)
	}
	return items, total, nil
}

// SetEnrollmentStatus sets the status of one enrollment inquiry and returns it
// updated, or models.ErrNotFound.
func (r *EnrollmentRepository) SetEnrollmentStatus(ctx context.Context, id int64, status models.RequestStatus) (*models.EnrollmentInquiry, error) {
	var e models.EnrollmentInquiry
	err := scanEnrollment(r.pool.QueryRow(ctx, `
		UPDATE enrollment_inquiries SET status = $2
		WHERE id = $1
		RETURNING `+enrollmentColumns, id, status), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update enrollment inquiry: %w", err)
	}
	return &e, nil
}

// DeleteEnrollment deletes a enrollment inquiry for good, or returns models.ErrNotFound.
func (r *EnrollmentRepository) DeleteEnrollment(ctx context.Context, id int64) error {
	return deleteByID(ctx, r.pool, "enrollment_inquiries", id)
}
