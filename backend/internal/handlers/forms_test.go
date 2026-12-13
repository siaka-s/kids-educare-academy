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

type fakeEnrollments struct{ err error }

func (f fakeEnrollments) Create(_ context.Context, _ services.EnrollmentInput) (*models.EnrollmentInquiry, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &models.EnrollmentInquiry{ID: 7}, nil
}

type fakeContacts struct{ err error }

func (f fakeContacts) Create(_ context.Context, _ services.ContactInput) (*models.ContactMessage, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &models.ContactMessage{ID: 9}, nil
}

func post(t *testing.T, deps Dependencies, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	NewRouter(deps, Options{}).ServeHTTP(rec, req)
	return rec
}

func TestFormRoutes(t *testing.T) {
	invalid := &services.ValidationError{Fields: map[string]string{"x": "bad"}}

	tests := []struct {
		name     string
		deps     Dependencies
		path     string
		body     string
		wantCode int
	}{
		{"enrollment ok", Dependencies{Enrollments: fakeEnrollments{}}, "/api/v1/enrollments", `{"child_age_months":14}`, http.StatusCreated},
		{"enrollment invalid", Dependencies{Enrollments: fakeEnrollments{err: invalid}}, "/api/v1/enrollments", `{}`, http.StatusBadRequest},
		{"enrollment age as text", Dependencies{Enrollments: fakeEnrollments{}}, "/api/v1/enrollments", `{"child_age_months":"14"}`, http.StatusBadRequest},
		{"contact ok", Dependencies{Contacts: fakeContacts{}}, "/api/v1/contact", `{"name":"Jane"}`, http.StatusCreated},
		{"contact invalid", Dependencies{Contacts: fakeContacts{err: invalid}}, "/api/v1/contact", `{}`, http.StatusBadRequest},
		{"contact bad JSON", Dependencies{Contacts: fakeContacts{}}, "/api/v1/contact", `not json`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := post(t, tt.deps, tt.path, tt.body)
			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d (body %s)", rec.Code, tt.wantCode, rec.Body.String())
			}
		})
	}
}
