package repository

import (
	"context"
	"fmt"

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
