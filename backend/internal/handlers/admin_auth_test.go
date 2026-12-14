package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

type fakeAuth struct {
	loginErr  error
	logoutErr error
	loggedOut []string
	admin     *models.AdminUser // returned by Authenticate; nil means not signed in
}

func (f *fakeAuth) Login(_ context.Context, username, _ string) (*services.LoginResult, error) {
	if f.loginErr != nil {
		return nil, f.loginErr
	}
	return &services.LoginResult{
		Token:     "the-token",
		ExpiresAt: time.Now().Add(12 * time.Hour),
		Admin:     &models.AdminUser{ID: 1, Username: username},
	}, nil
}

func (f *fakeAuth) Logout(_ context.Context, token string) error {
	f.loggedOut = append(f.loggedOut, token)
	return f.logoutErr
}

func (f *fakeAuth) Authenticate(_ context.Context, token string) (*models.AdminUser, error) {
	if f.admin == nil || token != "the-token" {
		return nil, models.ErrNotSignedIn
	}
	return f.admin, nil
}

func authRequest(t *testing.T, auth Auth, production bool, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	NewRouter(Dependencies{Auth: auth}, Options{Production: production, AllowedOrigins: []string{"https://example.com"}}).ServeHTTP(rec, req)
	return rec
}

func sessionCookieOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1: %v", len(cookies), rec.Header().Values("Set-Cookie"))
	}
	return cookies[0]
}

func TestLoginCookieInProduction(t *testing.T) {
	rec := authRequest(t, &fakeAuth{}, true, "/api/v1/admin/login", `{"username":"robyn","password":"x"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	c := sessionCookieOf(t, rec)
	if c.Name != "__Host-kea_session" || c.Value != "the-token" {
		t.Errorf("cookie = %s=%s", c.Name, c.Value)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" {
		t.Errorf("cookie flags = HttpOnly %v, Secure %v, SameSite %v, Path %q, Domain %q",
			c.HttpOnly, c.Secure, c.SameSite, c.Path, c.Domain)
	}
	if c.MaxAge < 11*3600 || c.MaxAge > 12*3600 {
		t.Errorf("Max-Age = %d, want about 12 hours", c.MaxAge)
	}
	if strings.Contains(rec.Body.String(), "the-token") {
		t.Error("the token is in the response body: only the HttpOnly cookie may carry it")
	}
	if strings.TrimSpace(rec.Body.String()) != `{"username":"robyn"}` {
		t.Errorf("body = %s", rec.Body.String())
	}
}

func TestLoginCookieInDevelopment(t *testing.T) {
	c := sessionCookieOf(t, authRequest(t, &fakeAuth{}, false, "/api/v1/admin/login", `{"username":"robyn","password":"x"}`))
	if c.Name != "kea_session" || c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Errorf("dev cookie = %s, Secure %v, HttpOnly %v, SameSite %v", c.Name, c.Secure, c.HttpOnly, c.SameSite)
	}
}

func TestLoginErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		body     string
		wantCode int
		wantBody string
	}{
		{"wrong credentials", services.ErrInvalidCredentials, `{"username":"robyn","password":"x"}`, http.StatusUnauthorized, "Wrong username or password."},
		{"internal error hidden", errors.New("db password=secret"), `{"username":"robyn","password":"x"}`, http.StatusInternalServerError, "Something went wrong"},
		{"bad JSON", nil, `{"username":`, http.StatusBadRequest, "could not be read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := authRequest(t, &fakeAuth{loginErr: tt.err}, true, "/api/v1/admin/login", tt.body)
			if rec.Code != tt.wantCode || !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s, want %d containing %q", rec.Code, rec.Body.String(), tt.wantCode, tt.wantBody)
			}
			if strings.Contains(rec.Body.String(), "secret") {
				t.Error("internal details leaked")
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Error("a cookie was set on a failed login")
			}
		})
	}
}

func TestLogout(t *testing.T) {
	auth := &fakeAuth{}
	rec := authRequest(t, auth, true, "/api/v1/admin/logout", "",
		&http.Cookie{Name: "__Host-kea_session", Value: "the-token"})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
	if len(auth.loggedOut) != 1 || auth.loggedOut[0] != "the-token" {
		t.Errorf("Logout called with %v, want the cookie's token", auth.loggedOut)
	}
	c := sessionCookieOf(t, rec)
	if c.Value != "" || c.MaxAge >= 0 {
		t.Errorf("cookie not deleted: value %q, Max-Age %d", c.Value, c.MaxAge)
	}
}

// Even when the database fails, the browser forgets the session.
func TestLogoutErrorStillDeletesCookie(t *testing.T) {
	rec := authRequest(t, &fakeAuth{logoutErr: errors.New("db down")}, true, "/api/v1/admin/logout", "",
		&http.Cookie{Name: "__Host-kea_session", Value: "the-token"})
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if c := sessionCookieOf(t, rec); c.MaxAge >= 0 {
		t.Error("cookie not deleted")
	}
}

func TestLoginRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(Dependencies{Auth: &fakeAuth{loginErr: services.ErrInvalidCredentials}}, Options{})
	try := func(path, body, ip string) int {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := 1; i <= LoginBurst; i++ {
		if code := try("/api/v1/admin/login", `{"username":"robyn","password":"guess"}`, "203.0.113.9"); code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status %d, want 401", i, code)
		}
	}
	if code := try("/api/v1/admin/login", `{"username":"robyn","password":"guess"}`, "203.0.113.9"); code != http.StatusTooManyRequests {
		t.Errorf("attempt %d: status %d, want 429", LoginBurst+1, code)
	}
	// Another visitor is not affected.
	if code := try("/api/v1/admin/login", `{"username":"robyn","password":"guess"}`, "203.0.113.10"); code != http.StatusUnauthorized {
		t.Errorf("other IP: status %d, want 401", code)
	}
}

func TestMe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth := &fakeAuth{admin: &models.AdminUser{ID: 1, Username: "robyn"}}
	router := NewRouter(Dependencies{Auth: auth}, Options{Production: true, AllowedOrigins: []string{"https://example.com"}})

	get := func(cookies ...*http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/me", nil)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	rec := get(&http.Cookie{Name: "__Host-kea_session", Value: "the-token"})
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"username":"robyn"}` {
		t.Errorf("signed in: %d %s", rec.Code, rec.Body.String())
	}
	tests := map[string][]*http.Cookie{
		"no cookie":       nil,
		"wrong token":     {{Name: "__Host-kea_session", Value: "stolen-guess"}},
		"dev cookie name": {{Name: "kea_session", Value: "the-token"}}, // production reads only __Host-
	}
	for name, cookies := range tests {
		if rec := get(cookies...); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, rec.Code)
		}
	}
}
