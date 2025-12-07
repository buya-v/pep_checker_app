# PEP Checker Application

A comprehensive Politically Exposed Person (PEP) management system built with Go backend, PostgreSQL database, and React frontend.

## Features

- **PEP Person Management**: Create, update, and manage PEP records with comprehensive fields
- **Relationship Tracking**: Manage family members and close associates of PEPs
- **Screening System**: Screen individuals against PEP database with phonetic matching
- **AI-Powered Search**: Search for PEPs and positions using Google Gemini or OpenAI
- **Web Scraping**: Verify PEPs against official Mongolian source (xacxom.iaac.mn)
- **Enhanced Due Diligence (EDD)**: Track EDD reviews, approvals, and monitoring schedules
- **Position Templates**: Manage PEP position templates by country and year
- **Risk Assessment**: Automatic risk level calculation based on PEP type and status

## Technology Stack

- **Backend**: Go 1.21 with Gin web framework
- **Database**: PostgreSQL 15
- **Frontend**: React 18 with Vite, React Router, and TanStack Query
- **AI Integration**: Google Gemini API and OpenAI API
- **Web Scraping**: Goquery for HTML parsing

## Project Structure

```
pep_checker_app/
├── backend/                 # Go backend application
│   ├── cmd/
│   │   └── server/         # Main application entry point
│   ├── internal/
│   │   ├── handlers/       # HTTP request handlers
│   │   ├── models/         # Data models
│   │   ├── services/       # Business logic
│   │   ├── database/       # Database connection and migrations
│   │   └── middleware/     # HTTP middleware
│   └── go.mod              # Go dependencies
├── frontend/               # React frontend application
│   ├── src/
│   │   ├── components/     # React components
│   │   ├── pages/          # Page components
│   │   ├── services/      # API service layer
│   │   └── utils/          # Utility functions
│   └── package.json       # Node.js dependencies
├── migrations/             # Database migration files
├── docker/                 # Docker configuration files
└── README.md              # This file
```

## Prerequisites

- Go 1.21 or later
- Node.js 18 or later
- PostgreSQL 15 or later
- Docker and Docker Compose (optional)

## Setup Instructions

### Option 1: Using Docker Compose (Recommended)

1. Clone or navigate to the project directory:
```bash
cd ~/go_development/pep_checker_app
```

2. Create a `.env` file in the backend directory:
```bash
cp backend/.env.example backend/.env
# Edit backend/.env and add your API keys
```

3. Start all services:
```bash
docker-compose -f docker/docker-compose.yml up -d
```

4. The application will be available at:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - PostgreSQL: localhost:5432

### Option 2: Manual Setup

#### Backend Setup

1. Navigate to the backend directory:
```bash
cd ~/go_development/pep_checker_app/backend
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env and configure your database and API keys
```

4. Ensure PostgreSQL is running and create the database:
```sql
CREATE DATABASE pep_checker;
```

5. Run migrations:
```bash
# Install migrate tool if not already installed
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path ../migrations -database "postgres://postgres:postgres@localhost:5432/pep_checker?sslmode=disable" up
```

6. Start the backend server:
```bash
go run cmd/server/main.go
```

#### Frontend Setup

1. Navigate to the frontend directory:
```bash
cd ~/go_development/pep_checker_app/frontend
```

2. Install dependencies:
```bash
npm install
```

3. Start the development server:
```bash
npm run dev
```

## API Endpoints

### PEP Persons
- `GET /api/v1/peps` - List all PEPs (with filters)
- `GET /api/v1/peps/:id` - Get PEP by ID
- `POST /api/v1/peps` - Create new PEP
- `PUT /api/v1/peps/:id` - Update PEP
- `DELETE /api/v1/peps/:id` - Delete PEP
- `GET /api/v1/peps/:id/relationships` - Get PEP relationships
- `POST /api/v1/peps/:id/edd-review` - Schedule EDD review
- `POST /api/v1/peps/:id/approval` - Request senior approval
- `POST /api/v1/peps/:id/verify-xacxom` - Verify with Xacxom

### Relationships
- `GET /api/v1/relationships` - List relationships
- `GET /api/v1/relationships/:id` - Get relationship by ID
- `POST /api/v1/relationships` - Create relationship
- `PUT /api/v1/relationships/:id` - Update relationship
- `DELETE /api/v1/relationships/:id` - Delete relationship

### Screenings
- `GET /api/v1/screenings` - List screenings
- `GET /api/v1/screenings/:id` - Get screening by ID
- `POST /api/v1/screenings` - Create screening
- `POST /api/v1/screenings/:id/screen` - Run screening

### AI Search
- `POST /api/v1/ai/search-peps` - Search for PEPs using AI
- `POST /api/v1/ai/search-positions` - Search for positions using AI

### Position Templates
- `GET /api/v1/position-templates` - List position templates
- `GET /api/v1/position-templates/:id` - Get template by ID
- `POST /api/v1/position-templates` - Create template
- `PUT /api/v1/position-templates/:id` - Update template
- `DELETE /api/v1/position-templates/:id` - Delete template

## Configuration

### Environment Variables

**Backend (.env):**
- `DB_HOST` - PostgreSQL host (default: localhost)
- `DB_PORT` - PostgreSQL port (default: 5432)
- `DB_USER` - Database user (default: postgres)
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name (default: pep_checker)
- `PORT` - Backend server port (default: 8080)
- `GEMINI_API_KEY` - Google Gemini API key
- `OPENAI_API_KEY` - OpenAI API key
- `XACXOM_SEARCH_URL` - Xacxom search URL

## Development

### Running Tests

```bash
# Backend tests
cd backend
go test ./...

# Frontend tests (if configured)
cd frontend
npm test
```

### Database Migrations

```bash
# Create new migration
migrate create -ext sql -dir ../migrations -seq migration_name

# Run migrations
migrate -path ../migrations -database "postgres://user:pass@localhost:5432/pep_checker?sslmode=disable" up

# Rollback migration
migrate -path ../migrations -database "postgres://user:pass@localhost:5432/pep_checker?sslmode=disable" down 1
```

## License

LGPL-3

## Author

Generated from Odoo 18 PEP Checker module


