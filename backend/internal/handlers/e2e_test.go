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
	notify := services.NewNotifications(mails, []string{"owner1@example.com", "owner2@example.com"}, "http://localhost:3000")
	gin.SetMode(gin.TestMode)
	router := NewRouter(Dependencies{
		DB:              pool,
		Tours:           services.NewTourService(repository.NewTourRepository(pool), notify),
		Enrollments:     services.NewEnrollmentService(repository.NewEnrollmentRepository(pool), notify),
		Contacts:        services.NewContactService(repository.NewContactRepository(pool), notify),
		Reviews:         services.NewReviewService(repository.NewReviewRepository(pool), notify),
		Auth:            services.NewAuthService(repository.NewAdminRepository(pool), time.Hour),
		TourAdmin:       services.NewTourAdminService(repository.NewTourRepository(pool), notify),
		EnrollmentAdmin: services.NewEnrollmentAdminService(repository.NewEnrollmentRepository(pool)),
		ContactAdmin:    services.NewContactAdminService(repository.NewContactRepository(pool)),
		ReviewAdmin:     services.NewReviewAdminService(repository.NewReviewRepository(pool)),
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
		`{"name": "Jane Doe", "email": "jane@example.com", "phone": "614-779-7283", "message": "Do you have openings?"}`)
	wantCode(t, rec, http.StatusCreated)

	var (
		status string
		phone  *string
	)
	if err := a.pool.QueryRow(context.Background(),
		`SELECT status, phone FROM contact_messages`).Scan(&status, &phone); err != nil {
		t.Fatalf("read saved message: %v", err)
	}
	if status != "new" || phone == nil || *phone != "614-779-7283" {
		t.Errorf("saved status = %q, phone = %v; want new and 614-779-7283", status, phone)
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
			`{"name":"Jane","email":"jane@","phone":"6147797283","message":"Hello there"}`,
			http.StatusBadRequest, "email"},
		{"contact name on two lines", "/api/v1/contact",
			`{"name":"Jane\nBcc: victim@example.com","email":"jane@example.com","phone":"6147797283","message":"Hello there"}`,
			http.StatusBadRequest, "name"},
		{"contact without phone", "/api/v1/contact",
			`{"name":"Jane","email":"jane@example.com","message":"Hello there"}`,
			http.StatusBadRequest, "phone"},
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
	body := `{"name":"Jane","email":"jane@example.com","phone":"6147797283","message":"Hello there"}`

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

// Sign in and out against the real database.
func TestE2EAdminLoginLogout(t *testing.T) {
	a := newAPI(t)
	ctx := context.Background()
	clearAdmins := func() {
		if _, err := a.pool.Exec(ctx, "TRUNCATE admin_sessions, admin_users"); err != nil {
			t.Fatalf("empty admin tables: %v", err)
		}
	}
	clearAdmins()
	t.Cleanup(clearAdmins)

	if _, err := services.NewAdminService(repository.NewAdminRepository(a.pool)).
		CreateAdmin(ctx, "robyn", "correct horse battery"); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	sessions := func() int {
		var n int
		if err := a.pool.QueryRow(ctx, "SELECT count(*) FROM admin_sessions").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	me := func(cookie *http.Cookie) int {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/me", nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		a.router.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := me(nil); code != http.StatusUnauthorized {
		t.Errorf("/me before login: %d, want 401", code)
	}

	// Wrong password and unknown account: same answer, no session.
	wrong := a.do(http.MethodPost, "/api/v1/admin/login", `{"username":"robyn","password":"not the password"}`)
	unknown := a.do(http.MethodPost, "/api/v1/admin/login", `{"username":"nobody","password":"correct horse battery"}`)
	wantCode(t, wrong, http.StatusUnauthorized)
	wantCode(t, unknown, http.StatusUnauthorized)
	if wrong.Body.String() != unknown.Body.String() {
		t.Errorf("answers differ: %s / %s", wrong.Body.String(), unknown.Body.String())
	}
	if n := sessions(); n != 0 {
		t.Fatalf("%d sessions after failed logins, want 0", n)
	}

	// Right password (username typed with a capital).
	rec := a.do(http.MethodPost, "/api/v1/admin/login", `{"username":"Robyn","password":"correct horse battery"}`)
	wantCode(t, rec, http.StatusOK)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value == "" {
		t.Fatalf("cookies = %v", cookies)
	}
	cookie := cookies[0]

	var storedHash []byte
	if err := a.pool.QueryRow(ctx, "SELECT token_hash FROM admin_sessions").Scan(&storedHash); err != nil {
		t.Fatalf("read session: %v", err)
	}
	if string(storedHash) != string(services.HashToken(cookie.Value)) {
		t.Error("the database does not hold the hash of the cookie's token")
	}

	if code := me(cookie); code != http.StatusOK {
		t.Errorf("/me after login: %d, want 200", code)
	}
	if code := me(&http.Cookie{Name: cookie.Name, Value: cookie.Value + "x"}); code != http.StatusUnauthorized {
		t.Errorf("/me with a modified token: %d, want 401", code)
	}

	// Once expired in the database, the same cookie no longer works.
	if _, err := a.pool.Exec(ctx, "UPDATE admin_sessions SET expires_at = now() - interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	if code := me(cookie); code != http.StatusUnauthorized {
		t.Errorf("/me with an expired session: %d, want 401", code)
	}
	if _, err := a.pool.Exec(ctx, "UPDATE admin_sessions SET expires_at = now() + interval '1 hour'"); err != nil {
		t.Fatal(err)
	}

	// Sign out with the cookie: the session is gone.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/logout", strings.NewReader("{}"))
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	out := httptest.NewRecorder()
	a.router.ServeHTTP(out, req)
	wantCode(t, out, http.StatusNoContent)
	if n := sessions(); n != 0 {
		t.Errorf("%d sessions after logout, want 0", n)
	}
	// A copy of the old cookie (kept by an attacker) is useless now.
	if code := me(cookie); code != http.StatusUnauthorized {
		t.Errorf("/me with the cookie after logout: %d, want 401", code)
	}
}

// signIn creates an admin account and returns its session cookie.
func (a *api) signIn() *http.Cookie {
	a.t.Helper()
	ctx := context.Background()
	clear := func() {
		if _, err := a.pool.Exec(ctx, "TRUNCATE admin_sessions, admin_users"); err != nil {
			a.t.Fatalf("empty admin tables: %v", err)
		}
	}
	clear()
	a.t.Cleanup(clear)
	if _, err := services.NewAdminService(repository.NewAdminRepository(a.pool)).
		CreateAdmin(ctx, "robyn", "correct horse battery"); err != nil {
		a.t.Fatalf("create admin: %v", err)
	}
	rec := a.do(http.MethodPost, "/api/v1/admin/login", `{"username":"robyn","password":"correct horse battery"}`)
	wantCode(a.t, rec, http.StatusOK)
	return rec.Result().Cookies()[0]
}

// admin sends a request as the signed-in admin (cookie nil: signed out).
func (a *api) admin(cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Origin", "http://localhost:3000")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

func TestE2EAdminTours(t *testing.T) {
	a := newAPI(t)

	// Two requests from parents.
	for _, name := range []string{"First Parent", "Second Parent"} {
		wantCode(t, a.do(http.MethodPost, "/api/v1/tours", `{"parent_name":"`+name+`","email":"p@example.com",
			"phone":"6147797283","preferred_date":"`+inDays(10)+`","preferred_time":"morning"}`), http.StatusCreated)
	}
	var firstID, secondID int64
	if err := a.pool.QueryRow(context.Background(),
		`SELECT min(id), max(id) FROM tour_requests`).Scan(&firstID, &secondID); err != nil {
		t.Fatal(err)
	}

	// Signed out: every admin route is refused, nothing changes.
	confirmBody := `{"status":"confirmed","confirmed_at":"` + inDays(5) + `T10:30"}`
	for _, rec := range []*httptest.ResponseRecorder{
		a.admin(nil, http.MethodGet, "/api/v1/admin/tours", ""),
		a.admin(nil, http.MethodPatch, fmt.Sprintf("/api/v1/admin/tours/%d", firstID), confirmBody),
	} {
		wantCode(t, rec, http.StatusUnauthorized)
	}

	cookie := a.signIn()

	// List: newest first, with the total.
	rec := a.admin(cookie, http.MethodGet, "/api/v1/admin/tours", "")
	wantCode(t, rec, http.StatusOK)
	var list struct {
		Tours []struct {
			ID          int64   `json:"id"`
			ParentName  string  `json:"parent_name"`
			Status      string  `json:"status"`
			ConfirmedAt *string `json:"confirmed_at"`
			CreatedAt   string  `json:"created_at"`
		} `json:"tours"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if list.Total != 2 || len(list.Tours) != 2 || list.Tours[0].ParentName != "Second Parent" || list.Tours[0].Status != "pending" {
		t.Fatalf("list = %+v", list)
	}
	// Ohio time: -05:00 in winter, -04:00 in summer.
	if c := list.Tours[0].CreatedAt; !strings.HasSuffix(c, "-05:00") && !strings.HasSuffix(c, "-04:00") {
		t.Errorf("created_at = %s, want Ohio time", c)
	}

	// Confirm the first one: the parent gets one e-mail with the visit.
	mailsBefore := a.mails.count()
	rec = a.admin(cookie, http.MethodPatch, fmt.Sprintf("/api/v1/admin/tours/%d", firstID), confirmBody)
	wantCode(t, rec, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"status":"confirmed"`) || !strings.Contains(rec.Body.String(), inDays(5)+"T10:30:00-0") {
		t.Errorf("confirm answer = %s", rec.Body.String())
	}

	if got := a.mails.count() - mailsBefore; got != 1 {
		t.Fatalf("confirming sent %d e-mails, want 1", got)
	}
	a.mails.mu.Lock()
	confirmed := a.mails.sent[len(a.mails.sent)-1]
	a.mails.mu.Unlock()
	if len(confirmed.To) != 1 || confirmed.To[0] != "p@example.com" ||
		!strings.HasPrefix(confirmed.Subject, "Your visit is confirmed") ||
		!strings.Contains(confirmed.Text, "10:30 AM (Ohio time)") {
		t.Errorf("confirmation e-mail = %+v", confirmed)
	}

	// Decline the second one: no e-mail (the owner tells the parent).
	mailsBefore = a.mails.count()
	wantCode(t, a.admin(cookie, http.MethodPatch, fmt.Sprintf("/api/v1/admin/tours/%d", secondID), `{"status":"declined"}`), http.StatusOK)
	if got := a.mails.count() - mailsBefore; got != 0 {
		t.Errorf("declining sent %d e-mails, want none", got)
	}

	// Filter: only pending ones are left... none.
	rec = a.admin(cookie, http.MethodGet, "/api/v1/admin/tours?status=pending", "")
	wantCode(t, rec, http.StatusOK)
	if strings.TrimSpace(rec.Body.String()) != `{"tours":[],"total":0}` {
		t.Errorf("pending list = %s, want empty", rec.Body.String())
	}

	// Errors.
	tests := []struct {
		name, method, path, body string
		code                     int
	}{
		{"unknown id", http.MethodPatch, "/api/v1/admin/tours/999999", `{"status":"declined"}`, http.StatusNotFound},
		{"id not a number", http.MethodPatch, "/api/v1/admin/tours/abc", `{"status":"declined"}`, http.StatusNotFound},
		{"back to pending", http.MethodPatch, fmt.Sprintf("/api/v1/admin/tours/%d", firstID), `{"status":"pending"}`, http.StatusBadRequest},
		{"date in the past", http.MethodPatch, fmt.Sprintf("/api/v1/admin/tours/%d", firstID), `{"status":"confirmed","confirmed_at":"` + inDays(-1) + `T10:30"}`, http.StatusBadRequest},
		{"bad status filter", http.MethodGet, "/api/v1/admin/tours?status=all", "", http.StatusBadRequest},
		{"limit too high", http.MethodGet, "/api/v1/admin/tours?limit=1000", "", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantCode(t, a.admin(cookie, tt.method, tt.path, tt.body), tt.code)
		})
	}

	// The first tour is still confirmed: the refused requests changed nothing.
	var status string
	if err := a.pool.QueryRow(context.Background(), `SELECT status FROM tour_requests WHERE id = $1`, firstID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" {
		t.Errorf("first tour status = %q, want confirmed", status)
	}
}

func TestE2EAdminEnrollmentsAndContacts(t *testing.T) {
	a := newAPI(t)

	wantCode(t, a.do(http.MethodPost, "/api/v1/enrollments", `{"parent_name":"Jane Doe","email":"jane@example.com",
		"phone":"6147797283","child_first_name":"Emma","child_age_months":14,"program":"toddler",
		"desired_start_date":"`+inDays(30)+`"}`), http.StatusCreated)
	wantCode(t, a.do(http.MethodPost, "/api/v1/contact",
		`{"name":"John Roe","email":"john@example.com","phone":"6147531284","message":"Do you have openings?"}`), http.StatusCreated)

	var enrollmentID, contactID int64
	if err := a.pool.QueryRow(context.Background(), `SELECT id FROM enrollment_inquiries`).Scan(&enrollmentID); err != nil {
		t.Fatal(err)
	}
	if err := a.pool.QueryRow(context.Background(), `SELECT id FROM contact_messages`).Scan(&contactID); err != nil {
		t.Fatal(err)
	}
	enrollment := fmt.Sprintf("/api/v1/admin/enrollments/%d", enrollmentID)
	contact := fmt.Sprintf("/api/v1/admin/contacts/%d", contactID)
	handled := `{"status":"handled"}`

	// Signed out: refused, nothing changes.
	for _, rec := range []*httptest.ResponseRecorder{
		a.admin(nil, http.MethodGet, "/api/v1/admin/enrollments", ""),
		a.admin(nil, http.MethodPatch, enrollment, handled),
		a.admin(nil, http.MethodGet, "/api/v1/admin/contacts", ""),
		a.admin(nil, http.MethodPatch, contact, handled),
	} {
		wantCode(t, rec, http.StatusUnauthorized)
	}

	cookie := a.signIn()

	// Lists, with every field and Ohio time.
	rec := a.admin(cookie, http.MethodGet, "/api/v1/admin/enrollments?status=new", "")
	wantCode(t, rec, http.StatusOK)
	for _, part := range []string{`"total":1`, `"child_first_name":"Emma"`, `"child_age_months":14`,
		`"program":"toddler"`, `"status":"new"`} {
		if !strings.Contains(rec.Body.String(), part) {
			t.Errorf("enrollments list misses %s: %s", part, rec.Body.String())
		}
	}
	if !strings.Contains(rec.Body.String(), "-05:00") && !strings.Contains(rec.Body.String(), "-04:00") {
		t.Errorf("enrollments list not in Ohio time: %s", rec.Body.String())
	}
	rec = a.admin(cookie, http.MethodGet, "/api/v1/admin/contacts", "")
	wantCode(t, rec, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"name":"John Roe"`) || !strings.Contains(rec.Body.String(), `"phone":"6147531284"`) {
		t.Errorf("contacts list = %s", rec.Body.String())
	}

	// Mark both handled: they leave the "new" lists.
	for _, path := range []string{enrollment, contact} {
		rec = a.admin(cookie, http.MethodPatch, path, handled)
		wantCode(t, rec, http.StatusOK)
		if !strings.Contains(rec.Body.String(), `"status":"handled"`) {
			t.Errorf("PATCH %s = %s", path, rec.Body.String())
		}
	}
	for _, path := range []string{"/api/v1/admin/enrollments?status=new", "/api/v1/admin/contacts?status=new"} {
		rec = a.admin(cookie, http.MethodGet, path, "")
		if !strings.Contains(rec.Body.String(), `"total":0`) {
			t.Errorf("%s = %s, want none left", path, rec.Body.String())
		}
	}

	// Undo: back to new.
	rec = a.admin(cookie, http.MethodPatch, contact, `{"status":"new"}`)
	wantCode(t, rec, http.StatusOK)

	// Errors.
	tests := []struct {
		name, method, path, body string
		code                     int
	}{
		{"unknown enrollment", http.MethodPatch, "/api/v1/admin/enrollments/999999", handled, http.StatusNotFound},
		{"unknown contact", http.MethodPatch, "/api/v1/admin/contacts/999999", handled, http.StatusNotFound},
		{"id not a number", http.MethodPatch, "/api/v1/admin/contacts/abc", handled, http.StatusNotFound},
		{"bad status", http.MethodPatch, enrollment, `{"status":"done"}`, http.StatusBadRequest},
		{"not JSON", http.MethodPatch, enrollment, `status=handled`, http.StatusBadRequest},
		{"bad filter", http.MethodGet, "/api/v1/admin/contacts?status=pending", "", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantCode(t, a.admin(cookie, tt.method, tt.path, tt.body), tt.code)
		})
	}
}

func TestE2EAdminReviews(t *testing.T) {
	a := newAPI(t)

	wantCode(t, a.do(http.MethodPost, "/api/v1/reviews",
		`{"author_name":"Jane Doe","rating":5,"comment":"Our daughter loves it here."}`), http.StatusCreated)
	var id int64
	if err := a.pool.QueryRow(context.Background(), `SELECT id FROM reviews`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	review := fmt.Sprintf("/api/v1/admin/reviews/%d", id)
	approve := `{"status":"approved"}`
	public := func() string {
		rec := a.do(http.MethodGet, "/api/v1/reviews", "")
		wantCode(t, rec, http.StatusOK)
		return rec.Body.String()
	}

	// Signed out: refused, nothing changes.
	wantCode(t, a.admin(nil, http.MethodGet, "/api/v1/admin/reviews", ""), http.StatusUnauthorized)
	wantCode(t, a.admin(nil, http.MethodPatch, review, approve), http.StatusUnauthorized)
	if strings.Contains(public(), "Jane Doe") {
		t.Fatal("pending review is public")
	}

	cookie := a.signIn()

	// Pending list, Ohio time.
	rec := a.admin(cookie, http.MethodGet, "/api/v1/admin/reviews?status=pending", "")
	wantCode(t, rec, http.StatusOK)
	for _, part := range []string{`"total":1`, `"author_name":"Jane Doe"`, `"rating":5`, `"status":"pending"`} {
		if !strings.Contains(rec.Body.String(), part) {
			t.Errorf("reviews list misses %s: %s", part, rec.Body.String())
		}
	}
	if !strings.Contains(rec.Body.String(), "-05:00") && !strings.Contains(rec.Body.String(), "-04:00") {
		t.Errorf("reviews list not in Ohio time: %s", rec.Body.String())
	}

	// Approve: published on the site.
	rec = a.admin(cookie, http.MethodPatch, review, approve)
	wantCode(t, rec, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"status":"approved"`) {
		t.Errorf("PATCH = %s", rec.Body.String())
	}
	if !strings.Contains(public(), "Jane Doe") {
		t.Error("approved review not public")
	}

	// Taken down: gone from the site.
	wantCode(t, a.admin(cookie, http.MethodPatch, review, `{"status":"rejected"}`), http.StatusOK)
	if strings.Contains(public(), "Jane Doe") {
		t.Error("rejected review still public")
	}

	tests := []struct {
		name, method, path, body string
		code                     int
	}{
		{"unknown review", http.MethodPatch, "/api/v1/admin/reviews/999999", approve, http.StatusNotFound},
		{"back to pending", http.MethodPatch, review, `{"status":"pending"}`, http.StatusBadRequest},
		{"not JSON", http.MethodPatch, review, `status=approved`, http.StatusBadRequest},
		{"bad filter", http.MethodGet, "/api/v1/admin/reviews?status=new", "", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantCode(t, a.admin(cookie, tt.method, tt.path, tt.body), tt.code)
		})
	}
}

func TestE2EAdminDelete(t *testing.T) {
	a := newAPI(t)
	ctx := context.Background()

	wantCode(t, a.do(http.MethodPost, "/api/v1/tours", `{"parent_name":"Jane Doe","email":"p@example.com",
		"phone":"6147797283","preferred_date":"`+inDays(10)+`","preferred_time":"morning"}`), http.StatusCreated)
	wantCode(t, a.do(http.MethodPost, "/api/v1/enrollments", `{"parent_name":"Jane Doe","email":"jane@example.com",
		"phone":"6147797283","child_first_name":"Emma","child_age_months":14,"program":"toddler",
		"desired_start_date":"`+inDays(30)+`"}`), http.StatusCreated)
	wantCode(t, a.do(http.MethodPost, "/api/v1/contact",
		`{"name":"John Roe","email":"john@example.com","phone":"6147531284","message":"Hello"}`), http.StatusCreated)

	var paths []string
	for _, tt := range []struct{ table, path string }{
		{"tour_requests", "tours"}, {"enrollment_inquiries", "enrollments"}, {"contact_messages", "contacts"},
	} {
		var id int64
		if err := a.pool.QueryRow(ctx, `SELECT id FROM `+tt.table).Scan(&id); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, fmt.Sprintf("/api/v1/admin/%s/%d", tt.path, id))
	}
	count := func() int {
		var n int
		if err := a.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM tour_requests)
			+ (SELECT count(*) FROM enrollment_inquiries) + (SELECT count(*) FROM contact_messages)`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Signed out, or from another site: refused, nothing deleted.
	cookie := a.signIn()
	for _, path := range paths {
		wantCode(t, a.admin(nil, http.MethodDelete, path, ""), http.StatusUnauthorized)
		req := httptest.NewRequest(http.MethodDelete, path, nil)
		req.Header.Set("Origin", "https://evil.example")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		a.router.ServeHTTP(rec, req)
		wantCode(t, rec, http.StatusForbidden)
	}
	if n := count(); n != 3 {
		t.Fatalf("%d rows left, want 3: nothing deleted yet", n)
	}

	// Signed in: deleted (204, no body), then gone (404).
	for _, path := range paths {
		rec := a.admin(cookie, http.MethodDelete, path, "")
		wantCode(t, rec, http.StatusNoContent)
		if rec.Body.Len() != 0 {
			t.Errorf("DELETE %s body = %q, want none", path, rec.Body.String())
		}
		wantCode(t, a.admin(cookie, http.MethodDelete, path, ""), http.StatusNotFound)
	}
	if n := count(); n != 0 {
		t.Errorf("%d rows left, want 0", n)
	}
	wantCode(t, a.admin(cookie, http.MethodDelete, "/api/v1/admin/tours/abc", ""), http.StatusNotFound)
	// Reviews are moderated, not deleted.
	wantCode(t, a.admin(cookie, http.MethodDelete, "/api/v1/admin/reviews/1", ""), http.StatusNotFound)
}

func TestE2EAdminToursExport(t *testing.T) {
	a := newAPI(t)
	wantCode(t, a.do(http.MethodPost, "/api/v1/tours", `{"parent_name":"Zoé Martin","email":"p@example.com",
		"phone":"6147797283","preferred_date":"`+inDays(10)+`","preferred_time":"afternoon",
		"message":"=1+1"}`), http.StatusCreated)
	month := time.Now().In(mustOhio(t)).Format("2006-01")
	path := "/api/v1/admin/tours/export?month=" + month

	wantCode(t, a.admin(nil, http.MethodGet, path, ""), http.StatusUnauthorized)

	cookie := a.signIn()
	rec := a.admin(cookie, http.MethodGet, path, "")
	wantCode(t, rec, http.StatusOK)
	if ct := rec.Header().Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="tour-requests-`+month+`.csv"` {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store: the report holds personal data", cc)
	}
	body := rec.Body.String()
	for _, part := range []string{"Received (Ohio time)", "Zoé Martin", "Afternoon", "Pending", "'=1+1"} {
		if !strings.Contains(body, part) {
			t.Errorf("report misses %q: %s", part, body)
		}
	}

	// Another month: only the header.
	rec = a.admin(cookie, http.MethodGet, "/api/v1/admin/tours/export?month=2001-01", "")
	wantCode(t, rec, http.StatusOK)
	if strings.Contains(rec.Body.String(), "Zoé") {
		t.Error("request from another month in the report")
	}

	for _, bad := range []string{"", "?month=", "?month=2026-13", "?month=december"} {
		rec = a.admin(cookie, http.MethodGet, "/api/v1/admin/tours/export"+bad, "")
		wantCode(t, rec, http.StatusBadRequest)
		if !strings.Contains(rec.Body.String(), `"month"`) {
			t.Errorf("%q: %s, want an error on month", bad, rec.Body.String())
		}
	}
}

func mustOhio(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}
