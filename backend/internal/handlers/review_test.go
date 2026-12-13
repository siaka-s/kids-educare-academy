package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

type fakeReviews struct {
	createErr error
	listErr   error
}

func (f fakeReviews) Create(_ context.Context, _ services.ReviewInput) (*models.Review, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &models.Review{ID: 5}, nil
}

func (f fakeReviews) ListPublic(_ context.Context) (*services.PublicReviews, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return &services.PublicReviews{
		Reviews:       []services.PublicReview{{AuthorName: "Jane D.", Rating: 5, Comment: "Great"}},
		Count:         1,
		AverageRating: 5,
	}, nil
}

func getReviews(t *testing.T, reviews Reviews) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	NewRouter(Dependencies{Reviews: reviews}, Options{}).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/reviews", nil))
	return rec
}

func TestListReviews(t *testing.T) {
	rec := getReviews(t, fakeReviews{})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := decode(t, rec)
	if body["count"] != float64(1) || body["average_rating"] != float64(5) {
		t.Errorf("body = %v", body)
	}
}

func TestListReviewsErrorHidesDetails(t *testing.T) {
	rec := getReviews(t, fakeReviews{listErr: errors.New("secret db detail")})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("internal error leaked: %s", rec.Body.String())
	}
}

func TestCreateReviewRoute(t *testing.T) {
	invalid := &services.ValidationError{Fields: map[string]string{"rating": "bad"}}
	tests := []struct {
		name     string
		reviews  fakeReviews
		body     string
		wantCode int
	}{
		{"ok", fakeReviews{}, `{"author_name":"Jane","rating":5,"comment":"Great"}`, http.StatusCreated},
		{"invalid", fakeReviews{createErr: invalid}, `{}`, http.StatusBadRequest},
		{"rating as text", fakeReviews{}, `{"rating":"five"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := post(t, Dependencies{Reviews: tt.reviews}, "/api/v1/reviews", tt.body)
			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
		})
	}
}
