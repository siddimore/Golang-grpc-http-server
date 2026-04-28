.PHONY: tidy run test docker-up docker-down rest-create grpc-create

tidy:
	go mod tidy

run:
	go run ./cmd/server

test:
	go test ./...

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v

rest-create:
	curl -X POST http://localhost:8080/users \
	  -H "Content-Type: application/json" \
	  -d '{"name":"Alice","email":"alice@example.com"}'

grpc-create:
	go run ./cmd/grpc-client -name Bob -email bob@example.com
