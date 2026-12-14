package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

func TestCreateAdmin(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "admin_sessions, admin_users")
	ctx := context.Background()
	repo := NewAdminRepository(pool)

	admin := &models.AdminUser{Username: "robyn", PasswordHash: "hash-1"}
	if err := repo.CreateAdmin(ctx, admin); err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
	if admin.ID == 0 || admin.CreatedAt.IsZero() {
		t.Errorf("ID and timestamps not filled in: %+v", admin)
	}

	// Same username again.
	err := repo.CreateAdmin(ctx, &models.AdminUser{Username: "robyn", PasswordHash: "hash-2"})
	if !errors.Is(err, models.ErrUsernameTaken) {
		t.Errorf("duplicate: error = %v, want ErrUsernameTaken", err)
	}

	// The database itself refuses an uppercase username (CHECK constraint).
	err = repo.CreateAdmin(ctx, &models.AdminUser{Username: "Quinta", PasswordHash: "hash-3"})
	if err == nil {
		t.Error("uppercase username accepted by the database")
	}
}

func TestSetAdminPasswordSignsOutEverywhere(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "admin_sessions, admin_users")
	ctx := context.Background()
	repo := NewAdminRepository(pool)

	robyn := &models.AdminUser{Username: "robyn", PasswordHash: "old-hash"}
	quinta := &models.AdminUser{Username: "quinta", PasswordHash: "other-hash"}
	for _, a := range []*models.AdminUser{robyn, quinta} {
		if err := repo.CreateAdmin(ctx, a); err != nil {
			t.Fatalf("CreateAdmin: %v", err)
		}
	}
	// Two sessions for robyn, one for quinta.
	expires := time.Now().Add(time.Hour)
	for i, id := range []int64{robyn.ID, robyn.ID, quinta.ID} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO admin_sessions (token_hash, admin_user_id, expires_at) VALUES ($1, $2, $3)`,
			[]byte{byte(i)}, id, expires); err != nil {
			t.Fatalf("insert session: %v", err)
		}
	}

	if err := repo.SetAdminPassword(ctx, "robyn", "new-hash"); err != nil {
		t.Fatalf("SetAdminPassword: %v", err)
	}

	var hash string
	if err := pool.QueryRow(ctx, `SELECT password_hash FROM admin_users WHERE id = $1`, robyn.ID).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if hash != "new-hash" {
		t.Errorf("password_hash = %q, want new-hash", hash)
	}

	sessions := func(id int64) int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM admin_sessions WHERE admin_user_id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := sessions(robyn.ID); n != 0 {
		t.Errorf("robyn still has %d sessions, want 0", n)
	}
	if n := sessions(quinta.ID); n != 1 {
		t.Errorf("quinta has %d sessions, want 1 (untouched)", n)
	}
}

func TestSetAdminPasswordUnknownUser(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "admin_sessions, admin_users")

	err := NewAdminRepository(pool).SetAdminPassword(context.Background(), "nobody", "hash")
	if !errors.Is(err, models.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestAdminSessions(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "admin_sessions, admin_users")
	ctx := context.Background()
	repo := NewAdminRepository(pool)

	admin := &models.AdminUser{Username: "robyn", PasswordHash: "hash"}
	if err := repo.CreateAdmin(ctx, admin); err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}

	got, err := repo.GetAdminByUsername(ctx, "robyn")
	if err != nil || got.ID != admin.ID || got.PasswordHash != "hash" {
		t.Fatalf("GetAdminByUsername = %+v, %v", got, err)
	}
	if _, err := repo.GetAdminByUsername(ctx, "nobody"); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("unknown user: error = %v, want ErrNotFound", err)
	}

	now := time.Now()
	live := &models.AdminSession{TokenHash: []byte("live"), AdminUserID: admin.ID, ExpiresAt: now.Add(time.Hour)}
	old := &models.AdminSession{TokenHash: []byte("old"), AdminUserID: admin.ID, ExpiresAt: now.Add(-time.Minute)}
	for _, s := range []*models.AdminSession{live, old} {
		if err := repo.CreateSession(ctx, s); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
		if s.ID == 0 {
			t.Error("session ID not filled in")
		}
	}

	exists := func(hash string) bool {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM admin_sessions WHERE token_hash = $1`, []byte(hash)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}

	if err := repo.DeleteExpiredSessions(ctx, admin.ID, now); err != nil {
		t.Fatalf("DeleteExpiredSessions: %v", err)
	}
	if !exists("live") || exists("old") {
		t.Errorf("after cleanup: live = %v, old = %v; want true, false", exists("live"), exists("old"))
	}

	if err := repo.DeleteSession(ctx, []byte("live")); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if exists("live") {
		t.Error("session still there after DeleteSession")
	}
	// Deleting an unknown session is not an error.
	if err := repo.DeleteSession(ctx, []byte("unknown")); err != nil {
		t.Errorf("DeleteSession(unknown) = %v", err)
	}
}

func TestGetSessionAdmin(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "admin_sessions, admin_users")
	ctx := context.Background()
	repo := NewAdminRepository(pool)

	admin := &models.AdminUser{Username: "robyn", PasswordHash: "hash"}
	if err := repo.CreateAdmin(ctx, admin); err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
	now := time.Now()
	for hash, expires := range map[string]time.Time{"live": now.Add(time.Hour), "expired": now.Add(-time.Second)} {
		s := &models.AdminSession{TokenHash: []byte(hash), AdminUserID: admin.ID, ExpiresAt: expires}
		if err := repo.CreateSession(ctx, s); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
	}

	got, err := repo.GetSessionAdmin(ctx, []byte("live"), now)
	if err != nil || got.ID != admin.ID || got.Username != "robyn" {
		t.Errorf("live session: %+v, %v", got, err)
	}
	for _, hash := range []string{"expired", "unknown"} {
		if _, err := repo.GetSessionAdmin(ctx, []byte(hash), now); !errors.Is(err, models.ErrNotFound) {
			t.Errorf("%s session: error = %v, want ErrNotFound", hash, err)
		}
	}
	// Exactly at the expiry time, the session is no longer valid.
	if _, err := repo.GetSessionAdmin(ctx, []byte("live"), now.Add(time.Hour)); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("at expiry: error = %v, want ErrNotFound", err)
	}
}
