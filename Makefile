.PHONY: help up down logs db run test check

help: ## Komutları listele
	@grep -E '^[a-z]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "make %-6s %s\n", $$1, $$2}'

up: ## API'yi, veritabanını ve Keycloak'ı Docker'da aç
	docker compose up --build

down: ## Docker'dakileri kapat, veriler kalır
	docker compose down

logs: ## Docker log'larını izle
	docker compose logs -f

db: ## Yalnızca veritabanını aç
	docker compose up -d --wait db

run: db ## Veritabanını ve Keycloak'ı Docker'da, API'yi bilgisayarında çalıştır
	docker compose up -d keycloak
	cd backend && go run .

test: ## Testleri çalıştır, Docker açık olmalı
	cd backend && go test ./...

check: test ## Göndermeden önce: testler, go vet, gofmt ve build
	cd backend && go vet ./... && go build -o /dev/null .
	@cd backend && files=$$(gofmt -l .) && if [ -n "$$files" ]; then echo "gofmt gerekli:"; echo "$$files"; exit 1; fi
