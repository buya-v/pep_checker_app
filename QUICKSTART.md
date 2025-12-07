# Quick Start Guide

## Prerequisites

- Docker and Docker Compose installed
- API keys for Google Gemini (optional, for AI features)

## Quick Setup (5 minutes)

1. **Navigate to the project directory:**
```bash
cd ~/go_development/pep_checker_app
```

2. **Create environment file:**
```bash
cp backend/.env.example backend/.env
```

3. **Edit `backend/.env` and add your API keys (optional):**
```bash
GEMINI_API_KEY=your_key_here
OPENAI_API_KEY=your_key_here
```

4. **Start all services with Docker Compose:**
```bash
docker-compose -f docker/docker-compose.yml up -d
```

5. **Wait for services to start (about 30 seconds), then access:**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080/api/v1/peps

## Manual Setup (Without Docker)

### 1. Start PostgreSQL

Make sure PostgreSQL is running on your system:
```bash
# macOS
brew services start postgresql@15

# Linux
sudo systemctl start postgresql
```

Create the database:
```bash
psql -U postgres
CREATE DATABASE pep_checker;
\q
```

### 2. Setup Backend

```bash
cd ~/go_development/pep_checker_app/backend

# Install dependencies
go mod download

# Copy and configure environment
cp .env.example .env
# Edit .env with your database credentials and API keys

# Run migrations
# First install migrate tool:
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Then run migrations:
migrate -path ../migrations -database "postgres://postgres:postgres@localhost:5432/pep_checker?sslmode=disable" up

# Start server
go run cmd/server/main.go
```

### 3. Setup Frontend

```bash
cd ~/go_development/pep_checker_app/frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

## Testing the Application

1. **Access the frontend:** http://localhost:3000

2. **Create a PEP:**
   - Click "Add New PEP" or use the API:
   ```bash
   curl -X POST http://localhost:8080/api/v1/peps \
     -H "Content-Type: application/json" \
     -d '{
       "name": "Test Person",
       "position": "head_state",
       "organization": "Test Government",
       "pep_type": "domestic",
       "status": "active",
       "risk_level": "high"
     }'
   ```

3. **Run a screening:**
   - Navigate to "Screenings" in the frontend
   - Enter a name and click "Create Screening"
   - Click "Run Screening" to check against the database

4. **Use AI Search:**
   - Navigate to "AI Search"
   - Enter country, position, and year
   - Click "Search PEPs" (requires API key)

## Troubleshooting

### Database Connection Issues
- Check PostgreSQL is running: `psql -U postgres -c "SELECT 1;"`
- Verify connection string in `.env` file
- Check database exists: `psql -U postgres -l | grep pep_checker`

### Backend Won't Start
- Check port 8080 is not in use: `lsof -i :8080`
- Verify all environment variables are set
- Check logs for specific error messages

### Frontend Won't Connect
- Verify backend is running on port 8080
- Check CORS settings in backend
- Verify proxy configuration in `vite.config.js`

### Migration Errors
- Ensure database exists
- Check migration files are in correct location
- Try running migrations manually with migrate CLI

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Explore the API endpoints using the frontend or Postman
- Configure additional features like authentication
- Set up production deployment


