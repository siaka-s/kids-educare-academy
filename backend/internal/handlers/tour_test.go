package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

type fakeTours struct {
	err    error
	called bool
}

func (f *fakeTours) Create(_ context.Context, _ services.TourInput) (*models.TourRequest, error) {
	f.called = true
	if f.err != nil {
		return nil, f.err
	}
	return &models.TourRequest{ID: 42}, nil
}

func postTour(t *testing.T, tours TourCreator, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := NewRouter(Dependencies{DB: fakePinger{}, Tours: tours}, Options{})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tours", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return body
}

func TestCreateTourSuccess(t *testing.T) {
	rec := postTour(t, &fakeTours{}, `{"parent_name":"Jane"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if body := decode(t, rec); body["status"] != "received" {
		t.Errorf("body = %v", body)
	}
}

func TestCreateTourValidationError(t *testing.T) {
	tours := &fakeTours{err: &services.ValidationError{Fields: map[string]string{"email": "Please enter a valid email address."}}}
	rec := postTour(t, tours, `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	fields, ok := decode(t, rec)["fields"].(map[string]any)
	if !ok || fields["email"] == nil {
		t.Errorf("body = %s, want a fields.email message", rec.Body.String())
	}
}

func TestCreateTourInternalErrorHidesDetails(t *testing.T) {
	rec := postTour(t, &fakeTours{err: errors.New("pq: secret internal detail")}, `{}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("internal error leaked to client: %s", rec.Body.String())
	}
}

func TestCreateTourBadJSON(t *testing.T) {
	tours := &fakeTours{}
	rec := postTour(t, tours, `{"parent_name":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if tours.called {
		t.Error("service called with an unreadable body")
	}
}

func TestCreateTourBodyTooLarge(t *testing.T) {
	tours := &fakeTours{}
	big := `{"message":"` + strings.Repeat("a", 20<<10) + `"}`
	rec := postTour(t, tours, big)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if tours.called {
		t.Error("service called with an oversized body")
	}
}
