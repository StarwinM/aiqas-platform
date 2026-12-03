.PHONY: verify up down logs

export AIQAS_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
export AIQAS_BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

## Automated checks against PostgreSQL; results saved to verification/results/
verify:
	./scripts/verify.sh

## Start the demo (db + api + web) at http://localhost:3000
up: backend/go.sum
	docker compose up -d --build --wait
	@echo "Open http://localhost:3000"

down:
	docker compose down

logs:
	docker compose logs -f api web

backend/go.sum: backend/go.mod
	cd backend && go mod tidy
