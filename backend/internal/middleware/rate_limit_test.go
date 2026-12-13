package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// clock is a fake time source the tests move forward by hand.
type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }
func newTestLimiter(c *clock) *IPRateLimiter {
	l := NewIPRateLimiter(2*time.Minute, 5)
	l.now = c.now
	return l
}

func TestBurstThenBlocked(t *testing.T) {
	c := &clock{t: time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)}
	l := newTestLimiter(c)

	for i := 1; i <= 5; i++ {
		if !l.Allow("1.1.1.1") {
			t.Fatalf("request %d blocked, want the first 5 allowed", i)
		}
	}
	if l.Allow("1.1.1.1") {
		t.Fatal("6th request allowed, want blocked")
	}
}

func TestRefillAfterInterval(t *testing.T) {
	c := &clock{t: time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)}
	l := newTestLimiter(c)
	for i := 0; i < 5; i++ {
		l.Allow("1.1.1.1")
	}

	c.advance(time.Minute)
	if l.Allow("1.1.1.1") {
		t.Fatal("allowed after 1 minute, want one new request every 2 minutes")
	}
	c.advance(time.Minute)
	if !l.Allow("1.1.1.1") {
		t.Fatal("blocked after 2 minutes, want one request allowed")
	}
	if l.Allow("1.1.1.1") {
		t.Fatal("two requests allowed after 2 minutes, want only one")
	}
}

func TestIPsAreIndependent(t *testing.T) {
	c := &clock{t: time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)}
	l := newTestLimiter(c)
	for i := 0; i < 6; i++ {
		l.Allow("1.1.1.1")
	}
	if !l.Allow("2.2.2.2") {
		t.Fatal("another IP was blocked by the first one's limit")
	}
}

func TestIdleIPsAreForgotten(t *testing.T) {
	c := &clock{t: time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)}
	l := newTestLimiter(c)
	l.Allow("1.1.1.1")
	l.Allow("2.2.2.2")

	c.advance(11 * time.Minute) // longer than 5 × 2 minutes
	l.Allow("3.3.3.3")          // triggers the cleanup

	if len(l.visitors) != 1 {
		t.Errorf("%d IPs kept in memory, want only the active one", len(l.visitors))
	}
}

func TestMiddlewareAnswers429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/form", NewIPRateLimiter(2*time.Minute, 1).Middleware(), func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	send := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/form", nil))
		return rec
	}

	if rec := send(); rec.Code != http.StatusCreated {
		t.Fatalf("first request = %d, want 201", rec.Code)
	}
	rec := send()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "120" {
		t.Errorf("Retry-After = %q, want 120", rec.Header().Get("Retry-After"))
	}
}
