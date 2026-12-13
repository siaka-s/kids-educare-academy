package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeEnrollmentStore struct {
	saved *models.EnrollmentInquiry
}

func (f *fakeEnrollmentStore) CreateEnrollment(_ context.Context, e *models.EnrollmentInquiry) error {
	e.ID = 1
	f.saved = e
	return nil
}

func newTestEnrollmentService(store EnrollmentStore) *EnrollmentService {
	s := NewEnrollmentService(store, nil)
	s.now = func() time.Time { return fixedNow }
	return s
}

func intPtr(n int) *int { return &n }

func validEnrollmentInput() EnrollmentInput {
	return EnrollmentInput{
		ParentName:       "Jane Doe",
		Email:            "jane@example.com",
		Phone:            "614-779-7283",
		ChildFirstName:   " Emma ",
		ChildAgeMonths:   intPtr(14),
		Program:          "infant",
		DesiredStartDate: "2027-03-01",
	}
}

func TestEnrollmentCreateValid(t *testing.T) {
	store := &fakeEnrollmentStore{}
	got, err := newTestEnrollmentService(store).Create(context.Background(), validEnrollmentInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.saved == nil {
		t.Fatal("inquiry was not saved")
	}
	if got.ChildFirstName != "Emma" || got.ChildAgeMonths != 14 || got.Program != models.ProgramInfant {
		t.Errorf("got %+v", got)
	}
	if got.Status != models.RequestNew || got.Message != nil {
		t.Errorf("Status = %q, Message = %v; want new and nil", got.Status, got.Message)
	}
}

func TestEnrollmentAgeZeroIsValid(t *testing.T) {
	in := validEnrollmentInput()
	in.ChildAgeMonths = intPtr(0) // a newborn
	if _, err := newTestEnrollmentService(&fakeEnrollmentStore{}).Create(context.Background(), in); err != nil {
		t.Fatalf("age 0: unexpected error %v", err)
	}
}

func TestEnrollmentCreateInvalid(t *testing.T) {
	tests := []struct {
		name   string
		change func(*EnrollmentInput)
		field  string
	}{
		{"missing parent name", func(in *EnrollmentInput) { in.ParentName = "" }, "parent_name"},
		{"invalid email", func(in *EnrollmentInput) { in.Email = "jane" }, "email"},
		{"missing phone", func(in *EnrollmentInput) { in.Phone = "" }, "phone"},
		{"missing child name", func(in *EnrollmentInput) { in.ChildFirstName = "  " }, "child_first_name"},
		{"child name too long", func(in *EnrollmentInput) { in.ChildFirstName = strings.Repeat("a", 51) }, "child_first_name"},
		{"missing age", func(in *EnrollmentInput) { in.ChildAgeMonths = nil }, "child_age_months"},
		{"negative age", func(in *EnrollmentInput) { in.ChildAgeMonths = intPtr(-1) }, "child_age_months"},
		{"age over 18 years", func(in *EnrollmentInput) { in.ChildAgeMonths = intPtr(217) }, "child_age_months"},
		{"missing program", func(in *EnrollmentInput) { in.Program = "" }, "program"},
		{"unknown program", func(in *EnrollmentInput) { in.Program = "college" }, "program"},
		{"missing start date", func(in *EnrollmentInput) { in.DesiredStartDate = "" }, "desired_start_date"},
		{"start date in the past", func(in *EnrollmentInput) { in.DesiredStartDate = "2026-12-31" }, "desired_start_date"},
		{"start date over 2 years", func(in *EnrollmentInput) { in.DesiredStartDate = "2029-01-11" }, "desired_start_date"},
		{"message too long", func(in *EnrollmentInput) { in.Message = strings.Repeat("a", 1001) }, "message"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeEnrollmentStore{}
			in := validEnrollmentInput()
			tt.change(&in)

			_, err := newTestEnrollmentService(store).Create(context.Background(), in)

			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if _, ok := invalid.Fields[tt.field]; !ok {
				t.Errorf("fields = %v, want an error on %q", invalid.Fields, tt.field)
			}
			if store.saved != nil {
				t.Error("an invalid inquiry was saved")
			}
		})
	}
}
