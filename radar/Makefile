.PHONY: all
all: radar lint

.PHONY: radar
radar:
	go build -o radar cmd/radar/main.go

.PHONY: lint
lint:
	go mod tidy
	go tool github.com/golangci/golangci-lint/cmd/golangci-lint run --fix

.PHONY: sqlc
sqlc:
	go tool github.com/sqlc-dev/sqlc/cmd/sqlc generate

.PHONY: clean
clean:
	rm -f radar
