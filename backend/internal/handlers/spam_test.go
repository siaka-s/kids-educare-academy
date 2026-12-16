package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// These services fail the request if called: a panic becomes a 500
// through gin.Recovery, which the test detects.
type (
	noTours       struct{}
	noEnrollments struct{}
	noContacts    struct{}
	noReviews     struct{}
)

func (noTours) Create(context.Context, services.TourInput) (*models.TourRequest, error) {
	panic("tour service called")
}
func (noEnrollments) Create(context.Context, services.EnrollmentInput) (*models.EnrollmentInquiry, error) {
	panic("enrollment service called")
}
func (noContacts) Create(context.Context, services.ContactInput) (*models.ContactMessage, error) {
	panic("contact service called")
}
func (noReviews) Create(context.Context, services.ReviewInput) (*models.Review, error) {
	panic("review service called")
}
func (noReviews) ListPublic(context.Context) (*services.PublicReviews, error) {
	panic("review service called")
}

func TestHoneypotOnEveryForm(t *testing.T) {
	deps := Dependencies{Tours: noTours{}, Enrollments: noEnrollments{}, Contacts: noContacts{}, Reviews: noReviews{}}
	body := `{"website":"http://spam.example","parent_name":"Bot","name":"Bot","rating":5}`

	for _, path := range []string{"/api/v1/tours", "/api/v1/enrollments", "/api/v1/contact", "/api/v1/reviews"} {
		t.Run(path, func(t *testing.T) {
			rec := post(t, deps, path, body)
			if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), "received") {
				t.Errorf("status = %d body = %s, want a normal-looking 201 without calling the service",
					rec.Code, rec.Body.String())
			}
		})
	}
}

func TestHoneypotEmptyGoesThrough(t *testing.T) {
	tours := &fakeTours{}
	rec := post(t, Dependencies{Tours: tours}, "/api/v1/tours", `{"website":"  "}`)
	if rec.Code != http.StatusCreated || !tours.called {
		t.Errorf("status = %d, called = %v; an empty honeypot must reach the service", rec.Code, tours.called)
	}
}

func TestFormsShareOneRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(Dependencies{
		Tours: &fakeTours{}, Enrollments: fakeEnrollments{}, Contacts: fakeContacts{}, Reviews: fakeReviews{},
	}, Options{})

	send := func(method, path, ip string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":1234"
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	// 5 submissions spread over the four forms are accepted...
	for _, path := range []string{"/api/v1/tours", "/api/v1/enrollments", "/api/v1/contact", "/api/v1/reviews", "/api/v1/tours"} {
		if code := send(http.MethodPost, path, "203.0.113.7"); code == http.StatusTooManyRequests {
			t.Fatalf("%s blocked too early", path)
		}
	}
	// ...the 6th one, on any form, is refused.
	if code := send(http.MethodPost, "/api/v1/contact", "203.0.113.7"); code != http.StatusTooManyRequests {
		t.Errorf("6th submission = %d, want 429", code)
	}
	// Reading reviews is never limited.
	if code := send(http.MethodGet, "/api/v1/reviews", "203.0.113.7"); code != http.StatusOK {
		t.Errorf("GET /reviews = %d, want 200", code)
	}
	// Another parent is not affected.
	if code := send(http.MethodPost, "/api/v1/tours", "198.51.100.2"); code == http.StatusTooManyRequests {
		t.Error("another IP was blocked")
	}
}

// Behind the reverse proxy every request comes from the proxy's address:
// each visitor must still get their own counter, read from X-Forwarded-For,
// and only a trusted proxy may set that header.
func TestRateLimitBehindTrustedProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(Dependencies{Tours: &fakeTours{}}, Options{TrustedProxies: []string{"172.30.0.0/24"}})

	send := func(from, forwardedFor string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tours", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", forwardedFor)
		req.RemoteAddr = from + ":1234"
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	// One parent, through the proxy, uses up the limit...
	for range FormBurst {
		send("172.30.0.2", "203.0.113.7")
	}
	if code := send("172.30.0.2", "203.0.113.7"); code != http.StatusTooManyRequests {
		t.Fatalf("parent over the limit = %d, want 429", code)
	}
	// ...another parent through the same proxy is not affected.
	if code := send("172.30.0.2", "198.51.100.2"); code == http.StatusTooManyRequests {
		t.Error("a second visitor behind the proxy was blocked")
	}
	// A client outside the proxy range cannot pick its IP with the header:
	// its own address is used, so faking a new IP does not reset its limit.
	for range FormBurst {
		send("192.0.2.50", "10.9.9.1")
	}
	if code := send("192.0.2.50", "10.9.9.2"); code != http.StatusTooManyRequests {
		t.Errorf("untrusted client changing X-Forwarded-For = %d, want 429", code)
	}
}
