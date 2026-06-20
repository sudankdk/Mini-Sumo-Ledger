include .env

run :
	go build -o mini-sumo-ledger cmd/mini-sumo-ledger/main.go
	./mini-sumo-ledger

migrate-up:
	goose -dir internal/db/migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir internal/db/migrations postgres "$(DB_URL)" down

migration:
	goose -dir internal/db/migrations create $(name) sql

swagger:
	swag init \
  -g cmd/mini-sumo-ledger/main.go \
  -o ./docs \
  --parseInternal \
  ./cmd/... ./internal/...