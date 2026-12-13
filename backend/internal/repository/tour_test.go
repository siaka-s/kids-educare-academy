package repository

import (
	"context"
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
