package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

func TestListAndSetEnrollmentStatus(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "enrollment_inquiries")
	repo := NewEnrollmentRepository(pool)
	ctx := context.Background()

	ids := make([]int64, 3)
	for i := range ids {
		e := &models.EnrollmentInquiry{
			ParentName: "Parent", Email: "p@example.com", Phone: "6147797283",
			ChildFirstName: "Emma", ChildAgeMonths: 14, Program: models.ProgramToddler,
			DesiredStartDate: models.NewDate(2027, time.March, 1),
		}
		if err := repo.CreateEnrollment(ctx, e); err != nil {
			t.Fatalf("CreateEnrollment: %v", err)
		}
		ids[i] = e.ID
		if _, err := pool.Exec(ctx, `UPDATE enrollment_inquiries SET created_at = $2 WHERE id = $1`,
			e.ID, time.Now().Add(time.Duration(i-10)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	// Newest first, paginated, every field read back.
	page, total, err := repo.ListEnrollments(ctx, "", 2, 0)
	if err != nil {
		t.Fatalf("ListEnrollments: %v", err)
	}
	if total != 3 || len(page) != 2 || page[0].ID != ids[2] || page[1].ID != ids[1] {
		t.Fatalf("page = %+v, total %d; want ids %d, %d of 3", page, total, ids[2], ids[1])
	}
	if e := page[0]; e.ChildFirstName != "Emma" || e.ChildAgeMonths != 14 || e.Program != models.ProgramToddler ||
		e.DesiredStartDate.String() != "2027-03-01" || e.Message != nil || e.Status != models.RequestNew {
		t.Errorf("read back %+v", e)
	}

	// Handled, then new again.
	handled, err := repo.SetEnrollmentStatus(ctx, ids[0], models.RequestHandled)
	if err != nil || handled.Status != models.RequestHandled || handled.ChildFirstName != "Emma" {
		t.Fatalf("handled = %+v, %v", handled, err)
	}
	if !handled.UpdatedAt.After(handled.CreatedAt) {
		t.Error("updated_at not refreshed by the trigger")
	}
	if _, total, _ := repo.ListEnrollments(ctx, models.RequestNew, 50, 0); total != 2 {
		t.Errorf("new = %d, want 2", total)
	}
	if list, total, _ := repo.ListEnrollments(ctx, models.RequestHandled, 50, 0); total != 1 || list[0].ID != ids[0] {
		t.Errorf("handled list = %+v, total %d", list, total)
	}
	if back, err := repo.SetEnrollmentStatus(ctx, ids[0], models.RequestNew); err != nil || back.Status != models.RequestNew {
		t.Errorf("back to new = %+v, %v", back, err)
	}

	if _, err := repo.SetEnrollmentStatus(ctx, 999999, models.RequestHandled); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("unknown id: error = %v, want ErrNotFound", err)
	}
	// The database itself refuses an unknown status.
	if _, err := repo.SetEnrollmentStatus(ctx, ids[0], "done"); err == nil {
		t.Error("unknown status accepted by the database")
	}
}

func TestListAndSetContactStatus(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "contact_messages")
	repo := NewContactRepository(pool)
	ctx := context.Background()

	phone := "614-779-7283"
	ids := make([]int64, 2)
	for i, p := range []*string{&phone, nil} {
		m := &models.ContactMessage{Name: "Jane", Email: "jane@example.com", Phone: p, Message: "Hello"}
		if err := repo.CreateContact(ctx, m); err != nil {
			t.Fatalf("CreateContact: %v", err)
		}
		ids[i] = m.ID
		if _, err := pool.Exec(ctx, `UPDATE contact_messages SET created_at = $2 WHERE id = $1`,
			m.ID, time.Now().Add(time.Duration(i-10)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	list, total, err := repo.ListContacts(ctx, "", 50, 0)
	if err != nil {
		t.Fatalf("ListContacts: %v", err)
	}
	if total != 2 || len(list) != 2 || list[0].ID != ids[1] || list[0].Phone != nil ||
		list[1].Phone == nil || *list[1].Phone != phone || list[1].Message != "Hello" {
		t.Fatalf("list = %+v, total %d", list, total)
	}

	handled, err := repo.SetContactStatus(ctx, ids[1], models.RequestHandled)
	if err != nil || handled.Status != models.RequestHandled || handled.Name != "Jane" {
		t.Fatalf("handled = %+v, %v", handled, err)
	}
	if none, total, err := repo.ListContacts(ctx, models.RequestNew, 50, 1); err != nil || total != 1 || none == nil || len(none) != 0 {
		t.Errorf("new, offset 1 = %v, total %d, err %v; want an empty, non-nil page of 1", none, total, err)
	}

	if _, err := repo.SetContactStatus(ctx, 999999, models.RequestHandled); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("unknown id: error = %v, want ErrNotFound", err)
	}
}

func TestDeleteRequests(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "tour_requests", "enrollment_inquiries", "contact_messages")
	ctx := context.Background()
	tours := NewTourRepository(pool)
	enrollments := NewEnrollmentRepository(pool)
	contacts := NewContactRepository(pool)

	// Two of each: one is deleted, the other must stay.
	var tourIDs, enrollmentIDs, contactIDs [2]int64
	for i := range 2 {
		tr := &models.TourRequest{ParentName: "Jane", Email: "j@example.com", Phone: "6147797283",
			PreferredDate: models.NewDate(2027, time.January, 15), PreferredTime: models.TimeMorning}
		if err := tours.CreateTour(ctx, tr); err != nil {
			t.Fatal(err)
		}
		e := &models.EnrollmentInquiry{ParentName: "Jane", Email: "j@example.com", Phone: "6147797283",
			ChildFirstName: "Emma", ChildAgeMonths: 14, Program: models.ProgramToddler,
			DesiredStartDate: models.NewDate(2027, time.March, 1)}
		if err := enrollments.CreateEnrollment(ctx, e); err != nil {
			t.Fatal(err)
		}
		m := &models.ContactMessage{Name: "Jane", Email: "j@example.com", Message: "Hello"}
		if err := contacts.CreateContact(ctx, m); err != nil {
			t.Fatal(err)
		}
		tourIDs[i], enrollmentIDs[i], contactIDs[i] = tr.ID, e.ID, m.ID
	}

	for _, tt := range []struct {
		table string
		ids   [2]int64
		del   func(context.Context, int64) error
	}{
		{"tour_requests", tourIDs, tours.DeleteTour},
		{"enrollment_inquiries", enrollmentIDs, enrollments.DeleteEnrollment},
		{"contact_messages", contactIDs, contacts.DeleteContact},
	} {
		if err := tt.del(ctx, tt.ids[0]); err != nil {
			t.Fatalf("%s: delete: %v", tt.table, err)
		}
		var left []int64
		rows, _ := pool.Query(ctx, `SELECT id FROM `+tt.table)
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			left = append(left, id)
		}
		if len(left) != 1 || left[0] != tt.ids[1] {
			t.Errorf("%s: rows left = %v, want only %d", tt.table, left, tt.ids[1])
		}
		// Twice, or an unknown id: not found.
		if err := tt.del(ctx, tt.ids[0]); !errors.Is(err, models.ErrNotFound) {
			t.Errorf("%s: second delete: error = %v, want ErrNotFound", tt.table, err)
		}
	}
}
