package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/middleware"
	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// EnrollmentAdmin lists enrollment inquiries and sets their status.
// services.EnrollmentAdminService implements it.
type EnrollmentAdmin interface {
	List(ctx context.Context, in services.ListInput) (*services.EnrollmentList, error)
	SetStatus(ctx context.Context, id int64, in services.StatusUpdate) (*models.EnrollmentInquiry, error)
	Delete(ctx context.Context, id int64) error
}

// ContactAdmin lists contact messages and sets their status.
// services.ContactAdminService implements it.
type ContactAdmin interface {
	List(ctx context.Context, in services.ListInput) (*services.ContactList, error)
	SetStatus(ctx context.Context, id int64, in services.StatusUpdate) (*models.ContactMessage, error)
	Delete(ctx context.Context, id int64) error
}

// AdminEnrollmentHandler serves the admin routes of enrollment inquiries.
type AdminEnrollmentHandler struct{ enrollments EnrollmentAdmin }

// NewAdminEnrollmentHandler returns an AdminEnrollmentHandler using enrollments.
func NewAdminEnrollmentHandler(enrollments EnrollmentAdmin) *AdminEnrollmentHandler {
	return &AdminEnrollmentHandler{enrollments: enrollments}
}

// List serves GET /admin/enrollments?status=&limit=&offset=.
func (h *AdminEnrollmentHandler) List(c *gin.Context) {
	list, err := h.enrollments.List(c.Request.Context(), listInput(c))
	if err != nil {
		writeServiceError(c, "list enrollment inquiries", err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// SetStatus serves PATCH /admin/enrollments/:id: {"status":"handled"} or "new".
func (h *AdminEnrollmentHandler) SetStatus(c *gin.Context) {
	id, in, ok := statusRequest(c)
	if !ok {
		return
	}
	item, err := h.enrollments.SetStatus(c.Request.Context(), id, in)
	if err != nil {
		writeServiceError(c, "update enrollment inquiry", err)
		return
	}
	slog.Info("enrollment inquiry updated", "id", item.ID, "status", item.Status,
		"admin_id", middleware.CurrentAdmin(c).ID)
	c.JSON(http.StatusOK, item)
}

// AdminContactHandler serves the admin routes of contact messages.
type AdminContactHandler struct{ contacts ContactAdmin }

// NewAdminContactHandler returns an AdminContactHandler using contacts.
func NewAdminContactHandler(contacts ContactAdmin) *AdminContactHandler {
	return &AdminContactHandler{contacts: contacts}
}

// List serves GET /admin/contacts?status=&limit=&offset=.
func (h *AdminContactHandler) List(c *gin.Context) {
	list, err := h.contacts.List(c.Request.Context(), listInput(c))
	if err != nil {
		writeServiceError(c, "list contact messages", err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// SetStatus serves PATCH /admin/contacts/:id: {"status":"handled"} or "new".
func (h *AdminContactHandler) SetStatus(c *gin.Context) {
	id, in, ok := statusRequest(c)
	if !ok {
		return
	}
	item, err := h.contacts.SetStatus(c.Request.Context(), id, in)
	if err != nil {
		writeServiceError(c, "update contact message", err)
		return
	}
	slog.Info("contact message updated", "id", item.ID, "status", item.Status,
		"admin_id", middleware.CurrentAdmin(c).ID)
	c.JSON(http.StatusOK, item)
}

// listInput reads the query string of an admin list.
func listInput(c *gin.Context) services.ListInput {
	return services.ListInput{Status: c.Query("status"), Limit: c.Query("limit"), Offset: c.Query("offset")}
}

// statusRequest reads the id in the path and the JSON body of a status
// change. On failure it has already answered (404 or 400).
func statusRequest(c *gin.Context) (int64, services.StatusUpdate, bool) {
	var in services.StatusUpdate
	id, ok := pathID(c)
	if !ok {
		return 0, in, false
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The request could not be read."})
		return 0, in, false
	}
	return id, in, true
}

// ReviewAdmin lists reviews and moderates them.
// services.ReviewAdminService implements it.
type ReviewAdmin interface {
	List(ctx context.Context, in services.ListInput) (*services.ReviewList, error)
	SetStatus(ctx context.Context, id int64, in services.StatusUpdate) (*models.Review, error)
}

// AdminReviewHandler serves the admin routes of reviews.
type AdminReviewHandler struct{ reviews ReviewAdmin }

// NewAdminReviewHandler returns an AdminReviewHandler using reviews.
func NewAdminReviewHandler(reviews ReviewAdmin) *AdminReviewHandler {
	return &AdminReviewHandler{reviews: reviews}
}

// List serves GET /admin/reviews?status=&limit=&offset=.
func (h *AdminReviewHandler) List(c *gin.Context) {
	list, err := h.reviews.List(c.Request.Context(), listInput(c))
	if err != nil {
		writeServiceError(c, "list reviews", err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// SetStatus serves PATCH /admin/reviews/:id: {"status":"approved"} or "rejected".
func (h *AdminReviewHandler) SetStatus(c *gin.Context) {
	id, in, ok := statusRequest(c)
	if !ok {
		return
	}
	rev, err := h.reviews.SetStatus(c.Request.Context(), id, in)
	if err != nil {
		writeServiceError(c, "moderate review", err)
		return
	}
	slog.Info("review moderated", "id", rev.ID, "status", rev.Status,
		"admin_id", middleware.CurrentAdmin(c).ID)
	c.JSON(http.StatusOK, rev)
}

// deleteRequest serves DELETE /admin/<what>/:id: 204 once deleted, 404 if
// there is no such request. Only the id is logged, never what it held.
func deleteRequest(c *gin.Context, what string, del func(context.Context, int64) error) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := del(c.Request.Context(), id); err != nil {
		writeServiceError(c, "delete "+what, err)
		return
	}
	slog.Info(what+" deleted", "id", id, "admin_id", middleware.CurrentAdmin(c).ID)
	c.Status(http.StatusNoContent)
}

// Delete serves DELETE /admin/tours/:id.
func (h *AdminTourHandler) Delete(c *gin.Context) { deleteRequest(c, "tour request", h.tours.Delete) }

// Delete serves DELETE /admin/enrollments/:id.
func (h *AdminEnrollmentHandler) Delete(c *gin.Context) {
	deleteRequest(c, "enrollment inquiry", h.enrollments.Delete)
}

// Delete serves DELETE /admin/contacts/:id.
func (h *AdminContactHandler) Delete(c *gin.Context) {
	deleteRequest(c, "contact message", h.contacts.Delete)
}
