package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// Password rules. Following current guidance (NIST SP 800-63B), length
// matters and character-type rules ("one digit, one symbol") do not:
// a long passphrase is both stronger and easier to remember.
const (
	MinPasswordLength = 12 // characters
	// MaxPasswordBytes is bcrypt's limit: it ignores (or refuses) anything longer.
	MaxPasswordBytes = 72
	// bcryptCost sets how slow each hash is (2^12 rounds, about a quarter
	// of a second): fine for a login, very slow for someone guessing.
	bcryptCost = 12
)

// usernamePattern: 3 to 32 characters, lowercase letters, digits, ".", "_"
// or "-", starting with a letter or a digit.
var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)

// AdminStore saves admin accounts. The repository implements it.
type AdminStore interface {
	CreateAdmin(ctx context.Context, a *models.AdminUser) error
	SetAdminPassword(ctx context.Context, username, passwordHash string) error
}

// AdminService manages admin accounts.
type AdminService struct {
	store AdminStore
	cost  int // bcrypt cost; lowered in tests to keep them fast
}

// NewAdminService returns an AdminService saving to store.
func NewAdminService(store AdminStore) *AdminService {
	return &AdminService{store: store, cost: bcryptCost}
}

// CreateAdmin validates the username and password, then saves the account
// with a bcrypt hash of the password. The password itself is never stored.
func (s *AdminService) CreateAdmin(ctx context.Context, username, password string) (*models.AdminUser, error) {
	username = NormalizeUsername(username)
	v := newValidator()
	validateUsername(v, username)
	validatePassword(v, password)
	if err := v.err(); err != nil {
		return nil, err
	}

	hash, err := s.hash(password)
	if err != nil {
		return nil, err
	}
	admin := &models.AdminUser{Username: username, PasswordHash: hash}
	if err := s.store.CreateAdmin(ctx, admin); err != nil {
		if errors.Is(err, models.ErrUsernameTaken) {
			return nil, err
		}
		return nil, fmt.Errorf("create admin: %w", err)
	}
	return admin, nil
}

// ResetPassword replaces the password of an existing account and signs
// it out everywhere. It returns models.ErrNotFound for an unknown username.
func (s *AdminService) ResetPassword(ctx context.Context, username, password string) error {
	username = NormalizeUsername(username)
	v := newValidator()
	validatePassword(v, password)
	if err := v.err(); err != nil {
		return err
	}

	hash, err := s.hash(password)
	if err != nil {
		return err
	}
	if err := s.store.SetAdminPassword(ctx, username, hash); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return err
		}
		return fmt.Errorf("reset admin password: %w", err)
	}
	return nil
}

func (s *AdminService) hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// NormalizeUsername trims and lowercases a username: "Robyn " and
// "robyn" are the same account.
func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func validateUsername(v *validator, username string) {
	if !usernamePattern.MatchString(username) {
		v.add("username", "Use 3 to 32 characters: lowercase letters, digits, \".\", \"_\" or \"-\".")
	}
}

func validatePassword(v *validator, password string) {
	switch {
	case utf8.RuneCountInString(password) < MinPasswordLength:
		v.add("password", fmt.Sprintf("Use at least %d characters.", MinPasswordLength))
	case len(password) > MaxPasswordBytes:
		v.add("password", fmt.Sprintf("Use at most %d characters (fewer with accented letters).", MaxPasswordBytes))
	case strings.TrimSpace(password) != password:
		v.add("password", "The password cannot start or end with a space.")
	case strings.IndexFunc(password, unicode.IsControl) >= 0:
		v.add("password", "The password cannot contain special control characters.")
	}
}
