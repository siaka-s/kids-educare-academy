package handlers

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// EnrollmentCreator creates enrollment inquiries. *services.EnrollmentService implements it.
type EnrollmentCreator interface {
	Create(ctx context.Context, in services.EnrollmentInput) (*models.EnrollmentInquiry, error)
}

// EnrollmentHandler serves the public enrollment inquiry form.
type EnrollmentHandler struct {
	enrollments EnrollmentCreator
}

// NewEnrollmentHandler returns an EnrollmentHandler using enrollments.
func NewEnrollmentHandler(enrollments EnrollmentCreator) *EnrollmentHandler {
	return &EnrollmentHandler{enrollments: enrollments}
}

// Create handles POST /api/v1/enrollments.
func (h *EnrollmentHandler) Create(c *gin.Context) {
	createFrom(c, "enrollment inquiry", h.enrollments.Create,
		func(e *models.EnrollmentInquiry) int64 { return e.ID })
}
