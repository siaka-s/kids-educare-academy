package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeContactStore struct {
	saved *models.ContactMessage
}

func (f *fakeContactStore) CreateContact(_ context.Context, m *models.ContactMessage) error {
	m.ID = 1
	f.saved = m
	return nil
}

func validContactInput() ContactInput {
	return ContactInput{
		Name:    "Jane Doe",
		Email:   "jane@example.com",
		Phone:   "+1 614 779 7283",
		Message: "Do you have openings in March?",
	}
}

func TestContactCreateValid(t *testing.T) {
	store := &fakeContactStore{}
	in := validContactInput()
	got, err := NewContactService(store, nil).Create(context.Background(), in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.saved == nil {
		t.Fatal("message was not saved")
	}
	if got.Phone == nil || *got.Phone != in.Phone || got.Status != models.RequestNew {
		t.Errorf("Phone = %v, Status = %q; want %q and new", got.Phone, got.Status, in.Phone)
	}
}

func TestContactCreateInvalid(t *testing.T) {
	tests := []struct {
		name   string
		change func(*ContactInput)
		field  string
	}{
		{"missing name", func(in *ContactInput) { in.Name = "" }, "name"},
		{"missing email", func(in *ContactInput) { in.Email = "" }, "email"},
		{"invalid email", func(in *ContactInput) { in.Email = "a@b" }, "email"},
		{"missing phone", func(in *ContactInput) { in.Phone = "" }, "phone"},
		{"blank phone", func(in *ContactInput) { in.Phone = "   " }, "phone"},
		{"invalid phone", func(in *ContactInput) { in.Phone = "123" }, "phone"},
		{"missing message", func(in *ContactInput) { in.Message = " " }, "message"},
		{"message too long", func(in *ContactInput) { in.Message = strings.Repeat("a", 2001) }, "message"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeContactStore{}
			in := validContactInput()
			tt.change(&in)

			_, err := NewContactService(store, nil).Create(context.Background(), in)

			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if _, ok := invalid.Fields[tt.field]; !ok {
				t.Errorf("fields = %v, want an error on %q", invalid.Fields, tt.field)
			}
			if store.saved != nil {
				t.Error("an invalid message was saved")
			}
		})
	}
}
