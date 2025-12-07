package handlers

import (
	"net/http"

	"pep_checker_app/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Handler) GetScreenings(c *gin.Context) {
	filters := make(map[string]interface{})
	if name := c.Query("name"); name != "" {
		filters["name"] = name
	}

	screenings, err := h.screeningService.GetScreenings(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, screenings)
}

func (h *Handler) GetScreening(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	screening, err := h.screeningService.GetScreening(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Screening not found"})
		return
	}

	c.JSON(http.StatusOK, screening)
}

func (h *Handler) CreateScreening(c *gin.Context) {
	var screening models.PEPScreening
	if err := c.ShouldBindJSON(&screening); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default user ID (in production, get from auth context)
	if screening.ScreenedByID == uuid.Nil {
		// This should come from authenticated user
		screening.ScreenedByID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	}

	if err := h.screeningService.CreateScreening(&screening); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, screening)
}

func (h *Handler) ScreenName(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := h.screeningService.ScreenName(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	screening, _ := h.screeningService.GetScreening(id)
	c.JSON(http.StatusOK, screening)
}


