include .env
export

export PROJECT_ROOT=${shell pwd}

run-api:
	@export LOG_DIRECTORY=${PROJECT_ROOT}/out/logs/api && \
	go mod tidy && \
	go run cmd/api/main.go

run-notifier:
	@export LOG_DIRECTORY=${PROJECT_ROOT}/out/logs/notifier && \
	go mod tidy && \
	go run cmd/notifier/main.go

build:
	go build -o cli ./cmd/cli

test:
	go test -v -cover -coverprofile=cover.out ./...

test-report:
	go tool cover -html=cover.out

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
