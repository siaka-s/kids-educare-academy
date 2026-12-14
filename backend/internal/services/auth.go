package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// ErrInvalidCredentials is returned for a wrong username or a wrong
// password alike: the caller must not learn which accounts exist.
var ErrInvalidCredentials = errors.New("invalid username or password")

// tokenBytes is the size of a session token: 256 random bits, impossible
// to guess.
const tokenBytes = 32

// SessionStore reads admin accounts and manages their sessions.
// The repository implements it.
type SessionStore interface {
	GetAdminByUsername(ctx context.Context, username string) (*models.AdminUser, error)
	CreateSession(ctx context.Context, s *models.AdminSession) error
	DeleteSession(ctx context.Context, tokenHash []byte) error
	DeleteExpiredSessions(ctx context.Context, adminUserID int64, now time.Time) error
	GetSessionAdmin(ctx context.Context, tokenHash []byte, now time.Time) (*models.AdminUser, error)
}

// LoginResult is what a successful login gives the handler.
type LoginResult struct {
	Token     string // goes in the cookie; never stored, never logged
	ExpiresAt time.Time
	Admin     *models.AdminUser
}

// AuthService signs admins in and out.
type AuthService struct {
	store SessionStore
	ttl   time.Duration
	now   func() time.Time
	// dummyHash is checked when the username does not exist, so that a
	// wrong username takes as long as a wrong password.
	dummyHash []byte
}

// NewAuthService returns an AuthService whose sessions last ttl.
func NewAuthService(store SessionStore, ttl time.Duration) *AuthService {
	return newAuthService(store, ttl, bcryptCost)
}

func newAuthService(store SessionStore, ttl time.Duration, cost int) *AuthService {
	dummy, err := bcrypt.GenerateFromPassword([]byte(randomToken()), cost)
	if err != nil {
		panic(fmt.Sprintf("bcrypt dummy hash: %v", err)) // only with an invalid cost
	}
	return &AuthService{store: store, ttl: ttl, now: time.Now, dummyHash: dummy}
}

// Login checks the username and password and opens a new session.
// It returns ErrInvalidCredentials when either is wrong.
func (s *AuthService) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	username = NormalizeUsername(username)

	admin, err := s.store.GetAdminByUsername(ctx, username)
	if errors.Is(err, models.ErrNotFound) {
		// Same work as a real check, then the same answer.
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}

	now := s.now()
	if err := s.store.DeleteExpiredSessions(ctx, admin.ID, now); err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}

	// Always a new token: a session can never be planted in advance.
	token := randomToken()
	session := &models.AdminSession{
		TokenHash:   HashToken(token),
		AdminUserID: admin.ID,
		ExpiresAt:   now.Add(s.ttl),
	}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	return &LoginResult{Token: token, ExpiresAt: session.ExpiresAt, Admin: admin}, nil
}

// Logout deletes the session of this token. An empty or unknown token
// is not an error: the admin is signed out either way.
func (s *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if err := s.store.DeleteSession(ctx, HashToken(token)); err != nil {
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}

// Authenticate returns the admin signed in with this session token.
// It returns models.ErrNotSignedIn when the token is empty, unknown or
// expired. The expiry is fixed at login: using the admin area does not
// extend it, so a stolen cookie cannot be kept alive.
func (s *AuthService) Authenticate(ctx context.Context, token string) (*models.AdminUser, error) {
	if token == "" {
		return nil, models.ErrNotSignedIn
	}
	admin, err := s.store.GetSessionAdmin(ctx, HashToken(token), s.now())
	if errors.Is(err, models.ErrNotFound) {
		return nil, models.ErrNotSignedIn
	}
	if err != nil {
		return nil, fmt.Errorf("authenticate: %w", err)
	}
	return admin, nil
}

// HashToken returns the SHA-256 hash stored in place of a session token.
// A fast hash is enough here: the token is random and 256 bits long, so
// it cannot be guessed from its hash (unlike a password).
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// randomToken returns 32 random bytes, base64url-encoded (43 characters,
// safe in a cookie).
func randomToken() string {
	b := make([]byte, tokenBytes)
	_, _ = rand.Read(b) // crypto/rand.Read never fails (Go 1.24+)
	return base64.RawURLEncoding.EncodeToString(b)
}
