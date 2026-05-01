# Rinha de Backend 2026

Base Go project for the fraud-score challenge.

## Run locally

```sh
go run ./cmd/api
```

The API instance listens on `PORT` or `3000` by default. The challenge entrypoint is exposed through Docker Compose on port `9999`.

```sh
docker compose up --build
```

## Endpoints

- `GET /ready`
- `POST /fraud-score`

This is only the initial structure: the endpoints return fixed responses and no fraud-detection logic is implemented yet.

## Tests

```sh
go test ./...
```
