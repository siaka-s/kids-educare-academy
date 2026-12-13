package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const (
	siteOrigin    = "https://kidseducareacademy.com"
	foreignOrigin = "https://evil.example"
)

// siteRouter is the full router, allowing only siteOrigin.
func siteRouter(tours *fakeTours) *gin.Engine {
	gin.SetMode(gin.TestMode)
	return NewRouter(Dependencies{
		DB: fakePinger{}, Tours: tours, Enrollments: fakeEnrollments{},
		Contacts: fakeContacts{}, Reviews: fakeReviews{},
	}, Options{AllowedOrigins: []string{siteOrigin}})
}

func send(router *gin.Engine, method, path, origin, contentType string) *httptest.ResponseRecorder {
	var body *strings.Reader
	if method == http.MethodPost {
		body = strings.NewReader(`{"parent_name":"x"}`)
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, body)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if method == http.MethodOptions {
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "content-type")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func hasCORSHeaders(rec *httptest.ResponseRecorder) bool {
	for header := range rec.Header() {
		if strings.HasPrefix(strings.ToLower(header), "access-control-") {
			return true
		}
	}
	return false
}

func TestCORSAllowedOrigin(t *testing.T) {
	tours := &fakeTours{}
	router := siteRouter(tours)

	// Preflight from the site: approved, for this exact origin only.
	rec := send(router, http.MethodOptions, "/api/v1/tours", siteOrigin, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != siteOrigin {
		t.Errorf("Allow-Origin = %q, want %q (never *)", got, siteOrigin)
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "Content-Type") {
		t.Errorf("Allow-Headers = %q, want Content-Type", rec.Header().Get("Access-Control-Allow-Headers"))
	}

	// Real POST from the site: accepted, with CORS headers.
	rec = send(router, http.MethodPost, "/api/v1/tours", siteOrigin, "application/json")
	if rec.Code != http.StatusCreated || !tours.called {
		t.Errorf("POST from the site = %d (called %v), want 201", rec.Code, tours.called)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != siteOrigin || rec.Header().Get("Vary") != "Origin" {
		t.Errorf("headers = %v", rec.Header())
	}
}

func TestCORSForeignOriginRefused(t *testing.T) {
	tours := &fakeTours{}
	router := siteRouter(tours)

	tests := []struct {
		name        string
		method      string
		contentType string
		wantCode    int
	}{
		{"preflight", http.MethodOptions, "", http.StatusForbidden},
		{"JSON post", http.MethodPost, "application/json", http.StatusForbidden},
		{"plain HTML form post", http.MethodPost, "application/x-www-form-urlencoded", http.StatusForbidden},
		{"text/plain post", http.MethodPost, "text/plain", http.StatusForbidden},
		{"read", http.MethodGet, "", http.StatusOK}, // answered, but the browser hides it
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/tours"
			if tt.method == http.MethodGet {
				path = "/api/v1/reviews"
			}
			rec := send(router, tt.method, path, foreignOrigin, tt.contentType)
			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if hasCORSHeaders(rec) {
				t.Errorf("CORS headers sent to a foreign origin: %v", rec.Header())
			}
		})
	}
	if tours.called {
		t.Error("service called for a foreign origin")
	}
}

func TestOriginTrapsLookalikes(t *testing.T) {
	router := siteRouter(&fakeTours{})
	for _, origin := range []string{
		"http://kidseducareacademy.com",           // http instead of https
		"https://kidseducareacademy.com.evil.com", // suffix trick
		"https://evilkidseducareacademy.com",      // prefix trick
		"https://kidseducareacademy.com:8443",     // other port
		"null",                                    // sandboxed page or file
	} {
		if rec := send(router, http.MethodPost, "/api/v1/tours", origin, "application/json"); rec.Code != http.StatusForbidden {
			t.Errorf("origin %q: status = %d, want 403", origin, rec.Code)
		}
	}
}

func TestNoOriginGoesThrough(t *testing.T) {
	// curl, monitoring and server-to-server calls send no Origin header.
	tours := &fakeTours{}
	rec := send(siteRouter(tours), http.MethodPost, "/api/v1/tours", "", "application/json")
	if rec.Code != http.StatusCreated || hasCORSHeaders(rec) {
		t.Errorf("status = %d, CORS headers = %v; want 201 without CORS headers", rec.Code, hasCORSHeaders(rec))
	}
}

func TestNonJSONRefusedEvenWithoutOrigin(t *testing.T) {
	for _, contentType := range []string{"text/plain", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x"} {
		tours := &fakeTours{}
		rec := send(siteRouter(tours), http.MethodPost, "/api/v1/tours", "", contentType)
		if rec.Code != http.StatusUnsupportedMediaType || tours.called {
			t.Errorf("%s: status = %d (called %v), want 415", contentType, rec.Code, tours.called)
		}
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	router := siteRouter(&fakeTours{})
	cases := []*httptest.ResponseRecorder{
		send(router, http.MethodGet, "/api/v1/health", "", ""),                            // 200
		send(router, http.MethodGet, "/nowhere", "", ""),                                  // 404
		send(router, http.MethodPost, "/api/v1/tours", "", "text/plain"),                  // 415
		send(router, http.MethodPost, "/api/v1/tours", foreignOrigin, "application/json"), // 403
	}
	for _, rec := range cases {
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%d response is missing security headers: %v", rec.Code, rec.Header())
		}
	}
}
