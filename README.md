# 🚗 Vehicle Care

A Sri Lankan vehicle document and service reminder app. It tracks revenue license, insurance and emission test expiry dates, keeps a service history, and reminds the owner before anything expires.

> **Status:** early development. Built as a learning project to practise Flutter, Go microservices and Google Cloud Platform (GCP).

## Planned Architecture

```
Flutter app  ──►  vehicle-service  ──►  Cloud SQL (PostgreSQL)
                  reminder-service ──►  Pub/Sub  ──►  notification-service
```

| Part | Tech | Status |
|---|---|---|
| `services/vehicle-service` | Go, `net/http`, PostgreSQL (`pgx`) | ✅ CRUD complete |
| `services/reminder-service` | Go, Cloud Scheduler | ⏳ Planned |
| `services/notification-service` | Go, Pub/Sub | ⏳ Planned |
| `app/` | Flutter | ⏳ Planned |
| `infra/` | Docker Compose (PostgreSQL) ✅, Cloud Run, Cloud SQL, CI/CD ⏳ | 🚧 In progress |

## Repository Layout

```
vehicle-care/
├── services/
│   └── vehicle-service/    # Go service (own go.mod)
├── app/                    # Flutter app (planned)
├── infra/                  # docker-compose.yml and init.sql for local PostgreSQL
└── README.md
```

Each Go service is its own module with its own `go.mod`.

## vehicle-service

### Run

Start PostgreSQL first (see [Database](#database)), then:

```powershell
cd services\vehicle-service
go run .
```

The server listens on `http://localhost:8080`.

### Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Health check, returns a plain text message |
| `GET` | `/vehicles` | Returns all vehicles as JSON |
| `POST` | `/vehicles` | Adds a vehicle (JSON body). Returns `201`, `400` if the JSON is invalid or `plate` is missing, or `409` if the plate already exists |
| `GET` | `/vehicles/{plate}` | Returns one vehicle, or `404` if not found |
| `PUT` | `/vehicles/{plate}` | Updates make, model and mileage (JSON body). Returns `200`, `400` if the JSON is invalid or the body `plate` differs from the URL, or `404` if not found |
| `DELETE` | `/vehicles/{plate}` | Deletes a vehicle. Returns `204`, or `404` if not found |
| `GET` | `/vehicles/{plate}/documents` | Lists a vehicle's documents with `days_left`, soonest expiry first |
| `POST` | `/vehicles/{plate}/documents` | Adds a document: `doc_type` (`revenue_license`, `insurance` or `emission_test`) and `expiry_date` (`YYYY-MM-DD`). Returns `201`, `400` for bad input, or `404` if the vehicle does not exist |
| `GET` | `/documents/expiring?days=30` | Documents expiring within N days (default 30), including ones that already expired (negative `days_left`) |

Example response for `GET /vehicles`:

```json
[
  {"plate": "CAB-1234", "make": "Toyota", "model": "Aqua", "mileage": 85000},
  {"plate": "KA-5678", "make": "Suzuki", "model": "Alto", "mileage": 42000}
]
```

### Database

Vehicles are stored in PostgreSQL, which runs in Docker (requires Docker Desktop). The `vehicles` and `documents` tables and some sample rows are created from `infra/init.sql` the first time the container starts.

```powershell
cd infra
docker compose up -d
```

The database listens on port **5433** (5432 is often used by a local Postgres install). The service connects with a local development URL by default. Override it with the `DATABASE_URL` environment variable:

```
postgres://vehicle:vehicle_dev_pw@localhost:5433/vehiclecare
```

The credentials above are for local development only.

### Docker

Build and run the service as a container (the database container must already be running):

```powershell
cd services\vehicle-service
docker build -t vehicle-service:local .
docker run --rm -p 8080:8080 -e "DATABASE_URL=postgres://vehicle:vehicle_dev_pw@host.docker.internal:5433/vehiclecare" vehicle-service:local
```

The container reads `PORT` (default `8080`) and `DATABASE_URL` from the environment. `host.docker.internal` lets the container reach the database port published on the host. The Dockerfile uses a multi-stage build and a distroless runtime image (about 30 MB).

## Roadmap

- [x] `GET /health`
- [x] `GET /vehicles` returning JSON
- [x] `POST /vehicles` to add a vehicle
- [x] `GET /vehicles/{plate}` to get one vehicle
- [x] `DELETE /vehicles/{plate}`
- [x] PostgreSQL storage (Docker Compose, `pgx`)
- [x] `PUT /vehicles/{plate}` to update a vehicle
- [x] Vehicle documents with expiry dates (`documents` table, expiring-soon query)
- [x] Dockerfile for vehicle-service
- [ ] Deploy to Cloud Run
- [ ] reminder-service and notification-service
- [ ] Flutter app
- [ ] CI/CD with GitHub Actions

## Author

Nethmi Herath, [@nethmith](https://github.com/nethmith)
