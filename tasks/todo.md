# Tasks: vibe-shop Backend — V2

Source spec: SPEC.md · Plan: tasks/plan.md

## Task 1: Backend iskeleti

**Description:** `backend/` altında `vibe-shop` modülünü, 8080'de dinleyen `main.go`'yu ve
boş `internal/handlers`, `internal/store` klasörlerini oluştur.

**Acceptance criteria:**
- [x] `backend/go.mod` içinde `module vibe-shop` var, `require` satırı yok
- [x] `go run .` 8080'de dinler; `curl -i localhost:8080/` 404 alır
- [x] `internal/handlers/` ve `internal/store/` var ve boş

**Verification:**
- [x] Build/vet: `cd backend && gofmt -l . && go build -o /dev/null . && go vet ./...`
- [x] Manual check: `go run .` + `curl -i localhost:8080/` → 404

**Dependencies:** None

**Files touched:** `backend/go.mod`, `backend/main.go`, `backend/internal/handlers/`, `backend/internal/store/`

**Estimated scope:** Small · **Durum:** tamamlandı (2026-12-13)

## Checkpoint: V1 tamam
- [x] gofmt/build/vet temiz
- [x] curl 404 alıyor
- [x] İnsan incelemesi yapıldı

## Task 2: GET /health endpoint'i

**Description:** `internal/handlers/health.go` içinde `Health` handler'ı (200, `text/plain`,
gövde `ok`), önce `health_test.go` ile kırmızı test, sonra `main.go`'da
`http.HandleFunc("GET /health", handlers.Health)` kaydı.

**Acceptance criteria:**
- [x] `GET /health` → 200, gövde `ok`, `Content-Type: text/plain; charset=utf-8`
- [x] `POST /health` → 405; diğer yollar (`/`) → 404 (değişmedi)
- [x] `go.mod`'da `require` yok; `internal/store/` boş

**Verification:**
- [x] RED: test, handler yokken başarısız (derleme hatası/fail) görüldü
- [x] Tests pass: `cd backend && go test ./...`
- [x] Build/vet: `gofmt -l . && go build -o /dev/null . && go vet ./...`
- [x] Manual check: `go run .` + `curl -i localhost:8080/health` (200 ok), `curl -i -X POST localhost:8080/health` (405), `curl -i localhost:8080/` (404)

**Dependencies:** Task 1

**Files likely touched:** `backend/internal/handlers/health_test.go`, `backend/internal/handlers/health.go`, `backend/main.go`

**Estimated scope:** Small (3 dosya) · **Durum:** tamamlandı (2026-12-13)

## Checkpoint: V2 tamam
- [x] `go test ./...`, gofmt/build/vet temiz
- [x] curl: /health 200 `ok`, POST /health 405, / 404
- [x] İnsan incelemesi yapıldı
