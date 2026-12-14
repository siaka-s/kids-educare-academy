package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// createFrom runs the steps shared by every public form:
// read the JSON body, drop spam caught by the honeypot,
// call the service, answer 201, 400 or 500.
// Only the new row's ID is logged, never the personal data it contains.
func createFrom[In, Out any](
	c *gin.Context,
	what string,
	create func(context.Context, In) (Out, error),
	idOf func(Out) int64,
) {
	var in In
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The request could not be read."})
		return
	}

	// Honeypot filled in: a bot. Answer as if all went well, so it does not
	// learn it was caught, but save nothing and send no e-mail.
	if form, ok := any(in).(interface{ IsBot() bool }); ok && form.IsBot() {
		slog.Warn("spam blocked by honeypot", "form", what)
		c.JSON(http.StatusCreated, gin.H{"status": "received"})
		return
	}

	created, err := create(c.Request.Context(), in)
	if err != nil {
		writeServiceError(c, "create "+what, err)
		return
	}

	slog.Info(what+" created", "id", idOf(created))
	c.JSON(http.StatusCreated, gin.H{"status": "received"})
}

// writeServiceError turns a service error into an HTTP response.
// Internal details are logged, never sent to the client.
func writeServiceError(c *gin.Context, action string, err error) {
	var invalid *services.ValidationError
	if errors.As(err, &invalid) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Some fields are invalid.",
			"fields": invalid.Fields,
		})
		return
	}
	if errors.Is(err, models.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "This item does not exist (it may have been deleted)."})
		return
	}
	slog.Error(action, "error", err)
	c.JSON(http.StatusInternalServerError, gin.H{
		"error": "Something went wrong. Please try again or call us.",
	})
}

// pathID reads the :id of the URL. An ID that is not a positive number
// cannot exist: it answers 404, like an unknown ID.
func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "This item does not exist (it may have been deleted)."})
		return 0, false
	}
	return id, true
}
