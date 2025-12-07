package handlers

import (
	"pep_checker_app/internal/services"

	"github.com/jmoiron/sqlx"
)

type Handler struct {
	pepService       *services.PEPService
	relationshipService *services.RelationshipService
	screeningService *services.ScreeningService
	aiService        *services.AIService
	scraperService   *services.ScraperService
	positionTemplateService *services.PositionTemplateService
}

func NewHandler(db *sqlx.DB) *Handler {
	return &Handler{
		pepService:            services.NewPEPService(db),
		relationshipService:   services.NewRelationshipService(db),
		screeningService:      services.NewScreeningService(db),
		aiService:             services.NewAIService(),
		scraperService:        services.NewScraperService(),
		positionTemplateService: services.NewPositionTemplateService(db),
	}
}


