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

// TourAdmin lists and answers tour requests. services.TourAdminService
// implements it.
type TourAdmin interface {
	List(ctx context.Context, in services.ListInput) (*services.TourList, error)
	Decide(ctx context.Context, id int64, in services.TourDecision) (*models.TourRequest, error)
	Delete(ctx context.Context, id int64) error
	Export(ctx context.Context, month string) (*services.TourExport, error)
}

// AdminTourHandler serves the admin routes of tour requests.
type AdminTourHandler struct {
	tours TourAdmin
}

// NewAdminTourHandler returns an AdminTourHandler using tours.
func NewAdminTourHandler(tours TourAdmin) *AdminTourHandler {
	return &AdminTourHandler{tours: tours}
}

// List serves GET /admin/tours?status=&limit=&offset=.
func (h *AdminTourHandler) List(c *gin.Context) {
	list, err := h.tours.List(c.Request.Context(), services.ListInput{
		Status: c.Query("status"),
		Limit:  c.Query("limit"),
		Offset: c.Query("offset"),
	})
	if err != nil {
		writeServiceError(c, "list tours", err)
		return
	}
	c.JSON(http.StatusOK, list)
}

// Decide serves PATCH /admin/tours/:id: confirm with a date, or decline.
func (h *AdminTourHandler) Decide(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var in services.TourDecision
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The request could not be read."})
		return
	}

	tour, err := h.tours.Decide(c.Request.Context(), id, in)
	if err != nil {
		writeServiceError(c, "decide tour", err)
		return
	}
	slog.Info("tour request decided", "id", tour.ID, "status", tour.Status,
		"admin_id", middleware.CurrentAdmin(c).ID)
	c.JSON(http.StatusOK, tour)
}

// Export serves GET /admin/tours/export?month=YYYY-MM: the monthly report
// of tour requests, downloaded as a CSV file.
func (h *AdminTourHandler) Export(c *gin.Context) {
	export, err := h.tours.Export(c.Request.Context(), c.Query("month"))
	if err != nil {
		writeServiceError(c, "export tours", err)
		return
	}
	slog.Info("tour report exported", "month", c.Query("month"), "count", export.Count,
		"admin_id", middleware.CurrentAdmin(c).ID)
	c.Header("Content-Disposition", `attachment; filename="`+export.Filename+`"`)
	c.Data(http.StatusOK, "text/csv; charset=utf-8", export.Data)
}
