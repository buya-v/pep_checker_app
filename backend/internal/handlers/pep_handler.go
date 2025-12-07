package handlers

import (
	"net/http"
	"strconv"

	"pep_checker_app/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Handler) GetPEPs(c *gin.Context) {
	filters := make(map[string]interface{})

	if name := c.Query("name"); name != "" {
		filters["name"] = name
	}
	if nationalityID := c.Query("nationality_id"); nationalityID != "" {
		filters["nationality_id"] = nationalityID
	}
	if position := c.Query("position"); position != "" {
		filters["position"] = position
	}
	if riskLevel := c.Query("risk_level"); riskLevel != "" {
		filters["risk_level"] = riskLevel
	}
	if status := c.Query("status"); status != "" {
		filters["status"] = status
	}
	if activeStr := c.Query("active"); activeStr != "" {
		active, _ := strconv.ParseBool(activeStr)
		filters["active"] = active
	}

	peps, err := h.pepService.GetPEPs(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, peps)
}

func (h *Handler) GetPEP(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	pep, err := h.pepService.GetPEP(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "PEP not found"})
		return
	}

	c.JSON(http.StatusOK, pep)
}

func (h *Handler) CreatePEP(c *gin.Context) {
	var pep models.PEPPerson
	if err := c.ShouldBindJSON(&pep); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.pepService.CreatePEP(&pep); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, pep)
}

func (h *Handler) UpdatePEP(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var pep models.PEPPerson
	if err := c.ShouldBindJSON(&pep); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.pepService.UpdatePEP(id, &pep); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	updatedPEP, _ := h.pepService.GetPEP(id)
	c.JSON(http.StatusOK, updatedPEP)
}

func (h *Handler) DeletePEP(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := h.pepService.DeletePEP(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PEP deleted successfully"})
}

func (h *Handler) GetPEPRelationships(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	relationships, err := h.pepService.GetPEPRelationships(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, relationships)
}

func (h *Handler) ScheduleEDDReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := h.pepService.ScheduleEDDReview(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pep, _ := h.pepService.GetPEP(id)
	c.JSON(http.StatusOK, pep)
}

func (h *Handler) RequestApproval(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req struct {
		UserID uuid.UUID `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.pepService.RequestApproval(id, req.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pep, _ := h.pepService.GetPEP(id)
	c.JSON(http.StatusOK, pep)
}

func (h *Handler) VerifyWithXacxom(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	result, err := h.scraperService.VerifyPEPWithXacxom(id, h.pepService)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}


