.PHONY: build run test clean docker-up docker-down generate

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

clean:
	rm -rf bin/

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

generate:
	cd internal/delivery/graphql && go run github.com/99designs/gqlgen generate

.PHONY: lint
lint:
	go vet ./...
