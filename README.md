# FHIR Facade

A FHIR R4 facade server that exposes Patient and Observation resources by transforming data from a normalized PostgreSQL schema.

## Tech Stack

- **Go 1.21+** - Programming language
- **Gin** - HTTP routing
- **Zap** - Structured logging
- **SQLC** - Type-safe SQL
- **pgx** - PostgreSQL driver
- **uber-go/fx** - Dependency injection
- **Swagger** - API documentation
- **samply/golang-fhir-models** - FHIR R4 models

## Getting Started

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Make

### Installation

```bash
# Install development tools
make tools

# Start PostgreSQL
make db-up

# Seed the database
make db-seed

# Run the server
make run
```

The server starts at `http://localhost:8080`

## API Endpoints

### Patient Resource

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/fhir/Patient/:id` | Read patient by ID |
| GET | `/fhir/Patient` | Search patients |
| POST | `/fhir/Patient` | Create patient |
| PUT | `/fhir/Patient/:id` | Update patient |
| DELETE | `/fhir/Patient/:id` | Delete patient |

**Search Parameters:**
- `_id` - Patient ID
- `identifier` - Patient identifier
- `name` - Name (searches first and last name)
- `gender` - Gender (male, female, other, unknown)
- `birthdate` - Birth date (YYYY-MM-DD)
- `_count` - Page size (default: 100)
- `_offset` - Pagination offset

### Observation Resource

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/fhir/Observation/:id` | Read observation by ID |
| GET | `/fhir/Observation` | Search observations |
| POST | `/fhir/Observation` | Create observation |
| PUT | `/fhir/Observation/:id` | Update observation |
| DELETE | `/fhir/Observation/:id` | Delete observation |

**Observation ID Format:**
- Blood Pressure: `bp-{id}` (LOINC: 85354-9)
- Heart Rate: `hr-{id}` (LOINC: 8867-4)

**Search Parameters:**
- `_id` - Observation ID
- `patient` - Patient reference (e.g., `Patient/1` or `1`)
- `code` - LOINC code
- `date` - Observation date
- `_count` - Page size
- `_offset` - Pagination offset

### Other Endpoints

| Endpoint | Description |
|----------|-------------|
| GET `/health` | Health check |
| GET `/swagger/*` | Swagger UI |

## Examples

```bash
# Get a patient
curl http://localhost:8080/fhir/Patient/1

# Search patients by name
curl "http://localhost:8080/fhir/Patient?name=John"

# Get blood pressure observation
curl http://localhost:8080/fhir/Observation/bp-1

# Get heart rate observation
curl http://localhost:8080/fhir/Observation/hr-1

# Search observations for a patient
curl "http://localhost:8080/fhir/Observation?patient=1"

# Create a patient
curl -X POST http://localhost:8080/fhir/Patient \
  -H "Content-Type: application/fhir+json" \
  -d '{
    "resourceType": "Patient",
    "name": [{"family": "Smith", "given": ["Jane"]}],
    "gender": "female",
    "birthDate": "1990-05-15"
  }'

# Create a blood pressure observation
curl -X POST http://localhost:8080/fhir/Observation \
  -H "Content-Type: application/fhir+json" \
  -d '{
    "resourceType": "Observation",
    "status": "final",
    "code": {
      "coding": [{"system": "http://loinc.org", "code": "85354-9"}]
    },
    "subject": {"reference": "Patient/1"},
    "effectiveDateTime": "2024-01-15",
    "component": [
      {
        "code": {"coding": [{"system": "http://loinc.org", "code": "8480-6"}]},
        "valueQuantity": {"value": 120, "unit": "mmHg"}
      },
      {
        "code": {"coding": [{"system": "http://loinc.org", "code": "8462-4"}]},
        "valueQuantity": {"value": 80, "unit": "mmHg"}
      }
    ]
  }'
```

## Project Structure

```
.
├── cmd/server/main.go           # Application entry point
├── internal/
│   ├── patient/                 # Patient resource
│   │   ├── handler.go           # HTTP handlers
│   │   ├── service.go           # Business logic
│   │   ├── repository.go        # Database operations
│   │   └── mapper.go            # DB <-> FHIR mapping
│   ├── observation/             # Observation resource
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── mapper.go
│   ├── fhirutil/                # FHIR utilities
│   │   ├── bundle.go            # Search result bundles
│   │   ├── operationoutcome.go  # Error responses
│   │   └── middleware.go        # Content-type middleware
│   └── platform/
│       ├── database/            # Database connection
│       └── logger/              # Logging setup
├── db/
│   ├── queries/                 # SQL query files
│   ├── generated/               # SQLC generated code
│   └── sqlc.yaml
├── docs/                        # Swagger documentation
├── docker-compose.yaml
├── seed_database.sql
├── go.mod
├── Makefile
└── .golangci.yml
```

## Data Model

The facade transforms a normalized relational schema into FHIR resources:

### Database Schema

```sql
-- Patients table
CREATE TABLE patients (
  id SERIAL PRIMARY KEY,
  identifier VARCHAR(100),
  first_name VARCHAR(50) NOT NULL,
  last_name VARCHAR(50) NOT NULL,
  gender VARCHAR(20),
  date_of_birth DATE
);

-- Blood pressure observations
CREATE TABLE blood_pressure (
  id SERIAL PRIMARY KEY,
  patient_id INTEGER REFERENCES patients(id),
  systolic INTEGER NOT NULL,
  diastolic INTEGER NOT NULL,
  date DATE NOT NULL
);

-- Heart rate observations
CREATE TABLE heart_rate (
  id SERIAL PRIMARY KEY,
  patient_id INTEGER REFERENCES patients(id),
  rate INTEGER NOT NULL,
  date DATE NOT NULL
);
```

### FHIR Mapping

| Database | FHIR Resource |
|----------|---------------|
| `patients` | Patient |
| `blood_pressure` | Observation (LOINC 85354-9) |
| `heart_rate` | Observation (LOINC 8867-4) |

## Development

```bash
# Build
make build

# Run tests
make test

# Lint
make lint

# Generate SQLC code
make sqlc

# Generate Swagger docs
make swagger

# Stop database
make db-down
```

## License

MIT
