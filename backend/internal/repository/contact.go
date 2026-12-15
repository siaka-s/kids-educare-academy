package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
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

// contactColumns lists the columns read by scanContact, in order.
const contactColumns = `id, name, email, phone, message, status, created_at, updated_at`

func scanContact(row pgx.Row, e *models.ContactMessage) error {
	return row.Scan(&e.ID, &e.Name, &e.Email, &e.Phone, &e.Message, &e.Status, &e.CreatedAt, &e.UpdatedAt)
}

// ListContacts returns contact messages, newest first, and how many match in
// total. An empty status means every status.
func (r *ContactRepository) ListContacts(ctx context.Context, status models.RequestStatus, limit, offset int) ([]models.ContactMessage, int, error) {
	const where = `WHERE ($1::text = '' OR status = $1)`

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM contact_messages `+where, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count contact messages: %w", err)
	}

	rows, err := r.pool.Query(ctx, `SELECT `+contactColumns+` FROM contact_messages `+where+`
		ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list contact messages: %w", err)
	}
	defer rows.Close()

	items := []models.ContactMessage{}
	for rows.Next() {
		var e models.ContactMessage
		if err := scanContact(rows, &e); err != nil {
			return nil, 0, fmt.Errorf("scan contact message: %w", err)
		}
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list contact messages: %w", err)
	}
	return items, total, nil
}

// SetContactStatus sets the status of one contact message and returns it
// updated, or models.ErrNotFound.
func (r *ContactRepository) SetContactStatus(ctx context.Context, id int64, status models.RequestStatus) (*models.ContactMessage, error) {
	var e models.ContactMessage
	err := scanContact(r.pool.QueryRow(ctx, `
		UPDATE contact_messages SET status = $2
		WHERE id = $1
		RETURNING `+contactColumns, id, status), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update contact message: %w", err)
	}
	return &e, nil
}

// DeleteContact deletes a contact message for good, or returns models.ErrNotFound.
func (r *ContactRepository) DeleteContact(ctx context.Context, id int64) error {
	return deleteByID(ctx, r.pool, "contact_messages", id)
}
