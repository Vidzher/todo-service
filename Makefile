run:
	go mod tidy && \
	go run cmd/todo-cli/main.go

build:
	go build -o todo-cli ./cmd/todo-cli

test:
	go test -v ./...

errcheck:
	errcheck --verbose ./...