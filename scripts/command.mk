.PHONY: generate-api up down test coverage api collector

generate-api:
	pwsh -NoProfile -File scripts/generate.ps1

up:
	docker compose up -d

down:
	docker compose down

test:
	go test ./...

coverage:
	pwsh -NoProfile -File scripts/coverage.ps1

api:
	go run ./cmd/auction-api

collector:
	go run ./cmd/auction-collector

.PHONY: cov mock
cov:
	go test -cover ./internal/services/auction ./internal/services/collector ./internal/services/processors/...

mock:
	mockery
