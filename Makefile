include .env
export

export PROJECT_ROOT=${shell pwd}

run-api:
	@export LOG_DIRECTORY=${PROJECT_ROOT}/out/logs && \
	go mod tidy && \
	go run cmd/api/main.go

build:
	go build -o cli ./cmd/cli

test:
	go test -v ./...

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
