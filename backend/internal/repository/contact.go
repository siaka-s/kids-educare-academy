package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// ContactRepository reads and writes the contact_messages table.
type ContactRepository struct {
	pool *pgxpool.Pool
}

// NewContactRepository returns a ContactRepository using pool.
func NewContactRepository(pool *pgxpool.Pool) *ContactRepository {
	return &ContactRepository{pool: pool}
}

// CreateContact inserts a message and fills in its ID, status and timestamps.
func (r *ContactRepository) CreateContact(ctx context.Context, m *models.ContactMessage) error {
	const query = `
		INSERT INTO contact_messages (name, email, phone, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, m.Name, m.Email, m.Phone, m.Message).
		Scan(&m.ID, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert contact message: %w", err)
	}
	return nil
}
