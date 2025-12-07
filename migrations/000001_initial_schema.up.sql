-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Countries table
CREATE TABLE countries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(3) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_countries_code ON countries(code);
CREATE INDEX idx_countries_active ON countries(active);

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);

-- PEP Persons table
CREATE TABLE pep_persons (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(500) NOT NULL,
    name_phonetic VARCHAR(255),
    date_of_birth DATE,
    nationality_id UUID REFERENCES countries(id),
    position VARCHAR(100) NOT NULL,
    custom_position VARCHAR(255),
    last_position VARCHAR(255),
    organization VARCHAR(500) NOT NULL,
    organization_type VARCHAR(50),
    pep_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    start_date VARCHAR(10),
    end_date VARCHAR(10),
    risk_level VARCHAR(50) NOT NULL,
    edd_status VARCHAR(50) NOT NULL DEFAULT 'pending',
    edd_last_review DATE,
    edd_next_review DATE,
    source_of_wealth TEXT,
    source_of_funds TEXT,
    senior_approval_id UUID REFERENCES users(id),
    senior_approval_date TIMESTAMP,
    monitoring_frequency VARCHAR(50) DEFAULT 'quarterly',
    source TEXT,
    source_url VARCHAR(1000),
    source_date DATE,
    notes TEXT,
    self_declared BOOLEAN DEFAULT false,
    self_declaration_date DATE,
    retention_period INTEGER DEFAULT 5,
    active BOOLEAN DEFAULT true,
    last_checked TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_name_dob UNIQUE (name, date_of_birth)
);

CREATE INDEX idx_pep_persons_name ON pep_persons(name);
CREATE INDEX idx_pep_persons_name_phonetic ON pep_persons(name_phonetic);
CREATE INDEX idx_pep_persons_nationality ON pep_persons(nationality_id);
CREATE INDEX idx_pep_persons_position ON pep_persons(position);
CREATE INDEX idx_pep_persons_organization ON pep_persons(organization);
CREATE INDEX idx_pep_persons_pep_type ON pep_persons(pep_type);
CREATE INDEX idx_pep_persons_status ON pep_persons(status);
CREATE INDEX idx_pep_persons_risk_level ON pep_persons(risk_level);
CREATE INDEX idx_pep_persons_edd_status ON pep_persons(edd_status);
CREATE INDEX idx_pep_persons_edd_next_review ON pep_persons(edd_next_review);
CREATE INDEX idx_pep_persons_last_checked ON pep_persons(last_checked);
CREATE INDEX idx_pep_persons_active ON pep_persons(active);

-- PEP Relationships table
CREATE TABLE pep_relationships (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    pep_id UUID NOT NULL REFERENCES pep_persons(id) ON DELETE CASCADE,
    name VARCHAR(500) NOT NULL,
    relationship_type VARCHAR(50) NOT NULL,
    family_relation VARCHAR(50),
    association_type VARCHAR(50),
    date_of_birth DATE,
    nationality_id UUID REFERENCES countries(id),
    edd_required BOOLEAN DEFAULT true,
    source_of_wealth TEXT,
    source_of_funds TEXT,
    relationship_notes TEXT,
    verification_date DATE,
    verification_source TEXT,
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_pep_relationships_pep_id ON pep_relationships(pep_id);
CREATE INDEX idx_pep_relationships_type ON pep_relationships(relationship_type);
CREATE INDEX idx_pep_relationships_active ON pep_relationships(active);

-- PEP Screenings table
CREATE TABLE pep_screenings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(500) NOT NULL,
    date_of_birth DATE,
    nationality_id UUID REFERENCES countries(id),
    screening_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    screening_type VARCHAR(50) NOT NULL,
    trigger_reason VARCHAR(50),
    result VARCHAR(50),
    matched_pep_id UUID REFERENCES pep_persons(id),
    confidence_score DECIMAL(5,2),
    screened_by_id UUID NOT NULL REFERENCES users(id),
    screening_method VARCHAR(50) NOT NULL,
    database_used VARCHAR(50),
    evidence_refs TEXT,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_pep_screenings_name ON pep_screenings(name);
CREATE INDEX idx_pep_screenings_nationality ON pep_screenings(nationality_id);
CREATE INDEX idx_pep_screenings_screening_date ON pep_screenings(screening_date);
CREATE INDEX idx_pep_screenings_screening_type ON pep_screenings(screening_type);
CREATE INDEX idx_pep_screenings_result ON pep_screenings(result);
CREATE INDEX idx_pep_screenings_matched_pep ON pep_screenings(matched_pep_id);
CREATE INDEX idx_pep_screenings_screened_by ON pep_screenings(screened_by_id);
CREATE INDEX idx_pep_screenings_method ON pep_screenings(screening_method);

-- PEP Position Templates table
CREATE TABLE pep_position_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(500) NOT NULL,
    category VARCHAR(100) NOT NULL,
    country_id UUID REFERENCES countries(id),
    year VARCHAR(20),
    notes TEXT,
    active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_name_country_year UNIQUE (name, country_id, year)
);

CREATE INDEX idx_pep_position_templates_name ON pep_position_templates(name);
CREATE INDEX idx_pep_position_templates_category ON pep_position_templates(category);
CREATE INDEX idx_pep_position_templates_country ON pep_position_templates(country_id);
CREATE INDEX idx_pep_position_templates_year ON pep_position_templates(year);
CREATE INDEX idx_pep_position_templates_active ON pep_position_templates(active);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_pep_persons_updated_at BEFORE UPDATE ON pep_persons
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_pep_relationships_updated_at BEFORE UPDATE ON pep_relationships
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_pep_screenings_updated_at BEFORE UPDATE ON pep_screenings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_pep_position_templates_updated_at BEFORE UPDATE ON pep_position_templates
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();


