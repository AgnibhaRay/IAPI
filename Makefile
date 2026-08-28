.PHONY: test up down seed api web tidy adapters collect-demo live-demo

test:
	go test ./...
	$(MAKE) adapters

adapters:
	cd adapters && python3 -m unittest discover -s tests -v

collect-demo:
	go run ./cmd/worker collect --source indigo --cell '{"origin":"DEL","dest":"BOM","cabin":"ECONOMY","trip_type":"ONE_WAY"}' --departure 2026-11-24 --mode fixture

live-demo:
	python3 adapters/collect.py --source easemytrip --cell '{"origin":"DEL","dest":"BOM","cabin":"ECONOMY","trip_type":"ONE_WAY","require_direct":true}' --departure 2026-09-22 --mode live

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
