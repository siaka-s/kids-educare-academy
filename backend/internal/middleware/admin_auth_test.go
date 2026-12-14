package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

type fakeAuthenticator struct {
	admin *models.AdminUser
	err   error
	got   string // token received
}

func (f *fakeAuthenticator) Authenticate(_ context.Context, token string) (*models.AdminUser, error) {
	f.got = token
	return f.admin, f.err
}

// protectedRouter has one route behind RequireAdmin; reached records
// whether its handler ran.
func protectedRouter(auth SessionAuthenticator, reached *bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/secret", RequireAdmin(auth, "session"), func(c *gin.Context) {
		*reached = true
		c.String(http.StatusOK, "hello "+CurrentAdmin(c).Username)
	})
	return r
}

func TestRequireAdminLetsSignedInAdminThrough(t *testing.T) {
	auth := &fakeAuthenticator{admin: &models.AdminUser{ID: 1, Username: "robyn"}}
	var reached bool
	req := httptest.NewRequest(http.MethodGet, "/secret", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: "tok"})
	rec := httptest.NewRecorder()
	protectedRouter(auth, &reached).ServeHTTP(rec, req)

	if !reached || rec.Code != http.StatusOK || rec.Body.String() != "hello robyn" {
		t.Errorf("reached = %v, got %d %q", reached, rec.Code, rec.Body.String())
	}
	if auth.got != "tok" {
		t.Errorf("token checked = %q, want the cookie value", auth.got)
	}
}

func TestRequireAdminRefuses(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		cookie   bool
		wantCode int
	}{
		{"no cookie", models.ErrNotSignedIn, false, http.StatusUnauthorized},
		{"invalid or expired session", models.ErrNotSignedIn, true, http.StatusUnauthorized},
		{"database down", errors.New("db password=secret"), true, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reached bool
			req := httptest.NewRequest(http.MethodGet, "/secret", nil)
			if tt.cookie {
				req.AddCookie(&http.Cookie{Name: "session", Value: "tok"})
			}
			rec := httptest.NewRecorder()
			protectedRouter(&fakeAuthenticator{err: tt.err}, &reached).ServeHTTP(rec, req)

			if reached {
				t.Fatal("the protected handler ran")
			}
			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if strings.Contains(rec.Body.String(), "secret") {
				t.Error("internal details leaked")
			}
		})
	}
}
