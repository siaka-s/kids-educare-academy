package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// Reviews creates and lists reviews. *services.ReviewService implements it.
type Reviews interface {
	Create(ctx context.Context, in services.ReviewInput) (*models.Review, error)
	ListPublic(ctx context.Context) (*services.PublicReviews, error)
}

// ReviewHandler serves the public review form and the published reviews.
type ReviewHandler struct {
	reviews Reviews
}

// NewReviewHandler returns a ReviewHandler using reviews.
func NewReviewHandler(reviews Reviews) *ReviewHandler {
	return &ReviewHandler{reviews: reviews}
}

// Create handles POST /api/v1/reviews.
func (h *ReviewHandler) Create(c *gin.Context) {
	createFrom(c, "review", h.reviews.Create, func(r *models.Review) int64 { return r.ID })
}

// List handles GET /api/v1/reviews: approved reviews only.
func (h *ReviewHandler) List(c *gin.Context) {
	out, err := h.reviews.ListPublic(c.Request.Context())
	if err != nil {
		slog.Error("list public reviews", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Reviews are unavailable right now."})
		return
	}
	c.JSON(http.StatusOK, out)
}
