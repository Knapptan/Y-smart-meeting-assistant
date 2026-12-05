.PHONY: build test race cover integration docker-up docker-down clean lint

DB_DSN ?= postgres://sma_test:sma_test@localhost:5433/sma_test?sslmode=disable
BIN    := assistant

build:
	go build -o $(BIN) ./cmd/assistant

test:
	go test -count=1 ./...

race:
	go test -race -count=1 ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

# КЛЮЧЕВОЕ: -tags=integration обязателен, иначе файл postgres_test.go
# (с //go:build integration) исключается компилятором → 0 тестов.
integration: docker-up
	TEST_DB_DSN="$(DB_DSN)" go test -race -count=1 -v -tags=integration ./internal/repository/...
	@$(MAKE) docker-down

lint:
	go vet ./...

docker-up:
	docker rm -f sma-test 2>/dev/null || true
	docker run -d --name sma-test \
		-e POSTGRES_PASSWORD=sma_test \
		-e POSTGRES_DB=sma_test \
		-p 5433:5432 postgres:16-alpine
	@sleep 3

docker-down:
	docker rm -f sma-test 2>/dev/null || true

clean:
	rm -f coverage.out $(BIN)