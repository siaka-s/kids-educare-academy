package repository

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"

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
	lockTestDB(t, pool)
	migrateTestDB(t, url)
	return pool
}

// testDBLock is shared by every package whose tests use the test
// database (see handlers/e2e_test.go): go test runs packages in parallel,
// and they must not empty the same tables at the same time.
const testDBLock = 20261213

// lockTestDB holds a PostgreSQL advisory lock until the test ends.
// It locks no table: it only makes these tests wait for each other.
func lockTestDB(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	conn, err := pool.Acquire(context.Background())
	if err != nil {
		t.Fatalf("acquire connection: %v", err)
	}
	if _, err := conn.Exec(context.Background(), "SELECT pg_advisory_lock($1)", testDBLock); err != nil {
		conn.Release()
		t.Fatalf("lock test database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", testDBLock)
		conn.Release()
	})
}

// migrateTestDB applies every migration to the test database.
func migrateTestDB(t *testing.T, url string) {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer db.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("../../migrations"))
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	if _, err := provider.Up(context.Background()); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
}

// truncate empties tables at the end of a test.
func truncate(t *testing.T, pool *pgxpool.Pool, tables ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, table := range tables {
			if _, err := pool.Exec(context.Background(), "TRUNCATE "+table); err != nil {
				t.Errorf("truncate %s: %v", table, err)
			}
		}
	})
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
