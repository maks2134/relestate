.PHONY: build up migrate proto

build:
	go build ./...

up:
	docker-compose up --build

migrate:
	migrate -path migrations -database "$(DATABASE_URL)" up

proto:
	protoc --go_out=. --go-grpc_out=. proto/*.proto
