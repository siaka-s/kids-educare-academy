package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// uniqueViolation is the PostgreSQL error code of a UNIQUE constraint failure.
const uniqueViolation = "23505"

// AdminRepository reads and writes the admin_users and admin_sessions tables.
type AdminRepository struct {
	pool *pgxpool.Pool
}

// NewAdminRepository returns an AdminRepository using pool.
func NewAdminRepository(pool *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{pool: pool}
}

// CreateAdmin inserts an admin account and fills in its ID and timestamps.
// It returns models.ErrUsernameTaken when the username is already used.
func (r *AdminRepository) CreateAdmin(ctx context.Context, a *models.AdminUser) error {
	const query = `
		INSERT INTO admin_users (username, password_hash)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, a.Username, a.PasswordHash).
		Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return models.ErrUsernameTaken
	}
	if err != nil {
		return fmt.Errorf("insert admin user: %w", err)
	}
	return nil
}

// SetAdminPassword replaces the password hash of an admin account and
// deletes all its sessions, so a stolen session stops working at once.
// It returns models.ErrNotFound when the username does not exist.
func (r *AdminRepository) SetAdminPassword(ctx context.Context, username, passwordHash string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing once committed

	var id int64
	err = tx.QueryRow(ctx,
		`UPDATE admin_users SET password_hash = $2 WHERE username = $1 RETURNING id`,
		username, passwordHash,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update admin password: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM admin_sessions WHERE admin_user_id = $1`, id); err != nil {
		return fmt.Errorf("delete admin sessions: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// GetAdminByUsername returns an admin account, or models.ErrNotFound.
func (r *AdminRepository) GetAdminByUsername(ctx context.Context, username string) (*models.AdminUser, error) {
	const query = `
		SELECT id, username, password_hash, created_at, updated_at
		FROM admin_users WHERE username = $1`

	var a models.AdminUser
	err := r.pool.QueryRow(ctx, query, username).
		Scan(&a.ID, &a.Username, &a.PasswordHash, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select admin user: %w", err)
	}
	return &a, nil
}

// CreateSession inserts a session and fills in its ID and timestamps.
// Only the hash of the token is stored, never the token itself.
func (r *AdminRepository) CreateSession(ctx context.Context, s *models.AdminSession) error {
	const query = `
		INSERT INTO admin_sessions (token_hash, admin_user_id, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, s.TokenHash, s.AdminUserID, s.ExpiresAt).
		Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert admin session: %w", err)
	}
	return nil
}

// DeleteSession deletes the session with this token hash, if any.
func (r *AdminRepository) DeleteSession(ctx context.Context, tokenHash []byte) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM admin_sessions WHERE token_hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("delete admin session: %w", err)
	}
	return nil
}

// DeleteExpiredSessions deletes the expired sessions of one admin.
// Called at each login, so old sessions do not pile up.
func (r *AdminRepository) DeleteExpiredSessions(ctx context.Context, adminUserID int64, now time.Time) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM admin_sessions WHERE admin_user_id = $1 AND expires_at <= $2`, adminUserID, now)
	if err != nil {
		return fmt.Errorf("delete expired admin sessions: %w", err)
	}
	return nil
}

// GetSessionAdmin returns the admin of a session that has not expired at
// now, or models.ErrNotFound (unknown token or expired session).
func (r *AdminRepository) GetSessionAdmin(ctx context.Context, tokenHash []byte, now time.Time) (*models.AdminUser, error) {
	const query = `
		SELECT u.id, u.username, u.password_hash, u.created_at, u.updated_at
		FROM admin_sessions s
		JOIN admin_users u ON u.id = s.admin_user_id
		WHERE s.token_hash = $1 AND s.expires_at > $2`

	var a models.AdminUser
	err := r.pool.QueryRow(ctx, query, tokenHash, now).
		Scan(&a.ID, &a.Username, &a.PasswordHash, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select session admin: %w", err)
	}
	return &a, nil
}
