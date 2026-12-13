package handlers

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// ContactCreator creates contact messages. *services.ContactService implements it.
type ContactCreator interface {
	Create(ctx context.Context, in services.ContactInput) (*models.ContactMessage, error)
}

// ContactHandler serves the public contact form.
type ContactHandler struct {
	contacts ContactCreator
}

// NewContactHandler returns a ContactHandler using contacts.
func NewContactHandler(contacts ContactCreator) *ContactHandler {
	return &ContactHandler{contacts: contacts}
}

// Create handles POST /api/v1/contact.
func (h *ContactHandler) Create(c *gin.Context) {
	createFrom(c, "contact message", h.contacts.Create,
		func(m *models.ContactMessage) int64 { return m.ID })
}
