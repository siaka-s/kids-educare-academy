package repository

import (
	"context"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

func TestCreateEnrollment(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "enrollment_inquiries")
	ctx := context.Background()

	e := &models.EnrollmentInquiry{
		ParentName: "Jane Doe", Email: "jane@example.com", Phone: "614-779-7283",
		ChildFirstName: "Emma", ChildAgeMonths: 14, Program: models.ProgramInfant,
		DesiredStartDate: models.NewDate(2027, time.March, 1),
	}
	if err := NewEnrollmentRepository(pool).CreateEnrollment(ctx, e); err != nil {
		t.Fatalf("CreateEnrollment: %v", err)
	}
	if e.ID == 0 || e.Status != models.RequestNew {
		t.Errorf("ID = %d, Status = %q; want an ID and new", e.ID, e.Status)
	}

	var (
		age     int
		program models.Program
		start   models.Date
		noMsg   bool
	)
	err := pool.QueryRow(ctx,
		`SELECT child_age_months, program, desired_start_date, message IS NULL FROM enrollment_inquiries WHERE id = $1`,
		e.ID).Scan(&age, &program, &start, &noMsg)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if age != 14 || program != models.ProgramInfant || start.String() != "2027-03-01" || !noMsg {
		t.Errorf("stored age=%d program=%s start=%s messageNull=%v", age, program, start, noMsg)
	}
}

func TestCreateContact(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "contact_messages")
	ctx := context.Background()
	repo := NewContactRepository(pool)

	phone := "614-779-7283"
	withPhone := &models.ContactMessage{Name: "Jane", Email: "jane@example.com", Phone: &phone, Message: "Hello"}
	withoutPhone := &models.ContactMessage{Name: "John", Email: "john@example.com", Message: "Hi"}

	for _, m := range []*models.ContactMessage{withPhone, withoutPhone} {
		if err := repo.CreateContact(ctx, m); err != nil {
			t.Fatalf("CreateContact: %v", err)
		}
		if m.ID == 0 || m.Status != models.RequestNew {
			t.Errorf("ID = %d, Status = %q; want an ID and new", m.ID, m.Status)
		}
	}

	var stored *string
	if err := pool.QueryRow(ctx, `SELECT phone FROM contact_messages WHERE id = $1`, withoutPhone.ID).Scan(&stored); err != nil || stored != nil {
		t.Errorf("phone = %v (err %v), want NULL", stored, err)
	}
}
