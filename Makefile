include .env
export

run-api:
	go mod tidy && \
	go run cmd/api/main.go

build:
	go build -o todo-cli ./cmd/todo-cli

test:
	go test -v ./...

errcheck:
	errcheck --verbose ./...