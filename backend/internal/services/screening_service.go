package services

import (
	"time"

	"pep_checker_app/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type ScreeningService struct {
	db *sqlx.DB
}

func NewScreeningService(db *sqlx.DB) *ScreeningService {
	return &ScreeningService{db: db}
}

func (s *ScreeningService) GetScreenings(filters map[string]interface{}) ([]models.PEPScreening, error) {
	query := `SELECT * FROM pep_screenings WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	if name, ok := filters["name"].(string); ok && name != "" {
		query += ` AND name ILIKE $` + string(rune('0'+argPos))
		args = append(args, "%"+name+"%")
		argPos++
	}

	query += " ORDER BY screening_date DESC LIMIT 100"

	var screenings []models.PEPScreening
	err := s.db.Select(&screenings, query, args...)
	if err != nil {
		return nil, err
	}

	// Load related data
	for i := range screenings {
		if screenings[i].NationalityID != nil {
			var country models.Country
			err := s.db.Get(&country, "SELECT * FROM countries WHERE id = $1", screenings[i].NationalityID)
			if err == nil {
				screenings[i].Nationality = &country
			}
		}
		if screenings[i].MatchedPEPID != nil {
			pep, err := NewPEPService(s.db).GetPEP(*screenings[i].MatchedPEPID)
			if err == nil {
				screenings[i].MatchedPEP = pep
			}
		}
	}

	return screenings, nil
}

func (s *ScreeningService) GetScreening(id uuid.UUID) (*models.PEPScreening, error) {
	var screening models.PEPScreening
	err := s.db.Get(&screening, "SELECT * FROM pep_screenings WHERE id = $1", id)
	if err != nil {
		return nil, err
	}

	// Load related data
	if screening.NationalityID != nil {
		var country models.Country
		err := s.db.Get(&country, "SELECT * FROM countries WHERE id = $1", screening.NationalityID)
		if err == nil {
			screening.Nationality = &country
		}
	}
	if screening.MatchedPEPID != nil {
		pep, err := NewPEPService(s.db).GetPEP(*screening.MatchedPEPID)
		if err == nil {
			screening.MatchedPEP = pep
		}
	}

	return &screening, nil
}

func (s *ScreeningService) CreateScreening(screening *models.PEPScreening) error {
	screening.ID = uuid.New()
	screening.ScreeningDate = time.Now()
	screening.CreatedAt = time.Now()
	screening.UpdatedAt = time.Now()

	query := `INSERT INTO pep_screenings (
		id, name, date_of_birth, nationality_id, screening_date, screening_type,
		trigger_reason, result, matched_pep_id, confidence_score, screened_by_id,
		screening_method, database_used, evidence_refs, notes, created_at, updated_at
	) VALUES (
		:id, :name, :date_of_birth, :nationality_id, :screening_date, :screening_type,
		:trigger_reason, :result, :matched_pep_id, :confidence_score, :screened_by_id,
		:screening_method, :database_used, :evidence_refs, :notes, :created_at, :updated_at
	)`

	_, err := s.db.NamedExec(query, screening)
	return err
}

func (s *ScreeningService) ScreenName(screeningID uuid.UUID) error {
	screening, err := s.GetScreening(screeningID)
	if err != nil {
		return err
	}

	// Step 1: Search internal PEP database
	pepService := NewPEPService(s.db)
	peps, err := pepService.GetPEPs(map[string]interface{}{
		"name": screening.Name,
	})
	if err != nil {
		return err
	}

	if len(peps) > 0 {
		result := "possible"
		if len(peps) == 1 {
			result = "match"
			screening.MatchedPEPID = &peps[0].ID
			screening.MatchedPEP = &peps[0]
		}
		screening.Result = &result
		screening.ScreeningMethod = "database"
		screening.UpdatedAt = time.Now()

		updateQuery := `UPDATE pep_screenings SET
			result = :result, matched_pep_id = :matched_pep_id, screening_method = :screening_method,
			updated_at = :updated_at
			WHERE id = :id`

		_, err = s.db.NamedExec(updateQuery, screening)
		return err
	}

	// Step 2: If no match, would call AI service (handled by handler)
	// For now, just mark as no match
	noMatch := "no_match"
	screening.Result = &noMatch
	screening.ScreeningMethod = "database"
	screening.UpdatedAt = time.Now()

	updateQuery := `UPDATE pep_screenings SET
		result = :result, screening_method = :screening_method, updated_at = :updated_at
		WHERE id = :id`

	_, err = s.db.NamedExec(updateQuery, screening)
	return err
}


