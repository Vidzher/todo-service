-include .env
export

export PROJECT_ROOT=${shell pwd}
PPROFDIR=$(PROJECT_ROOT)/out/pprof

run-api:
	@export LOG_DIRECTORY=${PROJECT_ROOT}/out/logs/api && \
	go mod tidy && \
	go run cmd/api/main.go

run-notifier:
	@export LOG_DIRECTORY=${PROJECT_ROOT}/out/logs/notifier && \
	go mod tidy && \
	go run cmd/notifier/main.go

build:
	@export LOG_DIRECTORY=${PROJECT_ROOT}/out/logs/api && \
	go mod tidy && \
	go build -o api cmd/api/main.go

test:
	go test -v -cover -coverprofile=cover.out ./...

test-ci:
	go test -v -cover ./...

test-report:
	go tool cover -html=cover.out

lint: 
	golangci-lint run

errcheck:
	errcheck --verbose ./...

env-up:
	docker compose up -d db

env-down:
	docker compose down db

env-port-forward:
	docker compose up -d port-forwarder

env-port-close:
	docker compose down port-forwarder	

cpuprof:
	(PPROF_TMPDIR=${PPROFDIR} go tool pprof -http :8082 -seconds 50 http://127.0.0.1:6060/debug/pprof/profile)

memprof:
	(PPROF_TMPDIR=${PPROFDIR} go tool pprof -http :8082 -seconds 50 http://127.0.0.1:6060/debug/pprof/heap)


migrate-create:
	@if [ -z "$(seq)"]; then \
  		echo "Отсутствует параметр seq. Пример: migrate-create seq=migration_name"; \
		exit 1; \
	fi; \

	docker compose run --rm pg-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует параметр action. Пример: migrate-create action=up version=1"; \
		exit 1; \
	fi; \

	docker compose run --rm pg-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@db:5432/${POSTGRES_DB}?sslmode=disable \
		$(action) $(version)		