package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeAdminStore struct {
	saved      *models.AdminUser
	createErr  error
	resetUser  string
	resetHash  string
	resetErr   error
	resetCalls int
}

func (f *fakeAdminStore) CreateAdmin(_ context.Context, a *models.AdminUser) error {
	if f.createErr != nil {
		return f.createErr
	}
	a.ID = 1
	f.saved = a
	return nil
}

func (f *fakeAdminStore) SetAdminPassword(_ context.Context, username, hash string) error {
	f.resetCalls++
	f.resetUser, f.resetHash = username, hash
	return f.resetErr
}

// newTestAdminService uses the lowest bcrypt cost, to keep tests fast.
func newTestAdminService(store AdminStore) *AdminService {
	s := NewAdminService(store)
	s.cost = bcrypt.MinCost
	return s
}

const goodPassword = "correct horse battery"

func TestAdminServiceUsesCost12(t *testing.T) {
	if got := NewAdminService(nil).cost; got != 12 {
		t.Errorf("bcrypt cost = %d, want 12", got)
	}
}

func TestCreateAdminStoresOnlyAHash(t *testing.T) {
	store := &fakeAdminStore{}
	admin, err := newTestAdminService(store).CreateAdmin(context.Background(), "  Robyn ", goodPassword)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.saved == nil || admin.Username != "robyn" {
		t.Fatalf("saved = %+v, want username \"robyn\"", store.saved)
	}
	if strings.Contains(admin.PasswordHash, goodPassword) {
		t.Fatal("the password is stored in clear")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(goodPassword)); err != nil {
		t.Errorf("hash does not match the password: %v", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte("wrong password!")) == nil {
		t.Error("hash matches a wrong password")
	}
}

func TestCreateAdminSaltsEachHash(t *testing.T) {
	s := newTestAdminService(&fakeAdminStore{})
	a, _ := s.CreateAdmin(context.Background(), "robyn", goodPassword)
	b, _ := s.CreateAdmin(context.Background(), "quinta", goodPassword)
	if a.PasswordHash == b.PasswordHash {
		t.Error("same password gives the same hash: no salt")
	}
}

func TestCreateAdminInvalid(t *testing.T) {
	tests := []struct {
		name, username, password, field string
	}{
		{"username too short", "ro", goodPassword, "username"},
		{"username too long", strings.Repeat("a", 33), goodPassword, "username"},
		{"username with space", "robyn smith", goodPassword, "username"},
		{"username with @", "robyn@yahoo.com", goodPassword, "username"},
		{"username starting with dot", ".robyn", goodPassword, "username"},
		{"username empty", "   ", goodPassword, "username"},
		{"password too short", "robyn", "short pass", "password"},
		{"password 11 characters", "robyn", "abcdefghijk", "password"},
		{"password too long", "robyn", strings.Repeat("a", 73), "password"},
		{"password leading space", "robyn", " " + goodPassword, "password"},
		{"password trailing space", "robyn", goodPassword + " ", "password"},
		{"password with newline", "robyn", "correct horse\nbattery", "password"},
		{"password empty", "robyn", "", "password"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeAdminStore{}
			_, err := newTestAdminService(store).CreateAdmin(context.Background(), tt.username, tt.password)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if _, ok := invalid.Fields[tt.field]; !ok {
				t.Errorf("fields = %v, want an error on %q", invalid.Fields, tt.field)
			}
			if store.saved != nil {
				t.Error("an invalid account was saved")
			}
		})
	}
}

func TestCreateAdminValidLimits(t *testing.T) {
	tests := []struct{ username, password string }{
		{"rob", strings.Repeat("a", 12)},                   // shortest allowed
		{strings.Repeat("a", 32), strings.Repeat("b", 72)}, // longest allowed
		{"robyn.smith_2-x", "mot de passe très long"},      // accents count as characters
	}
	for _, tt := range tests {
		if _, err := newTestAdminService(&fakeAdminStore{}).CreateAdmin(context.Background(), tt.username, tt.password); err != nil {
			t.Errorf("CreateAdmin(%q, %d chars) = %v, want success", tt.username, len(tt.password), err)
		}
	}
}

func TestCreateAdminUsernameTaken(t *testing.T) {
	store := &fakeAdminStore{createErr: models.ErrUsernameTaken}
	_, err := newTestAdminService(store).CreateAdmin(context.Background(), "robyn", goodPassword)
	if !errors.Is(err, models.ErrUsernameTaken) {
		t.Errorf("error = %v, want ErrUsernameTaken", err)
	}
}

func TestResetPassword(t *testing.T) {
	store := &fakeAdminStore{}
	if err := newTestAdminService(store).ResetPassword(context.Background(), " Robyn", goodPassword); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.resetUser != "robyn" {
		t.Errorf("username = %q, want normalized \"robyn\"", store.resetUser)
	}
	if bcrypt.CompareHashAndPassword([]byte(store.resetHash), []byte(goodPassword)) != nil {
		t.Error("new hash does not match the password")
	}
}

func TestResetPasswordErrors(t *testing.T) {
	// Weak password: refused before touching the database.
	store := &fakeAdminStore{}
	err := newTestAdminService(store).ResetPassword(context.Background(), "robyn", "short")
	var invalid *ValidationError
	if !errors.As(err, &invalid) || store.resetCalls != 0 {
		t.Errorf("weak password: error = %v, store calls = %d", err, store.resetCalls)
	}

	// Unknown account.
	store = &fakeAdminStore{resetErr: models.ErrNotFound}
	err = newTestAdminService(store).ResetPassword(context.Background(), "nobody", goodPassword)
	if !errors.Is(err, models.ErrNotFound) {
		t.Errorf("unknown account: error = %v, want ErrNotFound", err)
	}
}
