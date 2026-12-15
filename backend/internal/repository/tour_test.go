package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

func TestCreateTour(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "tour_requests")
	repo := NewTourRepository(pool)
	ctx := context.Background()

	message := "Two kids"
	tour := &models.TourRequest{
		ParentName:    "Jane Doe",
		Email:         "jane@example.com",
		Phone:         "614-779-7283",
		PreferredDate: models.NewDate(2027, time.January, 15),
		PreferredTime: models.TimeMorning,
		Message:       &message,
	}

	if err := repo.CreateTour(ctx, tour); err != nil {
		t.Fatalf("CreateTour: %v", err)
	}
	if tour.ID == 0 || tour.CreatedAt.IsZero() {
		t.Errorf("ID and CreatedAt must be filled in, got %d and %v", tour.ID, tour.CreatedAt)
	}
	if tour.Status != models.TourPending {
		t.Errorf("Status = %q, want pending (database default)", tour.Status)
	}

	// Read the row back to check every column was stored as sent.
	var (
		date    models.Date
		pref    models.PreferredTime
		msg     *string
		confirm *time.Time
	)
	err := pool.QueryRow(ctx,
		`SELECT preferred_date, preferred_time, message, confirmed_at FROM tour_requests WHERE id = $1`,
		tour.ID).Scan(&date, &pref, &msg, &confirm)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if date.String() != "2027-01-15" || pref != models.TimeMorning || msg == nil || *msg != message || confirm != nil {
		t.Errorf("stored date=%s time=%s message=%v confirmed_at=%v", date, pref, msg, confirm)
	}
}

func TestCreateTourNullMessage(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "tour_requests")

	tour := &models.TourRequest{
		ParentName: "Jane", Email: "jane@example.com", Phone: "6147797283",
		PreferredDate: models.NewDate(2027, time.January, 15), PreferredTime: models.TimeNoPreference,
	}
	if err := NewTourRepository(pool).CreateTour(context.Background(), tour); err != nil {
		t.Fatalf("CreateTour: %v", err)
	}
	var isNull bool
	if err := pool.QueryRow(context.Background(),
		`SELECT message IS NULL FROM tour_requests WHERE id = $1`, tour.ID).Scan(&isNull); err != nil || !isNull {
		t.Errorf("message IS NULL = %v (err %v), want true", isNull, err)
	}
}

func TestListAndDecideTours(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "tour_requests")
	repo := NewTourRepository(pool)
	ctx := context.Background()

	// Five requests, created one minute apart in the past (oldest first).
	ids := make([]int64, 5)
	for i := range ids {
		tour := &models.TourRequest{
			ParentName: "Parent", Email: "p@example.com", Phone: "6147797283",
			PreferredDate: models.NewDate(2027, time.January, 15), PreferredTime: models.TimeNoPreference,
		}
		if err := repo.CreateTour(ctx, tour); err != nil {
			t.Fatalf("CreateTour: %v", err)
		}
		ids[i] = tour.ID
		if _, err := pool.Exec(ctx, `UPDATE tour_requests SET created_at = $2 WHERE id = $1`,
			tour.ID, time.Now().Add(time.Duration(i-10)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}

	// All, newest first, paginated.
	page, total, err := repo.ListTours(ctx, "", 2, 1)
	if err != nil {
		t.Fatalf("ListTours: %v", err)
	}
	if total != 5 || len(page) != 2 || page[0].ID != ids[3] || page[1].ID != ids[2] {
		t.Errorf("page = %d items (%v), total %d; want ids %d, %d of 5", len(page), tourIDs(page), total, ids[3], ids[2])
	}

	// Confirm one, decline another.
	at := time.Date(2027, 1, 15, 15, 30, 0, 0, time.UTC)
	confirmed, err := repo.DecideTour(ctx, ids[0], models.TourConfirmed, &at)
	if err != nil {
		t.Fatalf("DecideTour confirm: %v", err)
	}
	if confirmed.Status != models.TourConfirmed || confirmed.ConfirmedAt == nil || !confirmed.ConfirmedAt.Equal(at) || confirmed.ParentName != "Parent" {
		t.Errorf("confirmed = %+v", confirmed)
	}
	if !confirmed.UpdatedAt.After(confirmed.CreatedAt) {
		t.Error("updated_at not refreshed by the trigger")
	}
	// Declining a confirmed tour clears its date.
	declined, err := repo.DecideTour(ctx, ids[0], models.TourDeclined, nil)
	if err != nil || declined.Status != models.TourDeclined || declined.ConfirmedAt != nil {
		t.Errorf("declined = %+v, %v", declined, err)
	}

	// Filter by status.
	pending, total, err := repo.ListTours(ctx, models.TourPending, 50, 0)
	if err != nil || total != 4 || len(pending) != 4 {
		t.Errorf("pending = %d items, total %d, err %v; want 4", len(pending), total, err)
	}
	none, total, err := repo.ListTours(ctx, models.TourConfirmed, 50, 0)
	if err != nil || total != 0 || none == nil || len(none) != 0 {
		t.Errorf("confirmed = %v, total %d, err %v; want an empty, non-nil list", none, total, err)
	}

	// Unknown ID.
	if _, err := repo.DecideTour(ctx, 999999, models.TourDeclined, nil); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("unknown id: error = %v, want ErrNotFound", err)
	}
	// The database refuses "confirmed" without a date.
	if _, err := repo.DecideTour(ctx, ids[1], models.TourConfirmed, nil); err == nil {
		t.Error("confirmed without a date accepted by the database")
	}
}

func tourIDs(tours []models.TourRequest) []int64 {
	out := make([]int64, len(tours))
	for i, t := range tours {
		out[i] = t.ID
	}
	return out
}

func TestListToursReceivedBetween(t *testing.T) {
	pool := testPool(t)
	truncate(t, pool, "tour_requests")
	repo := NewTourRepository(pool)
	ctx := context.Background()

	from := time.Date(2026, time.December, 1, 5, 0, 0, 0, time.UTC)
	to := time.Date(2027, time.January, 1, 5, 0, 0, 0, time.UTC)
	ids := map[string]int64{}
	for name, at := range map[string]time.Time{
		"before": from.Add(-time.Second),
		"first":  from,
		"last":   to.Add(-time.Second),
		"after":  to,
	} {
		tr := &models.TourRequest{ParentName: name, Email: "p@example.com", Phone: "6147797283",
			PreferredDate: models.NewDate(2027, time.January, 15), PreferredTime: models.TimeMorning}
		if err := repo.CreateTour(ctx, tr); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `UPDATE tour_requests SET created_at = $2 WHERE id = $1`, tr.ID, at); err != nil {
			t.Fatal(err)
		}
		ids[name] = tr.ID
	}
	if _, err := repo.DecideTour(ctx, ids["last"], models.TourDeclined, nil); err != nil {
		t.Fatal(err)
	}

	got, err := repo.ListToursReceivedBetween(ctx, from, to)
	if err != nil {
		t.Fatalf("ListToursReceivedBetween: %v", err)
	}
	// Start included, end excluded, oldest first, every status.
	if len(got) != 2 || got[0].ID != ids["first"] || got[1].ID != ids["last"] || got[1].Status != models.TourDeclined {
		t.Errorf("got %+v; want first then last (declined)", got)
	}

	if none, err := repo.ListToursReceivedBetween(ctx, to.AddDate(1, 0, 0), to.AddDate(1, 1, 0)); err != nil || none == nil || len(none) != 0 {
		t.Errorf("empty period = %v, %v; want an empty, non-nil list", none, err)
	}
}
