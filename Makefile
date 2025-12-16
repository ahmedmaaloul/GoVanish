.PHONY: run docker-run docker-down mod

run:
	go run cmd/api/main.go

docker-run:
	docker-compose up -d

docker-down:
	docker-compose down

mod:
	go mod tidy
	go mod vendor
