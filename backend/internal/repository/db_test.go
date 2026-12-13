package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// testPool connects to TEST_DATABASE_URL, or skips the test when it is not set.
// It never uses DATABASE_URL, so tests cannot touch the development database.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	_ = godotenv.Load("../../../.env") // repository root, when it exists
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := NewPool(ctx, url)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestNewPoolRejectsBadURL(t *testing.T) {
	_, err := NewPool(context.Background(), "not a url")
	if err == nil {
		t.Fatal("NewPool succeeded with an invalid URL")
	}
}

func TestModelsScanFromPostgres(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	var (
		status      models.TourStatus
		day         models.Date
		message     *string
		confirmedAt *time.Time
	)
	err := pool.QueryRow(ctx,
		`SELECT 'pending'::text, '2027-01-10'::date, NULL::text, NULL::timestamptz`,
	).Scan(&status, &day, &message, &confirmedAt)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if status != models.TourPending || day.String() != "2027-01-10" || message != nil || confirmedAt != nil {
		t.Errorf("got status=%q day=%s message=%v confirmedAt=%v", status, day, message, confirmedAt)
	}

	// A Date sent as a query parameter must be stored as the same day.
	var same bool
	err = pool.QueryRow(ctx, `SELECT $1::date = '2027-01-10'::date`,
		models.NewDate(2027, time.January, 10)).Scan(&same)
	if err != nil || !same {
		t.Errorf("Date parameter: same=%v err=%v", same, err)
	}
}
