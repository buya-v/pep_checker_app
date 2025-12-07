-- Drop triggers
DROP TRIGGER IF EXISTS update_pep_position_templates_updated_at ON pep_position_templates;
DROP TRIGGER IF EXISTS update_pep_screenings_updated_at ON pep_screenings;
DROP TRIGGER IF EXISTS update_pep_relationships_updated_at ON pep_relationships;
DROP TRIGGER IF EXISTS update_pep_persons_updated_at ON pep_persons;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables in reverse order
DROP TABLE IF EXISTS pep_position_templates;
DROP TABLE IF EXISTS pep_screenings;
DROP TABLE IF EXISTS pep_relationships;
DROP TABLE IF EXISTS pep_persons;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS countries;


