.PHONY: all
all: build lint clean

.PHONY: build
build:
	go build -o radar cmd/radar/main.go

.PHONY: run
run:
	go run cmd/radar/main.go

.PHONY: lint
lint:
	go mod tidy
	go tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint run --fix

.PHONY: sqlc
sqlc:
	go tool github.com/sqlc-dev/sqlc/cmd/sqlc generate

.PHONY: clean
clean:
	rm -f radar
