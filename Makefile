default: lint

lint:
	golangci-lint run --config .golangci.yml -v ./...

lint-fix:
	golangci-lint run --fix --config .golangci.yml -v ./...

test:
	go test -v -race -cover ./...

.PHONY: lint test