run:
	APP_PORT=8080 DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=smart_scheduler DB_SSLMODE=disable go run ./cmd/app

test:
	go test ./...

docker-build:
	docker build -t smart-scheduler:local .


