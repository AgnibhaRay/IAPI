.PHONY: test up down seed api web tidy

test:
	go test ./...

tidy:
	go mod tidy

up:
	docker compose up -d
	@echo "Postgres on localhost:5434  (user/pass/db: iapi)"

down:
	docker compose down

seed:
	go run ./cmd/worker all --reset

api:
	@echo "API http://127.0.0.1:8088"
	go run ./cmd/api

web:
	cd web && npm run dev -- -p 3000
