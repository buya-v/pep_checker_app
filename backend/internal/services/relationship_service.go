package services

import (
	"pep_checker_app/internal/models"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"time"
)

type RelationshipService struct {
	db *sqlx.DB
}

func NewRelationshipService(db *sqlx.DB) *RelationshipService {
	return &RelationshipService{db: db}
}

func (s *RelationshipService) GetRelationships(filters map[string]interface{}) ([]models.PEPRelationship, error) {
	query := `SELECT * FROM pep_relationships WHERE 1=1`
	args := []interface{}{}
	argPos := 1

	if pepID, ok := filters["pep_id"].(string); ok && pepID != "" {
		id, _ := uuid.Parse(pepID)
		query += ` AND pep_id = $` + string(rune('0'+argPos))
		args = append(args, id)
		argPos++
	}

	query += " ORDER BY created_at DESC"

	var relationships []models.PEPRelationship
	err := s.db.Select(&relationships, query, args...)
	if err != nil {
		return nil, err
	}

	return relationships, nil
}

func (s *RelationshipService) GetRelationship(id uuid.UUID) (*models.PEPRelationship, error) {
	var relationship models.PEPRelationship
	err := s.db.Get(&relationship, "SELECT * FROM pep_relationships WHERE id = $1", id)
	if err != nil {
		return nil, err
	}

	return &relationship, nil
}

func (s *RelationshipService) CreateRelationship(rel *models.PEPRelationship) error {
	rel.ID = uuid.New()
	rel.CreatedAt = time.Now()
	rel.UpdatedAt = time.Now()

	query := `INSERT INTO pep_relationships (
		id, pep_id, name, relationship_type, family_relation, association_type,
		date_of_birth, nationality_id, edd_required, source_of_wealth, source_of_funds,
		relationship_notes, verification_date, verification_source, active, created_at, updated_at
	) VALUES (
		:id, :pep_id, :name, :relationship_type, :family_relation, :association_type,
		:date_of_birth, :nationality_id, :edd_required, :source_of_wealth, :source_of_funds,
		:relationship_notes, :verification_date, :verification_source, :active, :created_at, :updated_at
	)`

	_, err := s.db.NamedExec(query, rel)
	return err
}

func (s *RelationshipService) UpdateRelationship(id uuid.UUID, rel *models.PEPRelationship) error {
	rel.ID = id
	rel.UpdatedAt = time.Now()

	query := `UPDATE pep_relationships SET
		name = :name, relationship_type = :relationship_type, family_relation = :family_relation,
		association_type = :association_type, date_of_birth = :date_of_birth, nationality_id = :nationality_id,
		edd_required = :edd_required, source_of_wealth = :source_of_wealth, source_of_funds = :source_of_funds,
		relationship_notes = :relationship_notes, verification_date = :verification_date,
		verification_source = :verification_source, active = :active, updated_at = :updated_at
		WHERE id = :id`

	_, err := s.db.NamedExec(query, rel)
	return err
}

func (s *RelationshipService) DeleteRelationship(id uuid.UUID) error {
	_, err := s.db.Exec("DELETE FROM pep_relationships WHERE id = $1", id)
	return err
}


