.PHONY: help up down logs db run web test check check-web e2e

help: ## Komutları listele
	@grep -E '^[a-z0-9-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "make %-9s %s\n", $$1, $$2}'

up: ## Siteyi, API'yi, veritabanını ve Keycloak'ı Docker'da aç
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

web: ## Arayüzü bilgisayarında çalıştır, API ve Keycloak açık olmalı
	cd frontend && npm ci && npm run dev

test: ## API testlerini çalıştır, Docker açık olmalı
	cd backend && go test ./...

check: test ## Göndermeden önce, API: testler, go vet, gofmt ve build
	cd backend && go vet ./... && go build -o /dev/null .
	@cd backend && files=$$(gofmt -l .) && if [ -n "$$files" ]; then echo "gofmt gerekli:"; echo "$$files"; exit 1; fi

check-web: ## Göndermeden önce, arayüz: testler, lint ve build
	cd frontend && npm ci && npm test && npm run lint && npm run build

e2e: ## Bütün alışverişi gerçek API ve Keycloak ile dene, Docker açık olmalı
	cd frontend && npm ci && npx playwright install chromium && npm run e2e
