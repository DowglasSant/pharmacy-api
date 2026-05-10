.PHONY: build run test docker-build docker-up docker-down

build:
	go build -o pharmacy-api ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./...

coverage:
	go test -coverprofile=coverage.out ./internal/handler/... ./internal/service/... ./internal/repository/... ./internal/router/...
	go tool cover -func=coverage.out | grep -E "(PASS|FAIL|total)"

coverage-html:
	go test -coverprofile=coverage.out ./internal/handler/... ./internal/service/... ./internal/repository/... ./internal/router/...
	go tool cover -html=coverage.out

docker-build:
	docker build -t pharmacy-api .

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down
