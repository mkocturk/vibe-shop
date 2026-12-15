# Görevler: vibe-shop Backend — V3 (ürünler)

Source spec: SPEC.md · Plan: tasks/plan.md

Tamamlananlar: Görev 1 (iskelet, V1), Görev 2 (`GET /health`, V2).

## Görev 3: `GET /products`, tüm ürünler

`vibe-shop-db`'yi kur, GORM ile bağlan, tabloyu ve üç ürünü hazırla, listeyi JSON olarak dön.

**Kabul:**
- [ ] `GET /products` → `200`, `application/json`, üç ürün id sırasıyla, doğru ad ve fiyatla
- [ ] `POST /products` → `405`; `/health` testleri hâlâ geçiyor
- [ ] Sunucu iki kez açılınca ürün sayısı yine üç

**Doğrulama:**
- [ ] Testin önce başarısız olduğu görüldü
- [ ] `go test ./...` geçti, `vibe-shop-db` gerekmedi, geride test container'ı kalmadı
- [ ] `gofmt -l .`, `go vet ./...`, `go build -o /dev/null .` temiz
- [ ] `go run .` + `curl -i localhost:8080/products`
- [ ] Commit atıldı

**Bağımlılık:** yok
**Dosyalar:** `internal/store/products.go`, `internal/handlers/products.go`, `internal/handlers/products_test.go`,
`internal/handlers/health_test.go`, `main.go` (ayrıca `go.mod`, `go.sum`)

## Görev 4: `GET /products/{id}`, tek ürün

**Kabul:**
- [ ] `GET /products/1` → `200`, Tişört, `19999`
- [ ] `GET /products/abc` → `400`; `GET /products/999` → `404`

**Doğrulama:**
- [ ] Testin önce başarısız olduğu görüldü
- [ ] `go test ./...` geçti; `gofmt`, `go vet`, build temiz
- [ ] curl ile `/products/1`, `/products/abc`, `/products/999`
- [ ] Commit atıldı

**Bağımlılık:** Görev 3
**Dosyalar:** `internal/store/products.go`, `internal/handlers/products.go`, `internal/handlers/products_test.go`,
`internal/handlers/health_test.go`, `main.go`

## Kontrol: V3 tamam
- [ ] Sunucu çalışırken `docker stop vibe-shop-db` → `/products` ve `/products/1` `500`, `/health` `200`
- [ ] `docker start vibe-shop-db` → `/products` yeniden `200`
- [ ] PostgreSQL kapalıyken `go run .` anlaşılır bir hatayla çıkar
- [ ] SPEC.md'deki "V3 ne zaman biter" listesi işaretlendi
- [ ] `vibe-shop-db` açık bırakıldı, komutlar kullanıcıya verildi
- [ ] Kullanıcı denedi ve onayladı; `vibe-shop-db` ancak bundan sonra kapatıldı
