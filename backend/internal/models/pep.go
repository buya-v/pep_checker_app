package models

import (
	"time"

	"github.com/google/uuid"
)

// PEPPerson represents a Politically Exposed Person
type PEPPerson struct {
	ID                    uuid.UUID  `json:"id" db:"id"`
	Name                  string     `json:"name" db:"name"`
	NamePhonetic          *string    `json:"name_phonetic,omitempty" db:"name_phonetic"`
	DateOfBirth           *time.Time `json:"date_of_birth,omitempty" db:"date_of_birth"`
	NationalityID         *uuid.UUID `json:"nationality_id,omitempty" db:"nationality_id"`
	Nationality           *Country   `json:"nationality,omitempty" db:"-"`
	Position              string     `json:"position" db:"position"`
	CustomPosition        *string    `json:"custom_position,omitempty" db:"custom_position"`
	LastPosition          *string    `json:"last_position,omitempty" db:"last_position"`
	Organization          string     `json:"organization" db:"organization"`
	OrganizationType      *string    `json:"organization_type,omitempty" db:"organization_type"`
	PEPType               string     `json:"pep_type" db:"pep_type"`
	Status                string     `json:"status" db:"status"`
	StartDate             *string    `json:"start_date,omitempty" db:"start_date"`
	EndDate               *string    `json:"end_date,omitempty" db:"end_date"`
	RiskLevel             string     `json:"risk_level" db:"risk_level"`
	EDDStatus             string     `json:"edd_status" db:"edd_status"`
	EDDLastReview         *time.Time `json:"edd_last_review,omitempty" db:"edd_last_review"`
	EDDNextReview         *time.Time `json:"edd_next_review,omitempty" db:"edd_next_review"`
	SourceOfWealth        *string    `json:"source_of_wealth,omitempty" db:"source_of_wealth"`
	SourceOfFunds         *string    `json:"source_of_funds,omitempty" db:"source_of_funds"`
	SeniorApprovalID      *uuid.UUID `json:"senior_approval_id,omitempty" db:"senior_approval_id"`
	SeniorApprovalDate    *time.Time `json:"senior_approval_date,omitempty" db:"senior_approval_date"`
	MonitoringFrequency   string     `json:"monitoring_frequency" db:"monitoring_frequency"`
	Source                *string    `json:"source,omitempty" db:"source"`
	SourceURL             *string    `json:"source_url,omitempty" db:"source_url"`
	SourceDate            *time.Time `json:"source_date,omitempty" db:"source_date"`
	Notes                 *string    `json:"notes,omitempty" db:"notes"`
	SelfDeclared          bool       `json:"self_declared" db:"self_declared"`
	SelfDeclarationDate   *time.Time `json:"self_declaration_date,omitempty" db:"self_declaration_date"`
	RetentionPeriod       int        `json:"retention_period" db:"retention_period"`
	Active                bool       `json:"active" db:"active"`
	LastChecked           *time.Time `json:"last_checked,omitempty" db:"last_checked"`
	CreatedAt             time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at" db:"updated_at"`
}

// PEPRelationship represents a relationship (family member or close associate)
type PEPRelationship struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	PEPID             uuid.UUID  `json:"pep_id" db:"pep_id"`
	PEP               *PEPPerson `json:"pep,omitempty" db:"-"`
	Name              string     `json:"name" db:"name"`
	RelationshipType  string     `json:"relationship_type" db:"relationship_type"`
	FamilyRelation    *string    `json:"family_relation,omitempty" db:"family_relation"`
	AssociationType   *string    `json:"association_type,omitempty" db:"association_type"`
	DateOfBirth       *time.Time `json:"date_of_birth,omitempty" db:"date_of_birth"`
	NationalityID     *uuid.UUID `json:"nationality_id,omitempty" db:"nationality_id"`
	Nationality       *Country   `json:"nationality,omitempty" db:"-"`
	EDDRequired       bool       `json:"edd_required" db:"edd_required"`
	SourceOfWealth    *string    `json:"source_of_wealth,omitempty" db:"source_of_wealth"`
	SourceOfFunds     *string    `json:"source_of_funds,omitempty" db:"source_of_funds"`
	RelationshipNotes *string    `json:"relationship_notes,omitempty" db:"relationship_notes"`
	VerificationDate  *time.Time `json:"verification_date,omitempty" db:"verification_date"`
	VerificationSource *string   `json:"verification_source,omitempty" db:"verification_source"`
	Active            bool       `json:"active" db:"active"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`
}

// PEPScreening represents a screening record
type PEPScreening struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	Name          string     `json:"name" db:"name"`
	DateOfBirth   *time.Time `json:"date_of_birth,omitempty" db:"date_of_birth"`
	NationalityID *uuid.UUID `json:"nationality_id,omitempty" db:"nationality_id"`
	Nationality   *Country   `json:"nationality,omitempty" db:"-"`
	ScreeningDate time.Time  `json:"screening_date" db:"screening_date"`
	ScreeningType string     `json:"screening_type" db:"screening_type"`
	TriggerReason *string    `json:"trigger_reason,omitempty" db:"trigger_reason"`
	Result        *string    `json:"result,omitempty" db:"result"`
	MatchedPEPID  *uuid.UUID `json:"matched_pep_id,omitempty" db:"matched_pep_id"`
	MatchedPEP    *PEPPerson `json:"matched_pep,omitempty" db:"-"`
	ConfidenceScore *float64 `json:"confidence_score,omitempty" db:"confidence_score"`
	ScreenedByID  uuid.UUID  `json:"screened_by_id" db:"screened_by_id"`
	ScreeningMethod string   `json:"screening_method" db:"screening_method"`
	DatabaseUsed  *string    `json:"database_used,omitempty" db:"database_used"`
	EvidenceRefs  *string    `json:"evidence_refs,omitempty" db:"evidence_refs"`
	Notes         *string    `json:"notes,omitempty" db:"notes"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// PEPPositionTemplate represents a template for PEP positions
type PEPPositionTemplate struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Category  string    `json:"category" db:"category"`
	CountryID *uuid.UUID `json:"country_id,omitempty" db:"country_id"`
	Country   *Country  `json:"country,omitempty" db:"-"`
	Year      *string   `json:"year,omitempty" db:"year"`
	Notes     *string   `json:"notes,omitempty" db:"notes"`
	Active    bool      `json:"active" db:"active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Country represents a country
type Country struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Code      string    `json:"code" db:"code"`
	Name      string    `json:"name" db:"name"`
	Active    bool      `json:"active" db:"active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// User represents a system user
type User struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Name      string    `json:"name" db:"name"`
	Active    bool      `json:"active" db:"active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}


