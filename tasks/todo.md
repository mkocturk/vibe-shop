# Görevler: vibe-shop Backend — V3 (ürünler)

Source spec: SPEC.md · Plan: tasks/plan.md · Test sonuçları: tasks/test-log.md

Tamamlananlar: Görev 1 (iskelet, V1), Görev 2 (`GET /health`, V2).

## Görev 3: `GET /products`, tüm ürünler

`vibe-shop-db`'yi kur, GORM ile bağlan, tabloyu ve üç ürünü hazırla, listeyi JSON olarak dön.

**Kabul:**
- [x] `GET /products` → `200`, `application/json`, üç ürün id sırasıyla, doğru ad ve fiyatla
- [x] `POST /products` → `405`; `/health` testleri hâlâ geçiyor
- [x] Sunucu iki kez açılınca ürün sayısı yine üç

**Doğrulama:**
- [x] Testin önce başarısız olduğu görüldü
- [x] `go test ./...` geçti, `vibe-shop-db` gerekmedi, geride test container'ı kalmadı
- [x] `gofmt -l .`, `go vet ./...`, `go build -o /dev/null .` temiz
- [x] `go run .` + `curl -i localhost:8080/products`
- [x] Commit atıldı

**Bağımlılık:** yok
**Dosyalar:** `internal/store/products.go`, `internal/handlers/products.go`, `internal/handlers/products_test.go`,
`internal/handlers/health_test.go`, `main.go` (ayrıca `go.mod`, `go.sum`)

## Görev 4: `GET /products/{id}`, tek ürün

**Kabul:**
- [x] `GET /products/1` → `200`, Tişört, `19999`
- [x] `GET /products/abc` → `400`; `GET /products/999` → `404`

**Doğrulama:**
- [x] Testin önce başarısız olduğu görüldü
- [x] `go test ./...` geçti; `gofmt`, `go vet`, build temiz
- [x] curl ile `/products/1`, `/products/abc`, `/products/999`
- [x] Commit atıldı

**Bağımlılık:** Görev 3
**Dosyalar:** `internal/store/products.go`, `internal/handlers/products.go`, `internal/handlers/products_test.go`,
`internal/handlers/health_test.go`, `main.go`

## Kontrol: V3 tamam
- [x] Sunucu çalışırken `docker stop vibe-shop-db` → `/products` ve `/products/1` `500`, `/health` `200`
- [x] `docker start vibe-shop-db` → `/products` yeniden `200`
- [x] PostgreSQL kapalıyken `go run .` anlaşılır bir hatayla çıkar
- [x] SPEC.md'deki "V3 ne zaman biter" listesi işaretlendi (kullanıcı onayı hariç)
- [x] `vibe-shop-db` açık bırakıldı, komutlar kullanıcıya verildi
- [ ] Kullanıcı denedi ve onayladı; `vibe-shop-db` ancak bundan sonra kapatıldı
