package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

type fakeAccounts struct {
	created, reset string // username received
	password       string
	err            error
}

func (f *fakeAccounts) CreateAdmin(_ context.Context, username, password string) (*models.AdminUser, error) {
	f.created, f.password = username, password
	if f.err != nil {
		return nil, f.err
	}
	return &models.AdminUser{ID: 1, Username: username}, nil
}

func (f *fakeAccounts) ResetPassword(_ context.Context, username, password string) error {
	f.reset, f.password = username, password
	return f.err
}

// typed returns a readPassword that answers the given passwords in order.
func typed(passwords ...string) readPassword {
	return func(string) ([]byte, error) {
		if len(passwords) == 0 {
			return nil, errors.New("no more input")
		}
		pw := passwords[0]
		passwords = passwords[1:]
		return []byte(pw), nil
	}
}

func TestCreate(t *testing.T) {
	acc := &fakeAccounts{}
	var out strings.Builder
	err := run(context.Background(), []string{"create", "Robyn"}, typed("correct horse battery", "correct horse battery"), acc, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acc.created != "robyn" || acc.password != "correct horse battery" {
		t.Errorf("CreateAdmin(%q, %q)", acc.created, acc.password)
	}
	if !strings.Contains(out.String(), `"robyn" created`) {
		t.Errorf("output = %q", out.String())
	}
	if strings.Contains(out.String(), "correct horse") {
		t.Error("the password is printed")
	}
}

func TestResetPassword(t *testing.T) {
	acc := &fakeAccounts{}
	var out strings.Builder
	err := run(context.Background(), []string{"reset-password", "robyn"}, typed("a new long password", "a new long password"), acc, &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acc.reset != "robyn" {
		t.Errorf("ResetPassword(%q)", acc.reset)
	}
	if !strings.Contains(out.String(), "signed out") {
		t.Errorf("output = %q", out.String())
	}
}

func TestErrors(t *testing.T) {
	invalid := &services.ValidationError{Fields: map[string]string{"password": "Use at least 12 characters."}}
	tests := []struct {
		name    string
		args    []string
		typed   []string
		err     error
		want    string
		touched bool // whether the account service was called
	}{
		{"no arguments", nil, nil, nil, "usage:", false},
		{"unknown command", []string{"delete", "robyn"}, nil, nil, "usage:", false},
		{"missing username", []string{"create"}, nil, nil, "usage:", false},
		{"passwords differ", []string{"create", "robyn"}, []string{"correct horse battery", "correct horse batterY"}, nil, "different", false},
		{"weak password", []string{"create", "robyn"}, []string{"short", "short"}, invalid, "at least 12", true},
		{"already exists", []string{"create", "robyn"}, []string{"correct horse battery", "correct horse battery"}, models.ErrUsernameTaken, "already exists", true},
		{"unknown account", []string{"reset-password", "nobody"}, []string{"correct horse battery", "correct horse battery"}, models.ErrNotFound, "no account named", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc := &fakeAccounts{err: tt.err}
			var out strings.Builder
			err := run(context.Background(), tt.args, typed(tt.typed...), acc, &out)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
			if touched := acc.created != "" || acc.reset != ""; touched != tt.touched {
				t.Errorf("account service called = %v, want %v", touched, tt.touched)
			}
			if out.Len() != 0 {
				t.Errorf("success message printed on error: %q", out.String())
			}
		})
	}
}
