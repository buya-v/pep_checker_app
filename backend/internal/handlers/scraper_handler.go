package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) StartScraping(c *gin.Context) {
	var req struct {
		MaxPages int `json:"max_pages"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Start scraping job (would be async in production)
	c.JSON(http.StatusOK, gin.H{
		"message": "Scraping job started",
		"max_pages": req.MaxPages,
	})
}

func (h *Handler) GetScrapingResults(c *gin.Context) {
	// Return scraping results
	c.JSON(http.StatusOK, gin.H{
		"results": []interface{}{},
	})
}

func (h *Handler) GetCountries(c *gin.Context) {
	// This would query the countries table
	// For now, return a placeholder
	c.JSON(http.StatusOK, []map[string]interface{}{
		{"id": "1", "code": "MN", "name": "Mongolia"},
		{"id": "2", "code": "US", "name": "United States"},
	})
}


