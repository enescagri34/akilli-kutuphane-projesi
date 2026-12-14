-include .env
export

DATABASE_URL ?= postgres://smartlibrary:smartlibrary@localhost:5433/smartlibrary?sslmode=disable

.PHONY: db db-down db-reset run build test test-db

db:        ## PostgreSQL'i başlat
	docker compose up -d --wait db

db-down:   ## PostgreSQL'i durdur
	docker compose down

db-reset:  ## Veritabanını sil ve yeniden oluştur
	docker compose down -v
	docker compose up -d --wait db

run:       ## Sunucuyu çalıştır (http://localhost:8080)
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

test-db:   ## Veritabanı testleriyle birlikte (önce `make db`)
	TEST_DATABASE_URL=$(DATABASE_URL) go test -count=1 ./...
