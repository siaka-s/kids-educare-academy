package handlers

// End-to-end tests of the public API: real router and middlewares, real
// services, real repositories and the test database. Only the e-mail
// sender is fake. They are skipped when TEST_DATABASE_URL is not set.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"

	"github.com/siaka-s/kids-educare-academy/backend/internal/mail"
	"github.com/siaka-s/kids-educare-academy/backend/internal/repository"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// testDBLock is the advisory lock shared with repository/db_test.go:
// tests of both packages use the same tables and must not run together.
const testDBLock = 20261213

var publicTables = []string{"tour_requests", "enrollment_inquiries", "contact_messages", "reviews"}

// recordingSender keeps the e-mails in memory.
type recordingSender struct {
	mu   sync.Mutex
	sent []mail.Message
}

func (s *recordingSender) Send(_ context.Context, msg mail.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, msg)
	return nil
}

func (s *recordingSender) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sent)
}

// api is the whole public API wired as in main.go, on the test database.
type api struct {
	t      *testing.T
	pool   *pgxpool.Pool
	router *gin.Engine
	mails  *recordingSender
	ip     int // each request gets its own IP, so the rate limit never interferes
}

func newAPI(t *testing.T) *api {
	t.Helper()
	_ = godotenv.Load("../../../.env") // repository root, when it exists
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := repository.NewPool(ctx, url)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close)

	// Wait for the other packages' database tests, then hold the lock.
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire connection: %v", err)
	}
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", testDBLock); err != nil {
		conn.Release()
		t.Fatalf("lock test database: %v", err)
	}
	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", testDBLock)
		conn.Release()
	})

	migrate(t, url)
	// Start empty and leave empty (cleanups run in reverse order: the
	// tables are emptied before the lock is released).
	emptyTables(t, pool)
	t.Cleanup(func() { emptyTables(t, pool) })

	mails := &recordingSender{}
	notify := services.NewNotifications(mails, []string{"owner1@example.com", "owner2@example.com"})
	gin.SetMode(gin.TestMode)
	router := NewRouter(Dependencies{
		DB:          pool,
		Tours:       services.NewTourService(repository.NewTourRepository(pool), notify),
		Enrollments: services.NewEnrollmentService(repository.NewEnrollmentRepository(pool), notify),
		Contacts:    services.NewContactService(repository.NewContactRepository(pool), notify),
		Reviews:     services.NewReviewService(repository.NewReviewRepository(pool), notify),
	}, Options{AllowedOrigins: []string{"http://localhost:3000"}})

	return &api{t: t, pool: pool, router: router, mails: mails}
}

func migrate(t *testing.T, url string) {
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

func emptyTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	sql := "TRUNCATE " + strings.Join(publicTables, ", ") + " RESTART IDENTITY"
	if _, err := pool.Exec(context.Background(), sql); err != nil {
		t.Fatalf("empty tables: %v", err)
	}
}

// do sends a request from the site (Origin http://localhost:3000).
func (a *api) do(method, path, body string) *httptest.ResponseRecorder {
	a.t.Helper()
	a.ip++
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = fmt.Sprintf("192.0.2.%d:1234", a.ip)
	req.Header.Set("Origin", "http://localhost:3000")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

// rows counts the rows of a table.
func (a *api) rows(table string) int {
	a.t.Helper()
	var n int
	if err := a.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		a.t.Fatalf("count %s: %v", table, err)
	}
	return n
}

// totalRows counts the rows of every public table.
func (a *api) totalRows() int {
	n := 0
	for _, table := range publicTables {
		n += a.rows(table)
	}
	return n
}

func wantCode(t *testing.T, rec *httptest.ResponseRecorder, code int) {
	t.Helper()
	if rec.Code != code {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, code, rec.Body.String())
	}
}

// inDays returns the date n days from today, in Ohio, as "YYYY-MM-DD".
func inDays(n int) string {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return time.Now().In(loc).AddDate(0, 0, n).Format(time.DateOnly)
}

func TestE2EHealth(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/api/v1/health", "")
	wantCode(t, rec, http.StatusOK)
	if got := strings.TrimSpace(rec.Body.String()); got != `{"database":"up","status":"ok"}` {
		t.Errorf("health body = %s", rec.Body.String())
	}
}

func TestE2ETourRequest(t *testing.T) {
	a := newAPI(t)
	day := inDays(10)

	rec := a.do(http.MethodPost, "/api/v1/tours", `{
		"parent_name": "  Jane Doe  ", "email": "jane@example.com", "phone": "(614) 779-7283",
		"preferred_date": "`+day+`", "preferred_time": "afternoon", "message": "Two kids."}`)
	wantCode(t, rec, http.StatusCreated)
	if strings.TrimSpace(rec.Body.String()) != `{"status":"received"}` {
		t.Errorf("body = %s, want only the status (no ID, no data)", rec.Body.String())
	}

	var (
		name, status, preferredTime, gotDay string
		message                             *string
		confirmedAt                         *time.Time
	)
	err := a.pool.QueryRow(context.Background(), `
		SELECT parent_name, status, preferred_time, preferred_date::text, message, confirmed_at
		FROM tour_requests`).Scan(&name, &status, &preferredTime, &gotDay, &message, &confirmedAt)
	if err != nil {
		t.Fatalf("read saved tour: %v", err)
	}
	if name != "Jane Doe" || status != "pending" || preferredTime != "afternoon" || gotDay != day {
		t.Errorf("saved = %q %q %q %q", name, status, preferredTime, gotDay)
	}
	if message == nil || *message != "Two kids." {
		t.Errorf("message = %v", message)
	}
	// Business rule 1: never booked automatically.
	if confirmedAt != nil {
		t.Errorf("confirmed_at = %v, want NULL until the owner confirms", confirmedAt)
	}
	if n := a.mails.count(); n != 2 {
		t.Errorf("sent %d e-mails, want 2 (owner + parent)", n)
	}
}

func TestE2EEnrollmentInquiry(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/api/v1/enrollments", `{
		"parent_name": "Jane Doe", "email": "jane@example.com", "phone": "6147797283",
		"child_first_name": "Lily", "child_age_months": 0, "program": "infant",
		"desired_start_date": "`+inDays(60)+`"}`)
	wantCode(t, rec, http.StatusCreated)

	var (
		child, program, status string
		age                    int
		message                *string
	)
	err := a.pool.QueryRow(context.Background(), `
		SELECT child_first_name, child_age_months, program, status, message
		FROM enrollment_inquiries`).Scan(&child, &age, &program, &status, &message)
	if err != nil {
		t.Fatalf("read saved inquiry: %v", err)
	}
	// Age 0 (a newborn) is a valid age, not a missing one.
	if child != "Lily" || age != 0 || program != "infant" || status != "new" || message != nil {
		t.Errorf("saved = %q %d %q %q %v", child, age, program, status, message)
	}
	if n := a.mails.count(); n != 2 {
		t.Errorf("sent %d e-mails, want 2", n)
	}
}

func TestE2EContactMessage(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/api/v1/contact",
		`{"name": "Jane Doe", "email": "jane@example.com", "message": "Do you have openings?"}`)
	wantCode(t, rec, http.StatusCreated)

	var (
		status string
		phone  *string
	)
	if err := a.pool.QueryRow(context.Background(),
		`SELECT status, phone FROM contact_messages`).Scan(&status, &phone); err != nil {
		t.Fatalf("read saved message: %v", err)
	}
	if status != "new" || phone != nil {
		t.Errorf("saved status = %q, phone = %v; want new and NULL", status, phone)
	}
	if n := a.mails.count(); n != 2 {
		t.Errorf("sent %d e-mails, want 2", n)
	}
}

// Business rule 2: a new review is pending and does not appear on the site.
func TestE2ENewReviewIsNotPublished(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/api/v1/reviews",
		`{"author_name": "Jane D.", "rating": 5, "comment": "Wonderful teachers."}`)
	wantCode(t, rec, http.StatusCreated)

	var status string
	if err := a.pool.QueryRow(context.Background(), `SELECT status FROM reviews`).Scan(&status); err != nil {
		t.Fatalf("read saved review: %v", err)
	}
	if status != "pending" {
		t.Errorf("status = %q, want pending", status)
	}
	if n := a.mails.count(); n != 1 {
		t.Errorf("sent %d e-mails, want 1 (owner only)", n)
	}

	rec = a.do(http.MethodGet, "/api/v1/reviews", "")
	wantCode(t, rec, http.StatusOK)
	if got := strings.TrimSpace(rec.Body.String()); got != `{"reviews":[],"count":0,"average_rating":0}` {
		t.Errorf("GET /reviews = %s, want an empty list", got)
	}
}

func TestE2EListOnlyApprovedReviews(t *testing.T) {
	a := newAPI(t)
	_, err := a.pool.Exec(context.Background(), `
		INSERT INTO reviews (author_name, rating, comment, status) VALUES
		('Approved A', 5, 'Great', 'approved'),
		('Pending',    1, 'Bad',   'pending'),
		('Rejected',   1, 'Spam',  'rejected'),
		('Approved B', 4, 'Good',  'approved')`)
	if err != nil {
		t.Fatalf("insert reviews: %v", err)
	}

	rec := a.do(http.MethodGet, "/api/v1/reviews", "")
	wantCode(t, rec, http.StatusOK)

	var got struct {
		Reviews []map[string]any `json:"reviews"`
		Count   int              `json:"count"`
		Average float64          `json:"average_rating"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Count != 2 || got.Average != 4.5 || len(got.Reviews) != 2 {
		t.Fatalf("got %d reviews, count %d, average %v; want 2, 2, 4.5", len(got.Reviews), got.Count, got.Average)
	}
	for _, r := range got.Reviews {
		if name := r["author_name"]; name != "Approved A" && name != "Approved B" {
			t.Errorf("unapproved review published: %v", r)
		}
		// Only public fields: no id, status or exact timestamps.
		for _, hidden := range []string{"id", "status", "created_at", "updated_at"} {
			if _, ok := r[hidden]; ok {
				t.Errorf("public review exposes %q: %v", hidden, r)
			}
		}
	}
}

// Invalid requests, spam and cross-site requests: nothing is saved and
// no e-mail is sent.
func TestE2ERefusedRequestsSaveNothing(t *testing.T) {
	a := newAPI(t)
	past := inDays(-1)

	tests := []struct {
		name, path, body string
		code             int
		field            string // expected field error, for 400
	}{
		{"tour in the past", "/api/v1/tours",
			`{"parent_name":"Jane","email":"jane@example.com","phone":"6147797283","preferred_date":"` + past + `","preferred_time":"morning"}`,
			http.StatusBadRequest, "preferred_date"},
		{"tour bad preferred time", "/api/v1/tours",
			`{"parent_name":"Jane","email":"jane@example.com","phone":"6147797283","preferred_date":"` + inDays(5) + `","preferred_time":"night"}`,
			http.StatusBadRequest, "preferred_time"},
		{"enrollment unknown program", "/api/v1/enrollments",
			`{"parent_name":"Jane","email":"jane@example.com","phone":"6147797283","child_first_name":"Lily","child_age_months":14,"program":"college","desired_start_date":"` + inDays(30) + `"}`,
			http.StatusBadRequest, "program"},
		{"enrollment age too high", "/api/v1/enrollments",
			`{"parent_name":"Jane","email":"jane@example.com","phone":"6147797283","child_first_name":"Lily","child_age_months":500,"program":"toddler","desired_start_date":"` + inDays(30) + `"}`,
			http.StatusBadRequest, "child_age_months"},
		{"contact bad email", "/api/v1/contact",
			`{"name":"Jane","email":"jane@","message":"Hello there"}`,
			http.StatusBadRequest, "email"},
		{"contact name on two lines", "/api/v1/contact",
			`{"name":"Jane\nBcc: victim@example.com","email":"jane@example.com","message":"Hello there"}`,
			http.StatusBadRequest, "name"},
		{"review rating 6", "/api/v1/reviews",
			`{"author_name":"Jane","rating":6,"comment":"Great place"}`,
			http.StatusBadRequest, "rating"},
		{"honeypot filled", "/api/v1/contact",
			`{"name":"Bot","email":"bot@example.com","message":"Buy now","website":"http://spam.example"}`,
			http.StatusCreated, ""},
		{"unknown field type", "/api/v1/reviews",
			`{"author_name":"Jane","rating":"five","comment":"Great place"}`,
			http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := a.do(http.MethodPost, tt.path, tt.body)
			wantCode(t, rec, tt.code)
			if tt.field != "" {
				var body struct {
					Fields map[string]string `json:"fields"`
				}
				_ = json.Unmarshal(rec.Body.Bytes(), &body)
				if body.Fields[tt.field] == "" {
					t.Errorf("fields = %v, want a message for %q", body.Fields, tt.field)
				}
			}
		})
	}

	// A form posted from another site (CSRF attempt).
	req := httptest.NewRequest(http.MethodPost, "/api/v1/contact",
		strings.NewReader(`{"name":"Jane","email":"jane@example.com","message":"Hello there"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	wantCode(t, rec, http.StatusForbidden)

	if n := a.totalRows(); n != 0 {
		t.Errorf("%d rows saved by refused requests, want 0", n)
	}
	if n := a.mails.count(); n != 0 {
		t.Errorf("%d e-mails sent for refused requests, want 0", n)
	}
}

// The limit is per IP and shared by every form: the 6th form from the
// same visitor within a few seconds is refused, and not saved.
func TestE2ERateLimit(t *testing.T) {
	a := newAPI(t)
	body := `{"name":"Jane","email":"jane@example.com","message":"Hello there"}`

	send := func() int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/contact", strings.NewReader(body))
		req.RemoteAddr = "198.51.100.7:4321"
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		a.router.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := 1; i <= FormBurst; i++ {
		if code := send(); code != http.StatusCreated {
			t.Fatalf("request %d: status %d, want 201", i, code)
		}
	}
	if code := send(); code != http.StatusTooManyRequests {
		t.Fatalf("request %d: status %d, want 429", FormBurst+1, code)
	}
	if n := a.rows("contact_messages"); n != FormBurst {
		t.Errorf("%d messages saved, want %d", n, FormBurst)
	}
}
