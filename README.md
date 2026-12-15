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
| `services/vehicle-service` | Go, `net/http` | 🚧 In progress |
| `services/reminder-service` | Go, Cloud Scheduler | ⏳ Planned |
| `services/notification-service` | Go, Pub/Sub | ⏳ Planned |
| `app/` | Flutter | ⏳ Planned |
| `infra/` | Docker, Cloud Run, Cloud SQL, CI/CD | ⏳ Planned |

## Repository Layout

```
vehicle-care/
├── services/
│   └── vehicle-service/    # Go service (own go.mod)
├── app/                    # Flutter app (planned)
├── infra/                  # Deployment config (planned)
└── README.md
```

Each Go service is its own module with its own `go.mod`.

## vehicle-service

### Run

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
| `POST` | `/vehicles` | Adds a vehicle (JSON body). Returns `201`, or `400` if the JSON is invalid or `plate` is missing |
| `GET` | `/vehicles/{plate}` | Returns one vehicle, or `404` if not found |
| `DELETE` | `/vehicles/{plate}` | Deletes a vehicle. Returns `204`, or `404` if not found |

Example response for `GET /vehicles`:

```json
[
  {"plate": "CAB-1234", "make": "Toyota", "model": "Aqua", "mileage": 85000},
  {"plate": "KA-5678", "make": "Suzuki", "model": "Alto", "mileage": 42000}
]
```

Vehicles are currently kept in memory (a Go slice). A database comes later.

## Roadmap

- [x] `GET /health`
- [x] `GET /vehicles` returning JSON
- [x] `POST /vehicles` to add a vehicle
- [x] `GET /vehicles/{plate}` to get one vehicle
- [x] `DELETE /vehicles/{plate}`
- [ ] `PUT /vehicles/{plate}` to update a vehicle
- [ ] PostgreSQL storage
- [ ] Dockerfile and deploy to Cloud Run
- [ ] reminder-service and notification-service
- [ ] Flutter app
- [ ] CI/CD with GitHub Actions

## Author

Nethmi Herath, [@nethmith](https://github.com/nethmith)
