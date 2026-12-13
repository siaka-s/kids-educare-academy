package handlers

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// TourCreator creates tour requests. *services.TourService implements it.
type TourCreator interface {
	Create(ctx context.Context, in services.TourInput) (*models.TourRequest, error)
}

// TourHandler serves the public tour request form.
type TourHandler struct {
	tours TourCreator
}

// NewTourHandler returns a TourHandler using tours.
func NewTourHandler(tours TourCreator) *TourHandler {
	return &TourHandler{tours: tours}
}

// Create handles POST /api/v1/tours.
func (h *TourHandler) Create(c *gin.Context) {
	createFrom(c, "tour request", h.tours.Create, func(t *models.TourRequest) int64 { return t.ID })
}
