package handlers

import (
	"net/http"

	"pep_checker_app/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Handler) GetPositionTemplates(c *gin.Context) {
	filters := make(map[string]interface{})
	if countryID := c.Query("country_id"); countryID != "" {
		filters["country_id"] = countryID
	}
	if category := c.Query("category"); category != "" {
		filters["category"] = category
	}

	templates, err := h.positionTemplateService.GetPositionTemplates(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, templates)
}

func (h *Handler) GetPositionTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	template, err := h.positionTemplateService.GetPositionTemplate(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Position template not found"})
		return
	}

	c.JSON(http.StatusOK, template)
}

func (h *Handler) CreatePositionTemplate(c *gin.Context) {
	var template models.PEPPositionTemplate
	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.positionTemplateService.CreatePositionTemplate(&template); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, template)
}

func (h *Handler) UpdatePositionTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var template models.PEPPositionTemplate
	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.positionTemplateService.UpdatePositionTemplate(id, &template); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	updatedTemplate, _ := h.positionTemplateService.GetPositionTemplate(id)
	c.JSON(http.StatusOK, updatedTemplate)
}

func (h *Handler) DeletePositionTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := h.positionTemplateService.DeletePositionTemplate(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Position template deleted successfully"})
}


