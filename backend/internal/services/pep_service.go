package services

import (
	"fmt"
	"time"

	"pep_checker_app/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type PEPService struct {
	db *sqlx.DB
}

func NewPEPService(db *sqlx.DB) *PEPService {
	return &PEPService{db: db}
}

func (s *PEPService) GetPEPs(filters map[string]interface{}) ([]models.PEPPerson, error) {
	query := `SELECT p.*
		FROM pep_persons p
		WHERE 1=1`

	args := []interface{}{}
	argPos := 1

	if name, ok := filters["name"].(string); ok && name != "" {
		query += fmt.Sprintf(" AND (p.name ILIKE $%d OR p.name_phonetic = $%d)", argPos, argPos+1)
		args = append(args, "%"+name+"%", name)
		argPos += 2
	}

	if nationalityID, ok := filters["nationality_id"].(string); ok && nationalityID != "" {
		query += fmt.Sprintf(" AND p.nationality_id = $%d", argPos)
		args = append(args, nationalityID)
		argPos++
	}

	if position, ok := filters["position"].(string); ok && position != "" {
		query += fmt.Sprintf(" AND p.position = $%d", argPos)
		args = append(args, position)
		argPos++
	}

	if riskLevel, ok := filters["risk_level"].(string); ok && riskLevel != "" {
		query += fmt.Sprintf(" AND p.risk_level = $%d", argPos)
		args = append(args, riskLevel)
		argPos++
	}

	if status, ok := filters["status"].(string); ok && status != "" {
		query += fmt.Sprintf(" AND p.status = $%d", argPos)
		args = append(args, status)
		argPos++
	}

	if active, ok := filters["active"].(bool); ok {
		query += fmt.Sprintf(" AND p.active = $%d", argPos)
		args = append(args, active)
		argPos++
	}

	query += " ORDER BY p.created_at DESC LIMIT 100"

	var peps []models.PEPPerson
	err := s.db.Select(&peps, query, args...)
	if err != nil {
		return nil, err
	}

	// Load nationality for each PEP
	for i := range peps {
		if peps[i].NationalityID != nil {
			var country models.Country
			err := s.db.Get(&country, "SELECT * FROM countries WHERE id = $1", peps[i].NationalityID)
			if err == nil {
				peps[i].Nationality = &country
			}
		}
	}

	return peps, nil
}

func (s *PEPService) GetPEP(id uuid.UUID) (*models.PEPPerson, error) {
	var pep models.PEPPerson
	err := s.db.Get(&pep, "SELECT * FROM pep_persons WHERE id = $1", id)
	if err != nil {
		return nil, err
	}

	if pep.NationalityID != nil {
		var country models.Country
		err := s.db.Get(&country, "SELECT * FROM countries WHERE id = $1", pep.NationalityID)
		if err == nil {
			pep.Nationality = &country
		}
	}

	return &pep, nil
}

func (s *PEPService) CreatePEP(pep *models.PEPPerson) error {
	pep.ID = uuid.New()
	pep.CreatedAt = time.Now()
	pep.UpdatedAt = time.Now()

	// Compute risk level if not set
	if pep.RiskLevel == "" {
		pep.RiskLevel = s.computeRiskLevel(pep)
	}

	// Compute PEP type if not set
	if pep.PEPType == "" {
		pep.PEPType = s.computePEPType(pep)
	}

	query := `INSERT INTO pep_persons (
		id, name, name_phonetic, date_of_birth, nationality_id, position, custom_position,
		last_position, organization, organization_type, pep_type, status, start_date, end_date,
		risk_level, edd_status, edd_last_review, edd_next_review, source_of_wealth, source_of_funds,
		senior_approval_id, senior_approval_date, monitoring_frequency, source, source_url,
		source_date, notes, self_declared, self_declaration_date, retention_period, active,
		last_checked, created_at, updated_at
	) VALUES (
		:id, :name, :name_phonetic, :date_of_birth, :nationality_id, :position, :custom_position,
		:last_position, :organization, :organization_type, :pep_type, :status, :start_date, :end_date,
		:risk_level, :edd_status, :edd_last_review, :edd_next_review, :source_of_wealth, :source_of_funds,
		:senior_approval_id, :senior_approval_date, :monitoring_frequency, :source, :source_url,
		:source_date, :notes, :self_declared, :self_declaration_date, :retention_period, :active,
		:last_checked, :created_at, :updated_at
	)`

	_, err := s.db.NamedExec(query, pep)
	return err
}

func (s *PEPService) UpdatePEP(id uuid.UUID, pep *models.PEPPerson) error {
	pep.ID = id
	pep.UpdatedAt = time.Now()

	// Recompute risk level and PEP type if relevant fields changed
	existing, _ := s.GetPEP(id)
	if existing != nil {
		if pep.RiskLevel == "" {
			pep.RiskLevel = s.computeRiskLevel(pep)
		}
		if pep.PEPType == "" {
			pep.PEPType = s.computePEPType(pep)
		}
	}

	query := `UPDATE pep_persons SET
		name = :name, name_phonetic = :name_phonetic, date_of_birth = :date_of_birth,
		nationality_id = :nationality_id, position = :position, custom_position = :custom_position,
		last_position = :last_position, organization = :organization, organization_type = :organization_type,
		pep_type = :pep_type, status = :status, start_date = :start_date, end_date = :end_date,
		risk_level = :risk_level, edd_status = :edd_status, edd_last_review = :edd_last_review,
		edd_next_review = :edd_next_review, source_of_wealth = :source_of_wealth,
		source_of_funds = :source_of_funds, senior_approval_id = :senior_approval_id,
		senior_approval_date = :senior_approval_date, monitoring_frequency = :monitoring_frequency,
		source = :source, source_url = :source_url, source_date = :source_date, notes = :notes,
		self_declared = :self_declared, self_declaration_date = :self_declaration_date,
		retention_period = :retention_period, active = :active, last_checked = :last_checked,
		updated_at = :updated_at
		WHERE id = :id`

	_, err := s.db.NamedExec(query, pep)
	return err
}

func (s *PEPService) DeletePEP(id uuid.UUID) error {
	_, err := s.db.Exec("DELETE FROM pep_persons WHERE id = $1", id)
	return err
}

func (s *PEPService) GetPEPRelationships(pepID uuid.UUID) ([]models.PEPRelationship, error) {
	var relationships []models.PEPRelationship
	err := s.db.Select(&relationships,
		"SELECT * FROM pep_relationships WHERE pep_id = $1 ORDER BY created_at DESC",
		pepID)
	if err != nil {
		return nil, err
	}

	// Load nationality for each relationship
	for i := range relationships {
		if relationships[i].NationalityID != nil {
			var country models.Country
			err := s.db.Get(&country, "SELECT * FROM countries WHERE id = $1", relationships[i].NationalityID)
			if err == nil {
				relationships[i].Nationality = &country
			}
		}
	}

	return relationships, nil
}

func (s *PEPService) computeRiskLevel(pep *models.PEPPerson) string {
	if pep.Status == "deceased" {
		return "low"
	}
	if pep.Status == "former" {
		if pep.EndDate != nil {
			// Check if more than 5 years since end date
			// Simple check - in production, parse the year properly
			return "medium"
		}
		return "medium"
	}
	if pep.PEPType == "domestic" || pep.PEPType == "foreign" {
		return "high"
	}
	if pep.PEPType == "international" {
		if pep.Position == "intl_director" || pep.Position == "intl_board" {
			return "high"
		}
		return "medium"
	}
	return "medium"
}

func (s *PEPService) computePEPType(pep *models.PEPPerson) string {
	if pep.OrganizationType != nil && *pep.OrganizationType == "international_org" {
		return "international"
	}
	// In a real implementation, compare with company country
	// For now, default to foreign
	return "foreign"
}

func (s *PEPService) ScheduleEDDReview(pepID uuid.UUID) error {
	pep, err := s.GetPEP(pepID)
	if err != nil {
		return err
	}

	now := time.Now()
	pep.EDDLastReview = &now

	// Calculate next review based on monitoring frequency
	var monthsToAdd int
	switch pep.MonitoringFrequency {
	case "monthly":
		monthsToAdd = 1
	case "quarterly":
		monthsToAdd = 3
	case "semi_annual":
		monthsToAdd = 6
	case "annual":
		monthsToAdd = 12
	default:
		monthsToAdd = 3
	}

	nextReview := now.AddDate(0, monthsToAdd, 0)
	pep.EDDNextReview = &nextReview
	pep.EDDStatus = "in_progress"

	return s.UpdatePEP(pepID, pep)
}

func (s *PEPService) RequestApproval(pepID uuid.UUID, userID uuid.UUID) error {
	pep, err := s.GetPEP(pepID)
	if err != nil {
		return err
	}

	now := time.Now()
	pep.SeniorApprovalID = &userID
	pep.SeniorApprovalDate = &now
	pep.EDDStatus = "completed"

	return s.UpdatePEP(pepID, pep)
}
