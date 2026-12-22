# Go Movies CRUD API

A small REST API for managing movie records with Go, Gorilla Mux and MongoDB. Built as a backend development exercise.

## Endpoints

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/` | Home |
| GET | `/movies` | List records |
| POST | `/movies` | Add record |
| GET | `/movies/{id}` | Retrieve record |
| PUT | `/movies/{id}` | Update record |
| DELETE | `/movies/{id}` | Delete record |

## Run locally

Install Go 1.24.4 or a compatible version, and configure the MongoDB connection used by the `config` package with your own development database. Never commit credentials.

```sh
go mod download
go run .
```

Server listens on http://localhost:8080. Use test records only; this is an API exercise, not a production service.
