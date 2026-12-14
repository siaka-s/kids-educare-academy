package services

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeSessionStore struct {
	admin        *models.AdminUser
	getErr       error
	gotUsername  string
	created      []*models.AdminSession
	deleted      [][]byte
	expiredCalls int
	// sessions maps a token hash to its admin; sessionErr fails the lookup.
	sessions   map[string]*models.AdminUser
	sessionErr error
	sessionAt  time.Time
}

func (f *fakeSessionStore) GetAdminByUsername(_ context.Context, username string) (*models.AdminUser, error) {
	f.gotUsername = username
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.admin == nil || f.admin.Username != username {
		return nil, models.ErrNotFound
	}
	return f.admin, nil
}

func (f *fakeSessionStore) CreateSession(_ context.Context, s *models.AdminSession) error {
	f.created = append(f.created, s)
	return nil
}

func (f *fakeSessionStore) DeleteSession(_ context.Context, tokenHash []byte) error {
	f.deleted = append(f.deleted, tokenHash)
	return nil
}

func (f *fakeSessionStore) DeleteExpiredSessions(context.Context, int64, time.Time) error {
	f.expiredCalls++
	return nil
}

func (f *fakeSessionStore) GetSessionAdmin(_ context.Context, tokenHash []byte, now time.Time) (*models.AdminUser, error) {
	f.sessionAt = now
	if f.sessionErr != nil {
		return nil, f.sessionErr
	}
	if a, ok := f.sessions[string(tokenHash)]; ok {
		return a, nil
	}
	return nil, models.ErrNotFound
}

func newTestAuth(t *testing.T) (*AuthService, *fakeSessionStore) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(goodPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeSessionStore{admin: &models.AdminUser{ID: 3, Username: "robyn", PasswordHash: string(hash)}}
	s := newAuthService(store, 12*time.Hour, bcrypt.MinCost)
	s.now = func() time.Time { return fixedNow }
	return s, store
}

func TestLoginSuccess(t *testing.T) {
	s, store := newTestAuth(t)
	res, err := s.Login(context.Background(), " Robyn ", goodPassword)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.gotUsername != "robyn" {
		t.Errorf("looked up %q, want the normalized \"robyn\"", store.gotUsername)
	}
	if len(res.Token) != 43 {
		t.Errorf("token length = %d, want 43 (32 random bytes, base64url)", len(res.Token))
	}
	if len(store.created) != 1 {
		t.Fatalf("%d sessions created, want 1", len(store.created))
	}
	saved := store.created[0]
	if !bytes.Equal(saved.TokenHash, HashToken(res.Token)) {
		t.Error("stored hash is not the SHA-256 of the token")
	}
	if bytes.Contains(saved.TokenHash, []byte(res.Token)) {
		t.Error("the token itself is stored")
	}
	if saved.AdminUserID != 3 || !saved.ExpiresAt.Equal(fixedNow.Add(12*time.Hour)) || !res.ExpiresAt.Equal(saved.ExpiresAt) {
		t.Errorf("session = %+v, want admin 3, expiring 12h after now", saved)
	}
	if store.expiredCalls != 1 {
		t.Errorf("expired sessions cleaned %d times, want 1", store.expiredCalls)
	}
}

func TestLoginGivesANewTokenEachTime(t *testing.T) {
	s, _ := newTestAuth(t)
	a, _ := s.Login(context.Background(), "robyn", goodPassword)
	b, _ := s.Login(context.Background(), "robyn", goodPassword)
	if a.Token == b.Token {
		t.Error("two logins got the same token")
	}
}

// A wrong password and an unknown username give the same error, and
// open no session.
func TestLoginRefused(t *testing.T) {
	tests := []struct{ name, username, password string }{
		{"wrong password", "robyn", "wrong password!!"},
		{"unknown username", "nobody", goodPassword},
		{"empty password", "robyn", ""},
		{"empty username", "", goodPassword},
		{"password too long", "robyn", goodPassword + string(make([]byte, 80))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, store := newTestAuth(t)
			_, err := s.Login(context.Background(), tt.username, tt.password)
			if !errors.Is(err, ErrInvalidCredentials) {
				t.Errorf("error = %v, want ErrInvalidCredentials", err)
			}
			if len(store.created) != 0 {
				t.Error("a session was opened")
			}
		})
	}
}

// A database failure is not reported as "wrong password".
func TestLoginStoreError(t *testing.T) {
	s, store := newTestAuth(t)
	store.getErr = errors.New("db down")
	_, err := s.Login(context.Background(), "robyn", goodPassword)
	if err == nil || errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("error = %v, want an internal error", err)
	}
}

func TestLogout(t *testing.T) {
	s, store := newTestAuth(t)

	if err := s.Logout(context.Background(), ""); err != nil || len(store.deleted) != 0 {
		t.Errorf("empty token: err = %v, deletes = %d; want nothing done", err, len(store.deleted))
	}
	if err := s.Logout(context.Background(), "some-token"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.deleted) != 1 || !bytes.Equal(store.deleted[0], HashToken("some-token")) {
		t.Errorf("deleted = %x, want the hash of the token", store.deleted)
	}
}

func TestDefaultAuthUsesCost12(t *testing.T) {
	s := NewAuthService(nil, time.Hour)
	cost, err := bcrypt.Cost(s.dummyHash)
	if err != nil || cost != 12 {
		t.Errorf("dummy hash cost = %d (err %v), want 12 like real passwords", cost, err)
	}
}

func TestAuthenticate(t *testing.T) {
	s, store := newTestAuth(t)
	robyn := store.admin
	store.sessions = map[string]*models.AdminUser{string(HashToken("good-token")): robyn}

	got, err := s.Authenticate(context.Background(), "good-token")
	if err != nil || got != robyn {
		t.Fatalf("Authenticate = %v, %v; want robyn", got, err)
	}
	if !store.sessionAt.Equal(fixedNow) {
		t.Errorf("checked expiry at %v, want now (%v)", store.sessionAt, fixedNow)
	}

	for _, token := range []string{"", "unknown-token"} {
		if _, err := s.Authenticate(context.Background(), token); !errors.Is(err, models.ErrNotSignedIn) {
			t.Errorf("Authenticate(%q) error = %v, want ErrNotSignedIn", token, err)
		}
	}

	// A database failure is an internal error, not "signed out".
	store.sessionErr = errors.New("db down")
	_, err = s.Authenticate(context.Background(), "good-token")
	if err == nil || errors.Is(err, models.ErrNotSignedIn) {
		t.Errorf("db failure: error = %v, want an internal error", err)
	}
}
