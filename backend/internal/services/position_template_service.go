package services

import (
	"pep_checker_app/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"time"
)

type PositionTemplateService struct {
	db *sqlx.DB
}

func NewPositionTemplateService(db *sqlx.DB) *PositionTemplateService {
	return &PositionTemplateService{db: db}
}

func (s *PositionTemplateService) GetPositionTemplates(filters map[string]interface{}) ([]models.PEPPositionTemplate, error) {
	query := `SELECT * FROM pep_position_templates WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	if countryID, ok := filters["country_id"].(string); ok && countryID != "" {
		id, _ := uuid.Parse(countryID)
		query += ` AND country_id = $` + string(rune('0'+argPos))
		args = append(args, id)
		argPos++
	}

	if category, ok := filters["category"].(string); ok && category != "" {
		query += ` AND category = $` + string(rune('0'+argPos))
		args = append(args, category)
		argPos++
	}

	query += " ORDER BY country_id, name"

	var templates []models.PEPPositionTemplate
	err := s.db.Select(&templates, query, args...)
	if err != nil {
		return nil, err
	}

	return templates, nil
}

func (s *PositionTemplateService) GetPositionTemplate(id uuid.UUID) (*models.PEPPositionTemplate, error) {
	var template models.PEPPositionTemplate
	err := s.db.Get(&template, "SELECT * FROM pep_position_templates WHERE id = $1", id)
	if err != nil {
		return nil, err
	}

	return &template, nil
}

func (s *PositionTemplateService) CreatePositionTemplate(template *models.PEPPositionTemplate) error {
	template.ID = uuid.New()
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()

	query := `INSERT INTO pep_position_templates (
		id, name, category, country_id, year, notes, active, created_at, updated_at
	) VALUES (
		:id, :name, :category, :country_id, :year, :notes, :active, :created_at, :updated_at
	)`

	_, err := s.db.NamedExec(query, template)
	return err
}

func (s *PositionTemplateService) UpdatePositionTemplate(id uuid.UUID, template *models.PEPPositionTemplate) error {
	template.ID = id
	template.UpdatedAt = time.Now()

	query := `UPDATE pep_position_templates SET
		name = :name, category = :category, country_id = :country_id, year = :year,
		notes = :notes, active = :active, updated_at = :updated_at
		WHERE id = :id`

	_, err := s.db.NamedExec(query, template)
	return err
}

func (s *PositionTemplateService) DeletePositionTemplate(id uuid.UUID) error {
	_, err := s.db.Exec("DELETE FROM pep_position_templates WHERE id = $1", id)
	return err
}


