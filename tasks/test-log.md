# Test günlüğü

Claude'un yaptığı denemeler ve gerçek sonuçları. Uzun çıktılar kısaltıldı. Kullanıcının kendi denemeleri burada yok.

## 2026-12-15 · V3 · Görev 3: `GET /products` (commit `cdf675a`)

**testcontainers denemesi** (14:49, proje dışında): Docker 29.10.2 ile geçici `postgres:17` açıldı ve silindi. Geçti.

**`go test ./...`, kod yazılmadan önce** (14:50): beklendiği gibi başarısız.
```
--- FAIL: TestProductsGETReturnsAllProducts
    Content-Type = "", want "application/json"
    body "" is not a JSON product list: unexpected end of JSON input
--- FAIL: TestOpenTwiceKeepsThreeProducts
    products = [], want [{1 Tişört 19999} {2 Kupa 8990} {3 Defter 4500}]
```
`POST /products` ve `/health` testleri bu aşamada da geçti.

**`go test ./...`, kod yazıldıktan sonra:** 5 testin 5'i geçti. `gofmt`, `go vet`, build temiz.

**curl, `vibe-shop-db` ile** (14:51), sunucu iki kez açıldı, ikisinde de aynı:

| İstek | Sonuç |
|---|---|
| `GET /products` | `200`, `[{"id":1,"name":"Tişört","price":19999},{"id":2,"name":"Kupa","price":8990},{"id":3,"name":"Defter","price":4500}]` |
| `POST /products` | `405` |
| `GET /health` | `200`, `ok` |

İkinci açılıştan sonra tabloda yine 3 satır var. Geride test container'ı kalmadı.

## 2026-12-15 · V3 · Görev 4: `GET /products/{id}` (commit `1e46d8c`)

**`go test`, kod yazılmadan önce:** beklendiği gibi başarısız.
```
--- FAIL: TestProductGETReturnsProduct
    Content-Type = "", want "application/json"
    body "" is not a JSON product: unexpected end of JSON input
--- FAIL: TestProductGETNonNumericIDReturnsBadRequest
    status = 200, want 400
--- FAIL: TestProductGETMissingReturnsNotFound
    /products/999: status = 200, want 404
    /products/0: status = 200, want 404
```
`TestProductPOSTReturnsMethodNotAllowed` baştan geçti: `405`'i Go kendisi dönüyor.

**`go test ./...`, kod yazıldıktan sonra:** 9 testin 9'u geçti. `gofmt`, `go vet`, build temiz.

**curl** (15:01). 8080'de başka bir sunucu açık olduğu için aynı kod geçici olarak 8081'de çalıştırıldı.

| İstek | Sonuç |
|---|---|
| `GET /products/1` | `200`, `{"id":1,"name":"Tişört","price":19999}` |
| `GET /products/abc` | `400`, `invalid product id` |
| `GET /products/999` | `404`, `product not found` |
| `POST /products/1` | `405` |
| `GET /products`, `GET /health` | `200` |

Geride test container'ı kalmadı.

## 2026-12-15 · V3 · Son kontrol: veritabanı kapanırsa

15:03, sunucu yine 8081'de.

| Adım | İstek | Sonuç |
|---|---|---|
| Veritabanı açık | `/products` | `200` |
| `docker stop vibe-shop-db` | `/products` | `500`, `internal server error` |
| | `/products/1` | `500`, `internal server error` |
| | `/health` | `200`, `ok` |
| `docker start vibe-shop-db` | `/products` | `200`, üç ürün; sunucu yeniden başlatılmadı |
| | `/products/1` | `200` |

Asıl hata yalnızca sunucu log'una yazıldı, kullanıcıya gösterilmedi.

**Veritabanı kapalıyken `go run .`:** sunucu açılmadı, çıkış kodu 1.
```
open database: failed to connect to `user=postgres database=vibeshop`: 127.0.0.1:5432 (127.0.0.1): dial error: dial tcp 127.0.0.1:5432: connect: connection refused
```
Kontrolden sonra `vibe-shop-db` açık bırakıldı, tabloda yine 3 ürün var.

## 2026-12-15 · V4 · Görev 5: ürün adresleri `/api` altında

**`go test`, adresler değişmeden önce:** beklendiği gibi başarısız.
```
--- FAIL: TestProductsGETReturnsAllProducts             status = 404, want 200
--- FAIL: TestProductsPOSTReturnsMethodNotAllowed       status = 404, want 405
--- FAIL: TestProductGETReturnsProduct                  status = 404, want 200
--- FAIL: TestProductGETNonNumericIDReturnsBadRequest   status = 404, want 400
--- FAIL: TestProductPOSTReturnsMethodNotAllowed        status = 404, want 405
--- FAIL: TestOldProductsPathReturnsNotFound            status = 200, want 404
```

**`go test ./...`, sonra:** 10 testin 10'u geçti. `gofmt`, `go vet`, build temiz. Geride test container'ı kalmadı.

**curl** (16:23, `go run .`, `vibe-shop-db` ile):

| İstek | Sonuç |
|---|---|
| `GET /api/products` | `200`, üç ürün |
| `GET /api/products/1` | `200`, `{"id":1,"name":"Tişört","price":19999}` |
| `GET /api/products/abc` | `400`, `invalid product id` |
| `GET /api/products/999` | `404`, `product not found` |
| `POST /api/products` | `405` |
| `GET /products`, `GET /products/1` | `404`, `404 page not found` |
| `GET /health` | `200`, `ok` |

## 2026-12-15 · V4 · Görev 6: sepet aç ve gör

**`go test`, kod yazılmadan önce:** beklendiği gibi başarısız.
```
--- FAIL: TestCartPOSTOpensEmptyCart           status = 200, want 201
--- FAIL: TestCartPOSTGivesEachCartItsOwnID    status = 200, want 201
--- FAIL: TestCartGETReturnsCart               status = 200, want 201
--- FAIL: TestCartErrors
    GET /api/carts/abc: status = 200, want 400
    GET /api/carts/999999: status = 200, want 404
    GET /api/carts/0: status = 200, want 404
```
`TestCartErrors` içindeki iki `405` satırı baştan doğruydu: `405`'i Go kendisi dönüyor.

**`go test ./...`, sonra:** 14 testin 14'ü geçti. `gofmt`, `go vet`, build temiz. Geride test container'ı kalmadı.

**curl** (16:33, `vibe-shop-db` ile). 8080'de kullanıcının sunucusu açık olduğu için aynı kod geçici olarak 8081'de çalıştırıldı.

| İstek | Sonuç |
|---|---|
| `POST /api/carts` | `201`, `{"id":1,"items":[],"total":0}` |
| `POST /api/carts` (ikinci kez) | `201`, `{"id":2,"items":[],"total":0}` |
| `GET /api/carts/1` | `200`, `{"id":1,"items":[],"total":0}` |
| `GET /api/carts/abc` | `400`, `invalid cart id` |
| `GET /api/carts/999` | `404`, `cart not found` |
| `GET /api/carts`, `DELETE /api/carts/1` | `405` |
| Sunucu kapatılıp açıldıktan sonra `GET /api/carts/1` ve `/2` | `200`, sepetler yerinde |
| `GET /api/products` | `200`, üç ürün hâlâ yerinde |
