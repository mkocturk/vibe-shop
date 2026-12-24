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

## 2026-12-15 · V4 · Görev 7: sepete ürün ekle

**`go test`, kod yazılmadan önce:** yedi yeni testin yedisi de beklendiği gibi başarısız (kısaltıldı).
```
--- FAIL: TestCartItemPOSTReturnsUpdatedCart               body = "", want {"id":5,"items":[{"product_id":2,...
--- FAIL: TestCartItemPOSTSameProductAddsQuantities        items = [], want [{2 Kupa 8990 3}]
--- FAIL: TestCartItemsAreOrderedByProductAndKeptPerCart   total = 0, want 28999
--- FAIL: TestCartItemPOSTAtTheSameTimeLosesNothing        items = [], want [{2 Kupa 8990 20}]
--- FAIL: TestCartItemPOSTAllowsUpTo100                    99 + 2: status = 200, want 400
--- FAIL: TestCartItemPOSTErrorsLeaveCartUnchanged         "not json": status = 200, want 400
--- FAIL: TestCartItemPOSTUnknownCart                      missing cart: status = 200, want 404
```

**`go test -race ./...`, sonra:** 21 testin 21'i geçti. `gofmt`, `go vet`, build temiz. Geride test container'ı kalmadı.
Eşzamanlı testte aynı sepete aynı anda 20 ekleme yapıldı, adet 20 oldu.

**curl** (16:43, `go run .`, `vibe-shop-db` ile). `POST /api/carts` 4 numaralı sepeti açtı, sonra sırayla
`POST /api/carts/4/items`:

| Gövde | Sonuç |
|---|---|
| `{"product_id": 2, "quantity": 2}` | `200`, Kupa adet 2, toplam `17980` |
| `{"product_id": 2, "quantity": 1}` | `200`, tek satır, Kupa adet 3, toplam `26970` |
| `{"product_id": 1, "quantity": 1}` | `200`, önce Tişört sonra Kupa, toplam `46969` |
| `{"product_id": 2, "quantity": 98}` (3 + 98) | `400`, `a cart can hold at most 100 of one product` |
| adet `0` ve `101` | `400`, `quantity must be between 1 and 100` |
| `bozuk` | `400`, `invalid JSON body` |
| `{"product_id": 999, "quantity": 1}` | `404`, `product not found` |
| Olmayan sepet (`/999999/items`) | `404`, `cart not found` |
| `/abc/items` | `400`, `invalid cart id` |

Hatalardan sonra `GET /api/carts/4` yine Tişört 1, Kupa 3, toplam `46969`: sepet değişmedi.

## 2026-12-15 · V4 · Görev 8: fiyatlar spec'e uyduruldu

**`go test`, kod yazılmadan önce:** 24 testin 14'ü beklendiği gibi başarısız (birkaç örnek).
```
--- FAIL: TestFormatTL                            formatTL(199990) = "", want "1.999,90 TL"
--- FAIL: TestProductGETReturnsProduct            product = {1 Tişört 19999 }, want {1 Tişört 19999 199,99 TL}
--- FAIL: TestCartGETReturnsCart                  "total_text":"", want "total_text":"0,00 TL"
--- FAIL: TestCartShowsNewPriceAfterPriceChange   items = [{2 Kupa 9990  2 0 }], want [{2 Kupa 9990 99,90 TL 2 19980 199,80 TL}]
--- FAIL: TestDatabaseRejectsNegativePrice        price -1 was accepted
```
Fiyat değişimi testinde sepet yeni fiyatı (`9990`) zaten gösteriyordu, eksik olan yalnızca yeni alanlardı:
Görev 7'nin kodu doğruydu, testi eksikti.

**`go test -race ./...`, sonra:** 24 testin 24'ü geçti. `gofmt`, `go vet`, build temiz. Geride test container'ı kalmadı.

**curl** (16:50, `go run .`, `vibe-shop-db` ile):

| İstek | Sonuç |
|---|---|
| `GET /api/products` | `200`, fiyatlar `199,99 TL`, `89,90 TL`, `45,00 TL` |
| `GET /api/products/1` | `200`, `{"id":1,"name":"Tişört","price":19999,"price_text":"199,99 TL"}` |
| `GET /api/carts/1` (boş) | `200`, `{"id":1,"items":[],"total":0,"total_text":"0,00 TL"}` |
| `GET /api/carts/4` | `200`, Tişört 1 → `199,99 TL`, Kupa 3 → `269,70 TL`, toplam `46969`, `469,69 TL` |

**`vibe-shop-db`'deki eski tablo:** sunucu açılınca `CHECK (price >= 0)` kuralı eklendi. Eksi fiyat denemesi reddedildi
(`violates check constraint "chk_products_price"`). Üç ürün ve 4 numaralı sepet değişmedi.

## 2026-12-15 · V4 · Ek kurallar: gövde boyutu ve `product_id`

**`go test`, kod yazılmadan önce:** beklendiği gibi başarısız.
```
--- FAIL: TestCartItemPOSTErrorsLeaveCartUnchanged
    {"quantity": 1}: status = 404, want 400
    {"product_id": 0, "quantity": 1}: status = 404, want 400
    {"product_id": -1, "quantity": 1}: status = 404, want 400
    1 MB'tan büyük gövde: status = 200, want 400
```

**`go test -race ./...`, sonra:** 24 testin 24'ü geçti. `gofmt`, `go vet`, build temiz.

**curl** (16:59, `go run .`, `vibe-shop-db` ile), `POST /api/carts/5/items`:

| Gövde | Sonuç |
|---|---|
| `product_id` yok ya da `0` | `400`, `product_id is missing or invalid` |
| 1 MB'tan büyük | `400`, `invalid or too large JSON body` |
| `product_id` `999` | `404`, `product not found` |
| Geçerli | `200`, Kupa adet 1 |

## 2026-12-15 · V4 · Görev 9: adet değiştir ve ürün çıkar

**`go test`, kod yazılmadan önce:** üç yeni testin üçü de beklendiği gibi başarısız (kısaltıldı).
```
--- FAIL: TestCartItemPUTSetsQuantity
--- FAIL: TestCartItemDELETERemovesOnlyThatProduct     body = "", want {"id":14,"items":[{"product_id":1,...
--- FAIL: TestCartItemChangeErrorsLeaveCartUnchanged
    PUT, adet 0: status = 200, want 400
    PUT, sepette olmayan ürün: status = 200, want 404
    DELETE, olmayan sepet: status = 200, want 404
```

**`go test -race ./...`, sonra:** 27 testin 27'si geçti. `gofmt`, `go vet`, build temiz. Geride test container'ı kalmadı.

**curl, baştan sona** (17:00, `go run .`, `vibe-shop-db` ile), 6 numaralı sepet:

| İstek | Sonuç |
|---|---|
| `POST .../items`, 2 Kupa | `200`, adet 2, `179,80 TL` |
| `POST .../items`, 1 Kupa daha | `200`, adet 3, `269,70 TL` |
| `PUT .../items/2`, adet 1 | `200`, adet 1, `89,90 TL` |
| `DELETE .../items/2` | `200`, sepet boş, `0,00 TL` |

**curl, hatalar** (sepette 3 Kupa varken):

| İstek | Sonuç |
|---|---|
| `GET /api/products/abc`, `GET /api/carts/abc` | `400` |
| `GET /api/products/999`, `GET /api/carts/999999` | `404` |
| `POST`: bozuk JSON, `product_id` yok, 98 Kupa daha | `400` |
| `POST`: olmayan ürün | `404`, `product not found` |
| `PUT`: bozuk JSON, adet 0, adet 101, `/items/abc` | `400` |
| `PUT`: sepette olmayan ürün, olmayan sepet | `404` |
| `DELETE`: `/items/abc` | `400` |
| `DELETE`: sepette olmayan ürün, olmayan sepet | `404` |
| `PATCH` | `405` |

Hatalardan sonra sepet yine 3 Kupa, `269,70 TL`. Sunucu kapatılıp açılınca 6 ve 4 numaralı sepetler yerindeydi.

## 2026-12-15 · V4 · Son kontrol: veritabanı kapanırsa

17:29, `vibe-shop-db` kullanıcının onayıyla durduruldu. Aynı kod geçici olarak 8081'de çalıştırıldı.

| Adım | İstek | Sonuç |
|---|---|---|
| Veritabanı açık | `GET /api/carts/6` | `200`, 3 Kupa |
| `docker stop vibe-shop-db` | Sepet açma, görme, ekleme, adet değiştirme, çıkarma | Beşi de `500`, `internal server error` |
| | `GET /api/products` | `500`, `internal server error` |
| | `GET /health` | `200`, `ok` |
| `docker start vibe-shop-db` | `GET /api/carts/6` | `200`, yine 3 Kupa; sunucu yeniden başlatılmadı |
| | `GET /api/products/1` | `200` |

Asıl hata yalnızca sunucu log'una yazıldı. `vibe-shop-db` açık bırakıldı, ürünler ve sepetler yerinde.

## 2026-12-16 · V4 · Kullanıcı onayı

Kullanıcı sepeti kendisi denedi ve "geçti" dedi. V4 tamam, `vibe-shop-db` bundan sonra durduruldu.

## 2026-12-18 · V5 · Görev 10: sepetin ortak kodunu ayır

Davranış değişmediği için yeni test yazılmadı, test dosyalarına dokunulmadı.

**`go test -race ./...`:** değişiklikten önce de sonra da geçti (27 test). `gofmt`, `go vet`, build temiz.

**curl** (16:32, `vibe-shop-db` ile), 7 numaralı sepet:

| İstek | Sonuç |
|---|---|
| `POST /api/carts` | sepet boş, `0,00 TL` |
| `POST .../items`, 2 Kupa, sonra 1 Defter | `200`, `224,80 TL` |
| `PUT .../items/2`, adet 1 | `200`, `134,90 TL` |
| `DELETE .../items/3` | `200`, `89,90 TL` |
| `POST .../items`, 100 Kupa daha | `400` |
| Olmayan sepet, sepette olmayan ürün | `404` |

## 2026-12-18 · V5 · Görev 11: sipariş ver

**`go test`, kod yazılmadan önce:** davranış testlerinin 7'si de beklendiği gibi başarısız (kısaltıldı). `GET /api/orders` → `405` testi bu aşamada da geçti, çünkü route kayıtlıydı.
```
--- FAIL: TestOrderPOSTReturnsOrderAndEmptiesCart      status = 200, want 201, body ""
--- FAIL: TestOrderPOSTAtTheSameTimeMakesOneOrder      status counts = map[200:20], want one 201 and nineteen 400
--- FAIL: TestOrderPOSTKeepsCartWhenOrderCannotBeSaved relation "order_items" does not exist
```

**`go test -race ./...`, sonra:** 35 testin 35'i geçti. Aynı anda 20 istek testi ayrıca 10 kez tekrarlandı, hepsi geçti. `gofmt`, `go vet`, build temiz. Geride test container'ı kalmadı.

**curl** (16:34, `vibe-shop-db` ile), 8 numaralı sepet:

| İstek | Sonuç |
|---|---|
| `POST /api/orders`, 2 Kupa ve 1 Defter | `201`, sipariş 1, `22480`, `224,80 TL`, saat UTC |
| `GET /api/carts/8` | `200`, sepet boş |
| Aynı istek yeniden | `400`, `cart is empty` |
| Sepete 1 Tişört eklenip aynı anda 20 istek | 1 tane `201` (sipariş 2), 19 tane `400` |
| Bozuk JSON, `{}`, `cart_id` 0, 1 MB'tan büyük gövde | `400` |
| Olmayan sepet | `404`, `cart not found` |
| `GET /api/orders` | `405` |

**psql:** `orders`'ta 2, `order_items`'ta 3 satır var, değerler doğru. `order_items`'ın tek foreign key'i `orders`'a. Yeni tablolar açılınca ürün (3), sepet (7) ve sepet ürünü (5) sayıları değişmedi.

## 2026-12-18 · V5 · Görev 12: siparişi gör

**`go test`, kod yazılmadan önce:** üç yeni testin üçü de beklendiği gibi başarısız (kısaltıldı).
```
--- FAIL: TestOrderGETReturnsTheSameBodyAsPOST         body = "", want "{\"id\":8,...
--- FAIL: TestOrderStaysTheSameWhenProductChanges
--- FAIL: TestOrderGETErrors                           GET /api/orders/999999: 200 "", want 404 "order not found\n"
```

**`go test -race ./...`, sonra:** 38 testin 38'i geçti. `gofmt`, `go vet`, build temiz. Geride test container'ı kalmadı.

**curl** (16:37, `vibe-shop-db` ile). Sipariş 1 ve 2 Görev 11'de verilmişti, sunucu o zamandan beri kapatılıp açıldı:

| İstek | Sonuç |
|---|---|
| `GET /api/orders/1` | `200`, Görev 11'deki `POST` yanıtının aynısı, `224,80 TL` |
| `GET /api/orders/2` | `200`, 1 Tişört, `199,99 TL` |
| `GET /api/orders/abc` | `400` |
| `GET /api/orders/999` | `404`, `order not found` |
| `PUT` ve `DELETE /api/orders/1` | `405` |

## 2026-12-18 · V5 · Son kontrol

16:39, `go run .` yerine aynı kodun derlenmiş hali, `vibe-shop-db` ile. `vibe-shop-db` kullanıcının onayıyla kısa süre durduruldu.

| Adım | Sonuç |
|---|---|
| `/health`, ürün listesi, tek ürün, olmayan ürün | `200`, `200`, `200`, `404` |
| Sepet 9: ekleme, adet değiştirme, çıkarma | `200`, 2 Kupa ve 1 Defter, `224,80 TL` |
| `POST /api/orders` | `201`, sipariş 3, `22480`, `224,80 TL`; `GET` aynı gövdeyi döner, sepet boş |
| Aynı istek yeniden | `400`, `cart is empty` |
| Sepete 1 Tişört eklenip yeniden sipariş | `201`, sipariş 4 |
| Sunucu kapatılıp açıldı | Sipariş 3 aynı |
| `docker stop vibe-shop-db` | Sipariş verme ve görme, sepet, ürünler `500`, `internal server error`; `/health` `200` |
| `docker start vibe-shop-db` | Sipariş 3 aynı, sepette 1 Kupa duruyor, yeni sipariş `201` (sipariş 5); sunucu yeniden başlatılmadı |

Asıl hata yalnızca sunucu log'una yazıldı. Hata tablosunun siparişle ilgili diğer satırları Görev 11 ve 12'de curl ile denendi. Ad ve fiyat değişikliği yalnızca `go test` ile denendi.

## 2026-12-18 · V5 · Kullanıcı onayı

Kullanıcı "Tamamdır" diyerek V5'i onayladı ve V6'ya geçilmesini istedi. `vibe-shop-db` bundan sonra durduruldu.

## 2026-12-18 · Ekip kurulumu: Docker ve README

Dosyalar temiz bir klasöre kopyalandı, README'deki adımlar Linux'ta denendi (Docker Compose 5.8.1). Sonunda deneme container'ları, verisi ve imajı silindi.

| Adım | Sonuç |
|---|---|
| `docker compose up --build` (`postgres:17` zaten inikti) | 38 saniyede açıldı, üç ürün geldi |
| `backend/api.http`'deki 21 istek | Hepsi beklenen kodu döndü (V6'nın 3 isteği henüz `405`) |
| `docker compose down`, sonra `up` | Sipariş yerinde |
| Yalnızca `db` Docker'da, API bilgisayarda | Aynı sipariş görünüyor |
| 8080 doluyken `up` | `address already in use`; `.env`'e `API_PORT=8081` ve `DB_PORT=5433` yazınca açıldı |
| `docker compose down -v` | Veriler silindi |

`go test -race ./...` geçti; `gofmt`, `go vet`, build temiz. Windows ve macOS'ta denenmedi.

## 2026-12-18 · V6 · Görev 13: ürün ekle

**`go test`, kod yazılmadan önce:** beş yeni testin beşi de beklendiği gibi başarısız (kısaltıldı).
```
--- FAIL: TestProductPOSTAddsProduct                          status = 200, want 201, body ""
--- FAIL: TestProductPOSTAcceptsLimitsAndRepeatedNames
--- FAIL: TestProductPOSTErrorsAddNothing                     "{}": status = 200, want 400
--- FAIL: TestOpenNumbersProductsInDatabaseFromV5
--- FAIL: TestOpenAddsSamplesOnlyWhenThereAreNoProducts       after deleting one: products = [{1 ...} {2 ...} {3 ...}]
```

**`go test -race ./...`, sonra:** 43 testin 43'ü geçti. `gofmt`, `go vet`, build temiz. `POST /api/products` artık çalıştığı için eski `405` testi `DELETE /api/products`'a çevrildi.

**curl** (17:21, V5'ten kalan `vibe-shop-db` ile). Yeni sürüm açılınca ürün, sepet ve sipariş sayıları değişmedi:

| İstek | Sonuç |
|---|---|
| `POST /api/products`, `"  Kalem "`, `1500` | `201`, ürün 4, ad `Kalem`, `15,00 TL` |
| `GET /api/products/4` ve liste | `200`, Kalem görünüyor |
| Bozuk JSON; ad yok, boşluk ya da `\u0000` içeriyor; fiyat yok, 0, 100.000.001, 1.5 | `400` |
| `DELETE /api/products` | `405` |
| Sunucu kapatılıp açıldı | 4 ürün yerinde, sipariş 3 aynı |

## 2026-12-18 · V6 · Görev 14: ürün güncelle

**`go test`, kod yazılmadan önce:** üç yeni testin üçü de beklendiği gibi başarısız (kısaltıldı).
```
--- FAIL: TestProductPUTChangesOnlyThatProduct     body = "", want "{\"id\":4,\"name\":\"Dolma Kalem\",...
--- FAIL: TestProductPUTChangesCartsButNotOrders   total = 3000, want 5000
--- FAIL: TestProductPUTErrorsChangeNothing        id 999999: 200 "", want 404 "product not found\n"
```

**`go test -race ./...`, sonra:** 46 testin 46'sı geçti. `gofmt`, `go vet`, build temiz.

**curl** (17:28, `vibe-shop-db` ile). Ürün 4 (Kalem, `15,00 TL`) önce iki sepete eklendi, biri siparişe çevrildi:

| İstek | Sonuç |
|---|---|
| `PUT /api/products/4`, `" Dolma Kalem "`, `2500` | `200`, `Dolma Kalem`, `25,00 TL`; diğer ürünler aynı |
| `GET /api/carts/11` | `200`, yeni ad ve fiyat, toplam `50,00 TL` |
| `GET /api/orders/6` | `200`, eski ad ve fiyat, toplam `30,00 TL` |
| Ad yok, fiyat 0, `/api/products/abc` | `400` |
| Olmayan ürün | `404`, `product not found` |

**Docker Compose** (ayrı proje, boş veritabanı): `api.http`'deki bütün istekler beklenen kodu döndü, ürün silme henüz `405`.

## 2026-12-18 · V6 · Görev 15: ürün sil

**`go test`, kod yazılmadan önce:** dört yeni testin dördü de beklendiği gibi başarısız (kısaltıldı).
```
--- FAIL: TestProductDELETERemovesProduct                   response = 200 "", want 204 and no body
--- FAIL: TestProductDELETEEmptiesCartsButKeepsOrders
--- FAIL: TestProductDELETEErrors                           DELETE 999999: status = 200, want 404
--- FAIL: TestProductDELETEAtTheSameTimeAsCartsAndOrders
```
Silme yazılıp `AddItem`'daki foreign key önlemi eklenmeden önce aynı anda silme testi 3 çalıştırmada 102 kez `500` yakaladı. Önlemle 10 çalıştırmanın hepsi geçti.

**`go test -race ./...`, sonra:** 50 testin 50'si geçti. `gofmt`, `go vet`, build temiz.

**curl** (17:36, `vibe-shop-db` ile). Ürün 4 sepet 11'de ve sipariş 6'daydı:

| İstek | Sonuç |
|---|---|
| `DELETE /api/products/4` | `204`, gövdesiz |
| `GET` ve yeniden `DELETE /api/products/4` | `404` |
| `GET /api/carts/11` | Ürün 4 yok, 1 Kupa duruyor; toplam `139,90 TL`'den `89,90 TL`'ye indi |
| `GET /api/orders/6` | Aynı, Kalem görünüyor |
| Silinen ürünü sepete ekleme | `404`, `product not found` |
| `DELETE /api/products/abc`, `PATCH /api/products/1` | `400`, `405` |

**Docker Compose** (ayrı proje, boş veritabanı): `api.http`'deki bütün istekler beklenen kodu döndü. Defter silinip API yeniden açılınca geri gelmedi. Bütün ürünler silinip yeniden açılınca üç örnek 6, 7 ve 8 numarayla geldi.

## 2026-12-18 · V6 · Son kontrol

17:41, derlenmiş sunucu ve `vibe-shop-db` ile. `vibe-shop-db` kullanıcının onayıyla kısa süre durduruldu.

| Adım | Sonuç |
|---|---|
| Ürün 5 (Silgi, `5,00 TL`) eklendi, iki sepete kondu, biri siparişe çevrildi | `201`, sipariş 7 |
| Fiyat `7,50 TL` yapıldı | `200`; sepet yeni fiyatı gösterir, sipariş 7 aynı |
| `POST` ve `PUT`: fiyat yok, ad boşluk, `\u0000`, fiyat 100.000.001 | `400`, ürün değişmedi |
| `PUT` ve `DELETE`, olmayan ürün | `404` |
| `docker stop vibe-shop-db` | `POST`, `PUT`, `DELETE` `500`, `internal server error`; `/health` `200` |
| `docker start vibe-shop-db` | Ürün 5 aynı; sunucu yeniden başlatılmadı |
| Ürün 5 silindi | `204`, sonra `404`; sepetten çıktı, toplam `67,50 TL`'den `45,00 TL`'ye indi, sipariş 7 aynı |
| Sunucu kapatılıp açıldı | Ürün listesi baştakiyle aynı, sipariş 7 aynı |

Asıl hata yalnızca sunucu log'una yazıldı. Örnek ürünlerin geri gelme kuralı Görev 15'te Docker Compose ile denendi. Kod Görev 15'ten beri değişmediği için `go test` yeniden çalıştırılmadı.

## 2026-12-18 · V6 · Kullanıcı onayı

Kullanıcı "V6 onaylıyorum" dedi. V6 tamam, `vibe-shop-db` bundan sonra durduruldu.

## 2026-12-19 · Veritabanı ayarları `.env`'de

`go test ./...` geçti; `gofmt`, `go vet`, build temiz. Docker Compose, her satır ayrı ve geçici bir projede (portlar 18081 ve 15433):

| Deneme | Sonuç |
|---|---|
| Varsayılan ad, kullanıcı, parola | Üç ürün, `200`; bilgisayardan yanlış parolayla bağlantı reddedildi |
| Sunucu Docker dışında, `DATABASE_URL` ile | `listening on :8080` |
| Başka ad ve kullanıcı, içinde `@ / : #`, boşluk ve `$` olan parola | Üç ürün, `200` |
| Var olan veritabanında kullanıcı ve parola değiştirildi | API açılmadı, `password authentication failed`; `README.md`'de çözümü var |
| Eski `compose.yaml` ile parolasız oluşmuş veritabanı, yeni `compose.yaml` | Açıldı, eski sepet duruyor |

## 2026-12-19 · Görev 16 · Kayıt ve giriş

**`go test`, kod yazılmadan önce:** yeni testler beklendiği gibi başarısız (`status = 501, want 201`).

**Denemede bulunan hata:** veritabanı hatası olunca GORM başarısız SQL'i değerleriyle, yani parola özetiyle birlikte log'a yazıyordu. `ParameterizedQueries` ayarı `Raw(...).Scan(...)` sorgularında işlemiyor. GORM'un log'u kapatıldı; hatayı handler'lar zaten yazıyor. Bunun testi düzeltmeden önce başarısız, sonra geçti.

**`go test -race ./...`, sonra:** 60 testin 60'ı geçti. `gofmt`, `go vet`, build temiz. Süre `-race` olmadan yaklaşık 4 saniyeden 6 saniyeye çıktı.

**curl** (geçici bir Compose projesi, boş veritabanı):

| İstek | Sonuç |
|---|---|
| `POST /api/register`, `Ayse` | `201`, `{"id":1,"username":"ayse"}` |
| Aynı ad yeniden | `409` |
| 2 harfli ad; 4 karakterli parola | `400` |
| `POST /api/login` | `200`, token ve 24 saat sonrası |
| Yanlış parola; olmayan kullanıcı | İkisi de `401`, aynı metin, ikisi de yaklaşık 0,1 saniye |
| `GET /api/login` | `405` |
| `psql` ile `users` | Parola yok, `pbkdf2-sha256$600000$...` var |
| Veritabanı kapalı ya da `users` okunamıyor | `500`; log'da hata var, parola, özet ve token yok |
| Veritabanı ve API yeniden açıldı | Aynı kullanıcı giriş yapabildi |
| `JWT_SECRET=kisa` | Sunucu açılmadı, `JWT_SECRET must be at least 32 characters` |

## 2026-12-19 · Görev 17 · Yönetici ve ürün yetkisi

**`go test`, kod yazılmadan önce:** üç yeni test beklendiği gibi başarısız (kısaltıldı).
```
--- FAIL: TestProductChangesNeedAdmin    POST /api/products without a token: status = 201, want 401
--- FAIL: TestBadTokensAreRefused        expired: status = 404, want 401
--- FAIL: TestEnsureAdmin                "customer", "gizli-parola": no error
```
**`go test -race ./...`, sonra:** 63 testin 63'ü geçti. `gofmt`, `go vet`, build temiz.

**curl** (20:21, geçici bir Compose projesi, boş veritabanı):

| İstek | Tokensız | Müşteri | Yönetici |
|---|---|---|---|
| `POST /api/products` | `401` | `403` | `201` |
| `PUT /api/products/2` | `401` | `403` | `200` |
| `DELETE /api/products/2` | `401` | `403` | `204` |
| `GET /api/products` | `200` | - | - |

| Deneme | Sonuç |
|---|---|
| Değiştirilmiş token | `401` |
| `JWT_SECRET` boşken yeniden başlatma | Eski token `401`; hâlâ tek yönetici var |
| Yönetici varken başka `ADMIN_` ayarları | Yönetici değişmedi, yenisi eklenmedi |
| Boş veritabanında `ADMIN_USERNAME=patron` | Yönetici `patron`; `admin` / `admin1234` `401` |
| Boş veritabanında kısa `ADMIN_PASSWORD` | Sunucu açılmadı, nedeni log'da |
| Veritabanı kapalı | `500`; log'da parola, özet ve token yok |

## 2026-12-19 · Görev 18 · Kişisel sepet ve sipariş verme

**`go test`, kod değişmeden önce:** yeni adreslere çevrilen sepet, sipariş ve ürün testlerinden 28'i beklendiği gibi başarısız.

**`go test -race ./...`, sonra:** 62 testin 62'si geçti. Eski sepet numarasını deneyen testler ve V5 veritabanını yükseltme testi artık gerekmediği için çıktı. `gofmt`, `go vet`, build temiz. Aynı anda gelen istekleri deneyen testler 10 kez tekrarlandı, hepsi geçti; kayıt testi tekrarlanabilsin diye her seferinde yeni ad kullanır.

**curl** (20:38, geçici bir Compose projesi):

| Deneme | Sonuç |
|---|---|
| V6 sunucusunun oluşturduğu veritabanıyla açma | Sunucu açılmadı, `docker compose down -v` gerektiğini yazdı; tablolar değişmedi |
| Sıfırlanınca tablolar | `cart_items`, `order_items`, `orders`, `products`, `users` |
| `GET /api/cart`, `POST /api/orders`, tokensız | `401` |
| `GET /api/carts/1` | `404` |
| `ayse` 2 Kupa, `veli` 1 Defter ekledi | Herkes yalnızca kendininkini görüyor |
| `veli`, `ayse`'nin sepetindeki Kupa'nın adedini değiştirmeye çalıştı | `404`, `ayse`'nin sepeti aynı |
| `ayse` adedi 3 yaptı, sonra 98 daha ekledi | `200`, `400` |
| `ayse` sipariş verdi, yeniden denedi | `201` (`269,70 TL`), `400`; `veli`'nin sepeti aynı |
| `orders` tablosu | Sipariş 1'in sahibi `ayse` |
| Veritabanı kapalı, sonra açık | `500`, sonra `200` |

## 2026-12-19 · Görev 19 · Siparişi yalnızca sahibi ve yönetici görür

**`go test`, kod değişmeden önce:** yeni test beklendiği gibi başarısız (`other customer: 200, want 404`; `without a token: status = 200, want 401`).

**`go test -race ./...`, sonra:** 63 testin 63'ü geçti. `gofmt`, `go vet`, build temiz.

**curl** (geçici bir Compose projesi; sipariş 1'in sahibi `ayse`):

| İstek | Sonuç |
|---|---|
| `GET /api/orders/1`, `ayse` ve yönetici | `200`, aynı sipariş |
| `GET /api/orders/1`, `veli` | `404`, `order not found` |
| `GET /api/orders/999999`, `veli` | `404`, aynı metin |
| `GET /api/orders/1`, tokensız | `401` |
| `GET /api/orders/abc`, `DELETE /api/orders/1` | `400`, `405` |

## 2026-12-19 · Görev 20 · Belgeler

Kod değişmedi, bu yüzden `go test` yeniden çalıştırılmadı. `README.md` adımları, `development`'ın GitHub'dan alınmış temiz kopyasında, `.env` olmadan ve varsayılan portlarla denendi (ayrı bir Compose proje adıyla).

| Deneme | Sonuç |
|---|---|
| V6'nın oluşturduğu veritabanıyla `docker compose up --build` | Sunucu açılmadı, `this database is from before V7` yazdı |
| README'deki çözüm: `docker compose down -v`, sonra `up --build` | Açıldı, üç örnek ürün geldi |
| README'deki terminal komutları: yönetici girişi, ürün ekleme | `201`, Kalem `15,00 TL` |
| `api.http`'deki 27 istek, dosyadaki sırayla | 27'si de başlığında yazan kodu döndü |
| `JWT_SECRET` boşken sunucuyu yeniden başlatma | Eski token `401` |

## 2026-12-19 · V7 son kontrol

**`go test -race ./...`:** 63 testin 63'ü geçti, atlanan yok. `gofmt`, `go vet`, build temiz.

**Derlenmiş sunucu** (`-race` ile) ve geçici PostgreSQL 17, 21:06:

| Madde | Nasıl bakıldı | Sonuç |
|---|---|---|
| `SPEC.md`'deki iki tablonun her satırı | Testlerle satır satır karşılaştırma; `500` elle | Hepsinin karşılığı var |
| Müşteri başkasının sepetine ve siparişine ulaşamaz | İkisinin sepetinde de Kupa varken `veli` adedi değiştirdi, ürünü çıkardı, `ayse`'nin siparişini istedi | `ayse`'nin sepeti aynı; sipariş `404`, yöneticiye `200` |
| Parola saklanmaz | `users` tablosunda arama; iki müşteri aynı parolayla | Parola yok, özetler farklı |
| `.env` olmadan açılır, yönetici ürün ekler | Görev 20'deki temiz kopya; o günden beri kod değişmedi | Çalışıyor |
| Belgeler yeni akışı anlatır | Görev 20'deki README ve `api.http` denemesi | Çalışıyor |

| Deneme | Sonuç |
|---|---|
| Veritabanı kapalı | `/health` `200`, diğerleri `500`; ikinci sunucu hatayla çıktı |
| Veritabanı yeniden açık | Sunucuyu yeniden başlatmadan çalıştı, sepet duruyor |
| Sunucuyu yeniden başlatma, aynı `JWT_SECRET` | Token, sepet ve sipariş duruyor |
| Kısa `JWT_SECRET` | Sunucu açılmadı, nedenini yazdı |
| Sunucu log'u | Parola, özet ve token yok; data race yok |

## 2026-12-20 · Görev 21: Keycloak Docker ile açılır

Go kodu değişmedi. `go test ./...`, `gofmt`, `go vet`, build temiz. Denemeler geçici Compose projelerinde, gerçek Keycloak 26.8.1 ile yapıldı:

| Deneme | Sonuç |
|---|---|
| İlk açılış, yönetici ayarı olmadan | Yaklaşık 25 saniyede açıldı, `vibe-shop` alanı yüklendi; `admin` / `admin1234` hem token aldı hem panele girdi |
| Yönetici token'ı | `RS256`, veren `http://localhost:18081/realms/vibe-shop`, hedefte `vibe-shop-api`, `sub` var, `admin` rolü var, 3600 saniye |
| Müşteri token'ı | Aynı alanlar, `admin` rolü yok |
| Kayıt formu | Yalnızca kullanıcı adı, parola, parola tekrarı |
| Kayıt: `ayse`, `Mehmet`, 30 karakter ad ve 72 karakter parola | Hesap açıldı, hemen token alındı |
| Kayıt: 2 ve 31 karakter, `ayşe`, `a b c`, 7 ve 73 karakter parola, alınmış ad | Hepsi reddedildi, nedeni formda yazdı |
| Yanlış parolayla token | `400`, `Invalid user credentials` |
| `docker compose down`, sonra `up` | Hesaplar duruyor |
| Keycloak açılırken API | Beklemeden açıldı, `/api/products` `200` |
| Başka container'dan `http://keycloak:8080` anahtar listesi | Geldi: biri imza, biri şifreleme için |
| `ADMIN_PASSWORD` içinde `"` ya da `\`; `${X}` | Keycloak açılmadı. `.env.example`'a not düşüldü |
| `ADMIN_PASSWORD` `!#%&()*+,-./:;<=>?@[]^_{}~`, ters tırnak, boşluk ve `ş` ile | Çalıştı; önceki hatalı parolayı düzeltmek yetti, sıfırlamak gerekmedi |
| Log | Token ve parola yok |
| Bellek | Keycloak yaklaşık 600 MB |

## 2026-12-20 · Görev 22: token doğrulama

Önce testler: 7 yeni testin 7'si boş kodla başarısız oldu. Kodla `go test -race ./...` geçti, Keycloak testleri 3 kez tekrarlandı. `gofmt`, `go vet`, build temiz. Kod henüz hiçbir adrese bağlı değil.

Aynı kod gerçek Keycloak 26.8.1 ile, geçici bir deneme dosyasıyla:

| Deneme | Sonuç |
|---|---|
| Keycloak kapalı, anahtar hiç indirilmemiş | "Henüz kontrol edilemiyor" hatası; nedeni log'da, token yok |
| Keycloak açıldı, 10 saniye sonra | Yeniden başlatmadan düzeldi; kapanmadan önceki token da geçti, `sub` ve `admin` rolü okundu |
| Keycloak panelinin (`master`) token'ı | Reddedildi |
| Keycloak'a yeni imza anahtarı eklendi | Yeni token kabul edildi |
| Keycloak yeniden kapandı | Eldeki token geçti |

## 2026-12-20 · Görev 23: Keycloak eski girişin yerine geçer

Önce testler: eski kodla 40 test başarısız oldu. Yeni kodla 64 testin 64'ü geçti (`-race`), eşzamanlılık testleri 10 kez tekrarlandı. `gofmt`, `go vet`, build temiz.

Geçici Compose projesi, gerçek Keycloak 26.8.1:

| Deneme | Sonuç |
|---|---|
| V7'nin oluşturduğu veritabanı | Sunucu açılmadı, `this database is from before V8` yazdı |
| Yalnızca mağaza volume'unu silmek | Açıldı; Keycloak'ta önceden açılan hesap duruyor |
| Ürün ekleme: token'sız, müşteri, yönetici, Keycloak panelinin token'ı | `401`, `403`, `201`, `401` |
| `/api/register`, `/api/login` | `404` |
| `ayse` sipariş verdi; `veli`'nin sepeti | `201`; değişmedi |
| Siparişi görme: `ayse`, `veli`, yönetici, token'sız | `200`, `404`, `200`, `401` |
| Keycloak kapalı | Sepet `200`, ürünler `200` |
| Keycloak kapalıyken API yeniden başladı | Sepet `503`, ürünler ve `/health` `200`; nedeni log'da |
| Keycloak yeniden açıldı | 10 saniyede kendiliğinden düzeldi |
| Veritabanı kapalı, sonra açık | Sepet `500`, `/health` `200`; açılınca `200` |
| `users` tablosu | Yalnızca `id` ve `keycloak_id` |
| `api.http`'deki 26 istek, dosyadaki sırayla | 26'sı da başlığında yazan kodu döndü |
| API Docker dışında, `KEYCLOAK_KEYS_URL` olmadan | Token'ı kabul etti |
| Log | Token ve parola yok |

## 2026-12-20 · Görev 24: belgeler

GitHub'dan alınmış temiz kopya ve yeni README, ayrı Compose proje adıyla, gerçek Keycloak 26.8.1:

| Deneme | Sonuç |
|---|---|
| `.env` olmadan `docker compose up --build` | Ürünler hemen geldi, Keycloak 24 saniyede hazır oldu |
| README'deki terminal komutları: token alma, ürün ekleme | `201`, Kalem `15,00 TL` |
| Tarayıcıda "Register" ile hesap açma | Yalnızca ad ve parola istedi, hesap sayfası açıldı |
| Tarayıcıda panelden `zeynep`'e `admin` rolü verme, README'deki düğmelerle | Önce `403`, yeni token'la `201` |
| `api.http`'deki 26 istek | 26'sı da başlığında yazan kodu döndü |
| `.env`'de `API_PORT=8090`, `KEYCLOAK_PORT=8091` | Giriş ve ürün ekleme çalıştı |
| `go run .` yerine derlenmiş API, Keycloak 8081'de; sonra 8091'de `KEYCLOAK_ISSUER` ile | İkisinde de `201` |
| Belgelerde `JWT_SECRET`, `/api/login`, 24 saat, parola özeti araması | Kalmadı |

## 2026-12-20 · V8 son kontrol

**`go test -race ./...`:** 64 testin 64'ü geçti, atlanan yok. `gofmt`, `go vet`, build temiz.

GitHub'dan temiz kopya, `.env` yok, boş veritabanı, gerçek Keycloak 26.8.1; API `-race` ile derlenmiş:

| Madde | Sonuç |
|---|---|
| Ürün ekleme, değiştirme, silme | Token'sız üçü `401`, müşteri üçü `403`, yönetici `201`, `200`, `204`; okuma token'sız `200` |
| Kötü token'lar | 17 örnek testte `401`. Gerçek token'a elle `admin` rolü eklemek ve yenileme token'ını kullanmak da `401` |
| Anahtar yokken | `503`; Keycloak gelince aynı sunucu düzeldi. Anahtar değişimi testte ve Görev 22'de gerçek Keycloak ile |
| Bir kişinin aynı anda 20 ilk isteği | 20'si `200`, tek kullanıcı satırı, adet 20 |
| Kayıt sayfası, token, sipariş | İki müşteri açıldı; sipariş `201`, ikincisi `400`; siparişi sahibi ve yönetici gördü, diğer müşteri `404` |
| Keycloak ve API yeniden başladı | Hesaplar, eski token, eski sipariş duruyor |
| Belgeler | Görev 24'teki deneme; o günden beri kod değişmedi |
| Veritabanı kapalı, sonra açık | `500`, `/health` `200`; açılınca düzeldi |
| Log | Parola ve token yok, data race yok |

## 2026-12-22 · Görev 25: ürünün stoku

**Önce başarısız test:** yeni testler derlenmedi (`Stock` alanı yoktu). Kod yazılınca bir test daha yakaladı: stoku 0 olan ürün 100 diye kaydediliyordu, çünkü GORM sıfır değeri `INSERT`'e koymuyor. Ekleme düz SQL'e çevrildi.

**`go test -race ./...`:** 65 testin 65'i geçti. `gofmt`, `go vet`, build temiz.

Gerçek Keycloak ile, V8 sunucusunun oluşturduğu veritabanında, API `-race` ile:

| Deneme | Sonuç |
|---|---|
| V8 veritabanıyla V9 sunucusu açılır | Açıldı; eski üç ürün 100 stokla, listede `"in_stock": true`, adet yok |
| Yönetici stok 40 ve 0 ile ürün ekler | `201`, yanıtta `"stock": 40` / `"in_stock": false, "stock": 0` |
| Stoksuz ve 1.000.001 stokla | İkisi de `400`, `stock must be between 0 and 1000000` |
| Müşteri ürün ekler | `403` |
| Yönetici stoku 7 yapar | `200`, `"stock": 7`; veritabanında 7 |
| Token'sız liste | Hiçbir üründe adet yok, Silgi `"in_stock": false` |
| Log | Token, parola, data race yok |

## 2026-12-22 · Görev 26: yönetici adedi okurken görür

**Önce başarısız test:** iki yeni test ve `TestWithoutKeycloakKeys`'e eklenen iki satır kodsuz başarısız oldu: yönetici adedi görmedi, bozuk token `200` aldı, anahtar yokken `200` döndü. Testin kendisinde de bir hata vardı (yardımcı, karşılaştırılan listeyi yerinde değiştiriyordu), düzeltildi.

**`go test -race ./...`:** 67 testin 67'i geçti. `gofmt`, `go vet`, build temiz.

Gerçek Keycloak ile, Görev 25'in veritabanında, API `-race` ile:

| Deneme | Sonuç |
|---|---|
| Keycloak kapalı, API anahtarları hiç indirmemiş | Yönetici token'ıyla liste `503`, token'sız `200` |
| Keycloak açılınca, aynı sunucu | Yönetici listesi `200`, adetler 100, 7, 100, 40, 0 |
| Yönetici, stoku 0 olan ürünün detayı | `"in_stock": false, "stock": 0` |
| Müşteri, liste ve detay | Hiçbir üründe adet yok |
| Bozuk token'la liste; bozuk token ve bozuk numarayla detay | İkisi de `401` |
| Log | Token, parola, data race yok |

## 2026-12-22 · Görev 27: sepete stoktan fazlası eklenmez

**Önce başarısız test:** üç yeni testten ikisi kodsuz başarısız oldu: stoku 2 olan üründen 3 eklenebildi, stoku 0 olana ekleme geçti, aynı anda 20 eklemenin 20'si de `200` aldı. Sıralama testi kodsuz da geçiyordu, kod sonrasında da geçti.

**`go test -race ./...`:** 70 testin 70'i geçti; stok ve eşzamanlılık testleri art arda 5 kez geçti. `gofmt`, `go vet`, build temiz.

Gerçek Keycloak ile, boş veritabanında, API `-race` ile:

| Deneme | Sonuç |
|---|---|
| Stoku 2 olan Kalem'den 2 ekle, sonra 1 daha; adeti 3 yap | `200`, sonra `409` ve `409`, `not enough stock: Kalem`, mesajda adet yok |
| Başka müşteri aynı üründen 2 ekler | `200`, sepet stok ayırmıyor |
| Yönetici stoku 0 yapar | Sepet 2 adetle duruyor; adeti 1 yapmak `409`, ürünü çıkarmak `200` |
| Stoku 0 olan üründen 101 adet | `400`, adet kuralı stoktan önce |
| `api.http`'deki 31 istek sırayla | 31'i de başlığındaki kodu döndü (yeni: stoku biten Defter `409`) |
| Log | Token, parola, data race yok |

## 2026-12-22 · Görev 28: sipariş stoku düşer

**Önce başarısız test:** dört yeni testin dördü de kodsuz başarısız oldu: stok düşmedi, stok yetmezken sipariş verildi, son adede aynı anda 20 siparişin 20'si geçti.

**`go test -race ./...`:** 74 testin 74'i geçti. Stok ve eşzamanlılık testleri, ürün silmeyle aynı anda sipariş testi dahil, art arda 10 kez geçti; deadlock yok. `gofmt`, `go vet`, build temiz.

Gerçek Keycloak ile, boş veritabanında, API `-race` ile:

| Deneme | Sonuç |
|---|---|
| İki müşteri son Kalem'i sepete koyar, ikisi de sipariş verir | Ayşe `201`, Veli `409` `not enough stock: Kalem`; Veli'nin sepeti duruyor; stok 0 |
| Sepette 2 Kupa ve 3 Defter, yönetici Defter'i 2'ye indirir | Sipariş `409`; Kupa 100, Defter 2, hiçbir şey değişmedi |
| Defter adedi 2 yapılınca | `201`, 269,80 TL; Kupa 98, Defter 0 |
| 10 müşteri aynı iki ürünü, yarısı ters sırayla sepete koyup aynı anda sipariş verir | 10'u da `201`, iki ürünün stoku 0 |
| Log | Token, parola, data race, veritabanı hatası yok |

Deneme betiği bir kez çöktü: 2 harfli deneme kullanıcı adı Keycloak'ın kuralına takıldı. API'yle ilgisi yok, adlar düzeltilip o bölüm yeniden çalıştırıldı.

## 2026-12-22 · Görev 29: belgeler

Kod değişmedi. GitHub'dan alınmış temiz kopya (`6b5ce3b`) ve yeni README, Docker'daki API, `.env` yok, gerçek Keycloak:

| Deneme | Sonuç |
|---|---|
| `docker compose up --build`, token'sız liste | 25 saniyede hazır; üç ürün `"in_stock": true`, adet yok |
| README'deki terminal komutları, stoklu ürün | `201`, yanıtta `"stock": 40` |
| Stoksuz ürün | `400`, README'nin sorun tablosundaki mesaj |
| `api.http`'deki 31 istek sırayla | 31'i de başlığındaki kodu döndü |
| API log'u | Token ve parola yok |

## 2026-12-22 · V9 son kontrol

**`go test -race ./...`:** 74 testin 74'ü geçti, atlanan yok. `gofmt`, `go vet`, build temiz. Listedeki her madde için yazılan 15 test tek tek geçti. Stok ve eşzamanlılık testleri Görev 28'de art arda 10 kez geçmişti.

Temiz kopya, Docker'daki API, gerçek Keycloak:

| Madde | Sonuç |
|---|---|
| Yönetici 1 stokla ürün ekler, iki müşteri sepete koyar | İkisi de `200`, sepet stok ayırmıyor |
| Biri sipariş verir, sonra diğeri | `201`, sonra `409` `not enough stock: Cetvel` |
| Yönetici ve müşteri ürüne bakar | Yönetici `"stock": 0`, müşteri yalnızca `"in_stock": false` |
| Belgeler | Görev 29'daki deneme: README komutları ve `api.http`'deki 31 istek |
| Log | Token, parola, data race yok |

## 2026-12-23 · Görev 30: `GET /api/orders`

**`go test -race ./...`:** 77 testin 77'si geçti, atlanan yok. `gofmt`, `go vet`, build temiz. Üç yeni test kod yazılmadan önce başarısızdı.

Gerçek Keycloak ile, ayrı Compose projesinde, boş veritabanında:

| Deneme | Sonuç |
|---|---|
| Ayşe iki, Veli bir sipariş verir | Her biri yalnızca kendininkini görür; Ayşe'nin yeni siparişi üstte |
| Siparişteki Defter silinir | Eski sipariş aynı ad ve fiyatla listede kalır |
| Hiç siparişi olmayan müşteri ve yönetici | `200`, `[]` |
| Token'sız istek | `401` |
| `DELETE /api/orders` | `405` |
| Log | Token ve parola yok |

## 2026-12-23 · Görev 31: arayüz iskeleti ve ürün listesi

**Vitest:** 8 testin 8'i geçti; kod yazılmadan önce başarısızdı. Lint ve `npm run build` temiz.

`npm run dev`, gerçek API ve PostgreSQL ile, Chromium'da:

| Deneme | Sonuç |
|---|---|
| Ana sayfa, tasarım 1 ile yan yana | Yerleşim, renkler, rozetler ve butonlar uyuyor; `₺` yerine `TL`, arama kutusu yok |
| Stoku 0 olan Defter | `Tükendi`, pasif `Stokta yok` |
| Fotoğrafı olmayan ürün, 80 karakterlik ad, 1.000.000,00 TL | Yer tutucu görünür, kart bozulmaz |
| API kapalı | `Bir şeyler ters gitti, tekrar dene` |
| `/yok` | `Sayfa bulunamadı` |
| Tarayıcı konsolu | Hata ve uyarı yok |

`Sepete ekle` bu görevde yalnızca görünür, Görev 34'te çalışır.

## 2026-12-23 · Görev 32: arayüz Docker'da

Ayrı Compose projesi, varsayılan olmayan portlar (`WEB_PORT=53000`, `KEYCLOAK_PORT=58081`):

| Deneme | Sonuç |
|---|---|
| `/`, alt adresi doğrudan açma ve yenileme | Site açılır, `404` yok |
| `/api/products/2`, `/api/products/abc`, token'sız ve bozuk token'la `/api/cart` | API'nin kendi yanıtı: `200`, `400`, `401`, `401` |
| `/config.json` | Keycloak adresi `KEYCLOAK_PORT`'a göre |
| API kapalı | Önce 60 saniye bekliyordu, bağlanma sınırı 3 saniyeye indirildi; site açık kalır |
| API yeni bir ağ adresiyle yeniden kurulur | `web` yeniden başlatılmadan düzelir |
| Dosyalar | Adı içeriğe göre değişenler önbellekte kalır, `index.html` her seferinde sorulur |

## 2026-12-23 · Görev 33: Keycloak ile giriş

**Vitest:** 23 testin 23'ü geçti; yeni 15 test kod yazılmadan önce başarısızdı. Lint ve build temiz. Dönüş adresi testine `/.//site` eklenince bir açık çıktı ve kapatıldı.

Gerçek Keycloak, ayrı Compose projesi, varsayılan olmayan portlar. İlk beş satır hem Chromium'da hem Firefox'ta denendi:

| Deneme | Sonuç |
|---|---|
| Girişsiz `/siparisler` → `Hesap oluştur` | Kayıttan sonra `/siparisler`'e döner, menüde kullanıcı adı |
| Sayfayı yenileme, yeni sekme | Giriş korunur, sayfa Keycloak'a gidip gelmez |
| `localStorage`, `sessionStorage`, sayfanın okuyabildiği çerezler | Boş |
| `Çıkış yap` | Ana sayfa; sonraki girişte parola yeniden sorulur |
| Girişsiz `/sepet` → `Giriş yap` | `/sepet`'e döner |
| Token ile `/api/cart`, `/api/orders` | `200`; `aud` içinde `vibe-shop-api`, süre 1 saat |
| `vibe-shop-web` ile parolayla token isteme | `unauthorized_client` |
| Başka siteye ya da başka porta dönüş, PKCE'siz istek | Reddedilir |
| Keycloak kapalı | Ürünler hemen görünür; `/sepet` yaklaşık 10 saniye sonra `Giriş şu an yapılamıyor` |
| Tüm container log'ları | Token, giriş kodu ve parola yok |

Tarayıcı konsolunda `keycloak-js`'in gizli çerçevesi için bir uyarı kalır (`allow-scripts and allow-same-origin`); kütüphaneden gelir. Sepet ve sipariş sayfaları şimdilik `Bu sayfa hazırlanıyor.` yazar.

## 2026-12-23 · Görev 33a: bağlantı sınırı, zaman aşımı, gzip

**Go:** 78 testin 78'i `-race` ile geçti. Yeni `TestManyRequestsAtTheSameTime` düzeltmeden önce başarısızdı (300 istekten 3'ü). `gofmt`, `go vet`, build temiz.

Ayrı Compose projesi, 6 saniyelik yük, `GET /api/products`:

| Deneme | Önce | Sonra |
|---|---|---|
| 50 eşzamanlı | 2.016 istek/sn, p99 112 ms | 13.320 istek/sn, p99 11 ms |
| 300 eşzamanlı | 1.975 istek/sn, 135 tane `500` | 14.055 istek/sn, hata yok |
| Yük altında veritabanı bağlantısı | Sınırsız, 100'ü aşınca hata | 25 |
| Yarım bırakılan ya da hiç gönderilmeyen istek | Zaman aşımı yok | 5 saniyede kapanır |
| JavaScript / CSS | 343 KB / 27 KB | 129 KB / 7 KB |

## 2026-12-23 · Görev 33b: giriş sitenin adresinde ve sade

**Vitest:** 21 testin 21'i, **Go:** `-race` ile hepsi geçti. Lint, build, `gofmt`, `go vet` temiz.

Ayrı Compose projesi, Chromium ve Firefox:

| Deneme | Sonuç |
|---|---|
| Girişsiz `/siparisler` → Register | Doğrudan Keycloak sayfası, kayıttan sonra `/siparisler`; tarayıcı yalnızca sitenin adresine istek atar |
| Yenileme, geri tuşu, yanlış parola, çıkış ve yeniden giriş | Giriş korunur; geri tuşu ana sayfaya; reddedilir; çalışır |
| `/auth/admin` siteden | `404`; `8081/auth/admin` açılır |
| `vibe-shop-cli` token'ı | API kabul eder |
| Keycloak kapalı, `/sepet` | 3,4 saniyede mesaj (önce 10) |
| Log'lar | İlk denemede çıkış adresindeki kimlik token'ı nginx log'una yazılıyordu. Çıkış POST'a çevrildi, `/auth` log dışı bırakıldı; şimdi token, kod, parola yok |

Yarım bırakılan bir girişten `localStorage`'da `keycloak-js`'in tek kullanımlık giriş kaydı kalır (1 saatte geçersiz olur). İçinde token yoktur.

## 2026-12-23 · Görev 33c: giriş penceresi

**Vitest:** 27 testin 27'si, art arda 3 kez. Lint, tür kontrolü ve build temiz. `Esc` desteği kaldırılınca testi başarısız oluyor.

Ayrı Compose projesi, gerçek Keycloak, Chromium ve Firefox:

| Deneme | Sonuç |
|---|---|
| Ana sayfada `Giriş yap` | Form pencerede açılır, imleç kullanıcı adında; `Esc` ve `X` kapatır |
| Girişsiz `Siparişlerim` → Register | Pencerede kayıt, sonra sayfa yerinde açılır |
| Kısa ad, kısa parola, eşleşmeyen parola, yanlış parola | Hata pencerede yazar, pencere forma göre uzar |
| Yenileme, çıkış, yeniden giriş | Çalışır |
| Log'lar ve tarayıcı deposu | Token ve parola yok |

Pencere, JavaScript'i 343 KB'tan 394 KB'a çıkardı (gzip ile 111 → 129 KB).

## 2026-12-23 · Görev 33d: giriş penceresi siteyle uyumlu

**Vitest:** 27 testin 27'si. Lint ve build temiz. Ayrı Compose projesi, Chromium ve Firefox:

| Deneme | Sonuç |
|---|---|
| Giriş, kayıt ve hata ekranları sitenin üstünde | Inter yazı tipi, aynı kutular, 44 px siyah buton, Türkçe metinler |
| `Şenol`, `kisa`, farklı tekrar | `Yalnızca a-z, 0-9, - ve _ kullanılabilir`, `Parola en az 8 karakter olmalı`, `Parolalar aynı değil` |
| Kayıt, yenileme, `Esc`, çıkış, yanlış parola, giriş | Çalışır; log'larda token ve parola yok |

## 2026-12-23 · Görev 34: ürün detayı ve sepete ekleme

**Vitest:** 47 testin 47'si; yenilerin 19'u kod yazılmadan önce başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, Chromium ve Firefox, yeni müşteri:

| Deneme | Sonuç |
|---|---|
| Girişsiz 2 Tişört ekle, pencerede kayıt ol | Tek istek gider, menüde 2 |
| Sayfayı yenile | Yine 2, yeni istek yok |
| Sepette 2 varken 99 ekle | `Bir üründen sepette en fazla 100 adet olabilir` |
| Stoku 3 olan Kupa'yı listeden 4 kez ekle | İlk 3'ü eklenir, sonra `Stok yetersiz: Kupa` |
| Stoku 0 olan Defter | `Tükendi`, pasif `Stokta yok`, adet seçici yok |
| `/urunler/999` | `Ürün bulunamadı` |

Giriş penceresini kapatınca eklemeden vazgeçildiği Vitest'te denenir.

## 2026-12-23 · Görev 35: sepet

**Vitest:** 62 testin 62'si; yenilerin 15'i kod yazılmadan önce başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, Chromium ve Firefox, yeni müşteri:

| Deneme | Sonuç |
|---|---|
| Yeni hesapta sepet | `Sepetin boş` |
| `Artır`'a art arda 4 kez bas | Adet 5, tutar 62,50 TL |
| Yönetici stoku 3'e indirir, 5 adetle sipariş ver | `Stok yetersiz`, satır işaretli, sepet aynı |
| Adete 4 yaz, alandan çıkmadan `Siparişi ver`'e bas | Adet reddedilir, sipariş gitmez |
| Adeti 3 yap, diğer ürünü çıkar, `Siparişi ver`'e çift tıkla | Tek sipariş, stok 0, menüde adet yok |

## 2026-12-23 · Görev 36: siparişlerim

**Vitest:** 67 testin 67'si; yenilerin 5'i kod yazılmadan önce başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, Chromium ve Firefox, yeni müşteri:

| Deneme | Sonuç |
|---|---|
| Yeni hesapta `/siparisler` | `Henüz siparişin yok` |
| İki sipariş ver | Her seferinde yenisi açık ve seçili; ikincinin toplamı 289,89 TL |
| Eski siparişe bas, sayfayı yenile | Kalemleri görünür; yenileyince liste yine iki sipariş |

Tarayıcı konsolunda hata, log'larda token ya da parola yok.

## 2026-12-23 · Görev 36a: toparlama

- Go testleri (`-race`) ve 67 arayüz testi, var olanlar değiştirilmeden geçer. İndeks testi koddan önce başarısızdı.
- Siparişleri olan bir deneme veritabanı yeni sürümle açıldı: `idx_orders_user_id` ve `idx_cart_items_product_id` eklendi, sipariş sayısı aynı kaldı.
- Alışveriş akışı Chromium'da yeniden denendi.

## 2026-12-23 · Görev 37: uçtan uca test

`npm run e2e` (gerçek API, veritabanı ve Keycloak; Chromium) art arda 3 kez geçti, her biri 37-40 saniye sürdü.

- Akış: girişsiz 2 Tişört ekle, kayıt ol, sepette bir kez görünsün, sipariş ver, yenile, çıkış yap, `/siparisler` yeniden giriş istesin.
- `localStorage`, `sessionStorage` ve bütün log'larda token yok; log'larda parola yok.
- Bitince `vibe-shop-e2e` container'ı, volume'u ve image'ı kalmadı. Docker volume listesi öncekiyle aynı, açık olan mağaza çalışmaya devam etti.
- İlk deneme başarısızdı: test, kayıt formu gelmeden giriş formunu dolduruyordu. Hata testteydi.

## 2026-12-23 · Görev 38 ve V10 son kontrolü

| Kontrol | Sonuç |
|---|---|
| Go testleri, `-race` | 79 testin 79'u; `gofmt` ve `go vet` temiz |
| Temiz `git clone`, `make check-web` | 67 testin 67'si; lint ve build temiz |
| Temiz `git clone`, `docker compose up --build` | Site açılır, kayıt ve giriş çalışır |
| `api.http` | 33 isteğin 33'ü başlığında yazan kodu verir |
| Uçtan uca test | Görev 37'de art arda 3 kez geçti; sonrasında yalnızca belgeler ve `Makefile` değişti |
| Log'lar | Token ve parola yok |

**Eski Keycloak verisi:** web istemcisi olmayan sürüm (`5fa6e95`) ayrı bir projede açıldı, sepete 2 Kupa eklendi, sonra yeni sürüme geçildi. Giriş sayfası önce `400` verdi; README'deki komuttan sonra eski hesapla giriş yapıldı ve sepet yerindeydi.

## 2026-12-23 · Görev 39: kategori API'si

**Go testleri, `-race`:** hepsi geçti. 7 yeni test, yeni route'lar olmadan başarısız. `gofmt`, `go vet`, build temiz.

Ayrı Compose projesi, curl:

| İstek | Sonuç |
|---|---|
| Boş liste | `200`, `[]` |
| ` Kırtasiye ` ekle | `201`, `{"id":3,"name":"Kırtasiye"}` |
| `KIRTASİYE` ekle | `409`, `a category with this name already exists` |
| Aynı kategorinin adını `KIRTASİYE` yap | `200` |
| Müşteri ekler / token'sız silme | `403` / `401` |
| Sil, yeniden sil | `204`, `404` |
| Veritabanı kapalı | `500`, asıl hata yalnızca log'da |

`api.http`'deki 40 isteğin 40'ı başlığında yazan kodu verdi. Log'larda token ve parola yok.

## 2026-12-23 · Görev 40: ürünün kategorisi

**Go testleri, `-race`:** hepsi geçti; `gofmt`, `go vet`, build temiz. Testler kodla birlikte yazıldı, bu yüzden üç bozuk kopyayla sınandı (silme hatası çevrilmez, `null` yok sayılır, foreign key yoktur): her birinde ilgili testler başarısız oldu.

- V10 sürümünde sipariş ve sepet oluşturuldu, yeni sürüme geçildi: siparişler, sepet ve ürünler aynı, ürünler kategorisiz. Foreign key ve indeks eski tabloya da eklendi.
- `api.http`'deki 45 isteğin 45'i başlığında yazan kodu verdi: kategori verme, yazmadan değiştirme, `null` ile çıkarma, dolu kategoriyi silme `409`, olmayan kategori `404`.
- Log'larda token ve parola yok.

## 2026-12-23 · Görev 41: örnek kategoriler ve eski veri

**Go testleri, `-race`:** hepsi geçti; kod yazılmadan önce 12 test başarısızdı (biri yeni, diğerleri örnek ürünlerin artık kategorili olmasını bekler).

- Boş veritabanı: Giyim, Mutfak ve Kırtasiye, örnek ürünlere bağlı olarak gelir.
- V10'dan geçirilmiş mağaza yeniden açıldı: kategori listesi `[]`, ürünler kategorisiz, örnek eklenmedi.

## 2026-12-23 · Görev 42: ana sayfada kategori düğmeleri

**Vitest:** 73 test geçti, 6'sı yeni; 5'i kod yazılmadan başarısızdı, altıncısı (kategori yoksa düğme yok) var olan davranışı korur. Lint ve build temiz.

Ayrı Compose projesi, Chromium ve Firefox: tıklama ve klavyeyle seçim, yenileme, geri tuşu, ürün sayfasından geri dönüş; boş (`?kategori=4`) ve olmayan (`?kategori=abc`) kategori hepsini gösterir. Sayfa yalnızca `/api/products` ister.

- **Bulunan ve düzeltilen:** seçili olmayan düğmelerin çerçevesi görünmüyordu (taban sınıf rengi eziyordu).
- 19 kategoriyle düğmeler alt satıra geçer, sayfa taşmaz.

## 2026-12-23 · Görev 43: uçtan uca test ve belgeler

`npm run e2e` art arda 3 kez geçti (37-42 saniye). Alışveriş artık `Giyim` düğmesiyle başlar; adres `/?kategori=1` olur ve yalnızca Tişört görünür. Geride konteyner ya da volume kalmadı.

### V11 son kontrol
Temiz kopyada (`git clone`): Go testleri `-race` ile, `gofmt`, `go vet`, build; `npm ci`, 73 Vitest testi, lint, build: hepsi temiz. `api.http`'deki 45 isteğin 45'i beklenen kodu verdi, README'deki kategori komutları çalıştı, log'larda token ve parola yok. V10 verisiyle açılış Görev 40 ve 41'de denendi.

## 2026-12-23 · Görev 44: sayfalı ürün listesi (API)

**Go testleri, `-race`:** hepsi geçti; 4 yeni testin 3'ü kod yazılmadan başarısızdı, dördüncüsü (stok adedini yalnızca yönetici görür) var olan kuralı korur. `gofmt`, `go vet`, build temiz. 0, 1, 12, 13, 24 ve 25 ürünle sayfalar sayılır. **Vitest:** 73 test, lint ve build temiz.

Ayrı Compose projesi, 28 ürün:

| İstek | Sonuç |
|---|---|
| `page` yok / `2` / `3` | 12, 12 ve 4 ürün; en yeni başta, tekrar yok; `total` 28, `page_count` 3 |
| `page=99` | `200`, `items` `[]`, `total` 28 |
| `page=0` | `400` |
| `category_id=1` / `999` | 1 ürün / `404` |
| `GET /api/categories` | `product_count` doğru, boş olanlar `0` |

`api.http`'deki 49 isteğin 49'u beklenen kodu verdi. Site ilk 12 ürünü gösterir; sayfa düğmeleri Görev 46'da. Log'larda token ve parola yok.

## 2026-12-23 · Görev 45: arama (API)

**Go testleri, `-race`:** hepsi geçti; 4 yeni test kod yazılmadan başarısızdı. `gofmt`, `go vet`, build temiz. `api.http`'deki 51 isteğin 51'i beklenen kodu verdi.

Ayrı Compose projesi, 10.003 ürün, her istek 30 kez, HTTP dahil:

| İstek | Ortanca | En uzun |
|---|---|---|
| İlk sayfa | 1,9 ms | 12,0 ms |
| Son sayfa (834) | 2,9 ms | 4,2 ms |
| `q=sapka` (2.000 sonuç) | 15,1 ms | 16,1 ms |
| `q=sapka`, son sayfa (167) | 35,0 ms | 36,6 ms |
| Sonuçsuz arama | 14,1 ms | 15,2 ms |
| Arama ve kategori | 6,8 ms | 7,9 ms |

Plandaki 200 ms sınırının çok altında, indeks eklenmedi. Log'larda token ve parola yok.

## 2026-12-23 · Görev 46: sayfa düğmeleri ve sunucudan süzme (site)

**Vitest:** 96 test geçti. Kategori ve sayfa testleri kod yazılmadan önce çalıştırıldı, 19'u başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, 29 ürün, Chromium ve Firefox: `Sonraki` ve numarayla gezme, yenileme, geri ve ileri, kategoriyle birlikte sayfa, ürün sayfasından geri dönüş. Sayfa değişince listenin başına çıkılır. `sayfa=99` son sayfayı (adres `sayfa=3` olur), `sayfa=abc` ilkini, boş ve olmayan kategori hepsini gösterir. `GET /api/categories` `500` verirken ürünler ve sayfalar çalışır, yalnızca kategori düğmeleri çıkmaz.

## 2026-12-23 · Görev 47: arama kutusu (site)

**Vitest:** 105 test geçti, 9'u yeni ve kod yazılmadan başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, 29 ürün, Chromium ve Firefox:

- `TİŞÖRT` hızlı yazıldı: tek istek, Tişört bulundu, odak kutuda kaldı.
- Sayfa, kategori, yenileme ve geri tuşu aramayı korudu; kutu adresle birlikte değişti.
- `Kırtasiye` içinde `silgi`: `"silgi" için ürün bulunamadı`; `Tümü`'ne basınca 5 ürün.
- 900 ms geciktirilen eski yanıt (`ka`), yeni sonucun (`kalem 1`) yerine geçmedi.
- `%<b>"&#yok` olduğu gibi arandı ve gösterildi. Konsolda hata yok.

## 2026-12-23 · Görev 48: uçtan uca test ve belgeler

`npm run e2e` art arda 3 kez geçti (38-41 saniye). Alışveriş artık `Giyim`'i seçer, `Tümü`'ne döner ve Tişört'ü `tisort` yazarak bulur. Geride konteyner ya da volume kalmadı.

### V12 son kontrol
Temiz kopyada (`git clone`): Go testleri `-race` ile, `gofmt`, `go vet`, build; `npm ci`, 105 Vitest testi, lint, build: hepsi temiz. V11 sürümünde sipariş ve sepet oluşturulup yeni sürüme geçildi: veriler aynı, eski Tişört `TISORT` ile bulundu. `api.http`'deki 51 isteğin 51'i beklenen kodu verdi, README'deki arama komutları çalıştı, log'larda token ve parola yok.

## 2026-12-23 · Görev 49: sepette teslimat formu (site)

**Vitest:** 129 test geçti, 24'ü yeni. Form gerektiren 12 sepet testi ve `delivery.test.ts` kod yazılmadan önce çalıştırıldı, başarısızdı. Lint ve build temiz. `npm run e2e` geçti (42 saniye); alışveriş artık formu doldurur.

Ayrı Compose projesi, Chromium ve Firefox:

- Boş formda `Siparişi ver`: beş alanın beşinde hata, odak ilk alanda, istek yok. Yanlış telefonda odak telefonda. Düzeltilen alanın hatası hemen kalkar.
- Adet değiştirip hemen `Siparişi ver`: sipariş gitmedi, yeni adet göründü.
- Stok hatasından (`409`, yanıt taklit edildi) sonra yazılanlar durdu, ardından sipariş verildi.
- Gönderilen telefon boşluksuz (`05550000000`). Tarayıcıda ve log'larda teslimat bilgisi yok.
- Son siparişten dolma, API yanıtına `delivery` eklenerek denendi; gerçeği Görev 50'de.

Görünüm `9.jpeg` ile karşılaştırıldı. Adet alanında görselden farklı olarak sitenin `-` ve `+` düğmeleri durur.

## 2026-12-23 · Görev 50: teslimat bilgisi (API)

**Go testleri, `-race`:** hepsi geçti; 4 yeni test ve gövdesi değişen sipariş testi kod yazılmadan başarısızdı. `gofmt`, `go vet`, build temiz. `npm run e2e` geçti.

Testlerde: her alan eksik, boş, sınırda ve sınırı aşmış; hatalı istekte sepet ve stok aynı; veritabanı hatasında bile log'da teslimat bilgisi yok; V12 tablolarındaki sipariş `"delivery": null` ile açılıyor.

Ayrı Compose projesi, gerçek Keycloak:

| İstek | Yanıt |
|---|---|
| Gövdesiz sipariş; eksik ya da sınırı aşan alan | `400`, mesajda alanın adı |
| 100, 50, 50 ve 300 karakterlik alanlar | `201` |
| Başka müşterinin siparişi | `404` |

Sitede (Chromium ve Firefox) ikinci siparişte form ilk siparişin bilgileriyle doldu. Log'larda ad, telefon, adres ve token yok.

## 2026-12-23 · Görev 51: sipariş durumu (API)

**Go testleri, `-race`:** hepsi geçti; 3 yeni test ve değişen V12 açılış testi kod yazılmadan başarısızdı. `gofmt`, `go vet`, build temiz. `npm run e2e` geçti.

Testlerde üç durum arasındaki dokuz geçiş, kargo adımı atlanmışken de denendi. V12 tablolarındaki sipariş `received` ile açıldı ve kargoya verilebildi.

Ayrı Compose projesi, gerçek Keycloak, sırayla:

| Yazılan | Kargo tarihi | Teslim tarihi |
|---|---|---|
| `shipped` | konur | boş |
| yeniden `shipped` | aynı kalır | boş |
| `delivered` | aynı kalır | konur |
| `shipped` | aynı kalır | silinir |
| `received` | silinir | boş |
| `delivered` (atlayarak) | boş | konur |

`paid` `400`, müşteri `403`, token'sız `401`, olmayan sipariş `404`. Müşteri kendi siparişinde son durumu gördü. Log'larda teslimat bilgisi ve token yok.

## 2026-12-23 · Görev 52: yönetici sipariş listesi (API)

**Go testleri, `-race`:** hepsi geçti; 4 yeni test kod yazılmadan başarısızdı. `gofmt`, `go vet`, build temiz. `npm run e2e` geçti.

- Yeni test veritabanları PostgreSQL'in 100 bağlantı sınırını doldurdu ve `TestManyRequestsAtTheSameTime` başarısız oldu: testler veritabanını yeniden açınca eski bağlantılar açık kalıyordu. `store.Open` artık öncekini kapatır.
- `users` tablosunun sütunlarını denetleyen test, `username` ile güncellendi.

`vibe-shop-cli` token'ında kullanıcı adı ve yönetici rolü var, Keycloak ayarı değişmedi.

10.000 siparişten fazlası, her biri 3 kalemli, her istek 30 kez, HTTP dahil:

| İstek | Ortanca | En uzun |
|---|---|---|
| İlk sayfa | 3,5 ms | 6,5 ms |
| Son sayfa (834) | 4,6 ms | 7,8 ms |
| `status=shipped` | 3,3 ms | 5,7 ms |
| `status=shipped`, son sayfa (9) | 4,4 ms | 6,1 ms |

İndeks eklenmedi.

### V13 ara kontrol (API)
V12 sürümünde iki sipariş ve dolu bir sepet oluşturuldu, aynı veri yeni sürümle açıldı: siparişler, sepet ve ürünler aynı; siparişler `received` ve teslimatsız. Müşterinin adı ilk isteğine kadar `null`, sonra `ayse`. `api.http`'deki 62 isteğin 62'si beklenen kodu verdi. Log'larda teslimat bilgisi, parola ve token yok.

## 2026-12-23 · Görev 53: Siparişlerim'de durum ve teslimat (site)

**Vitest:** 135 test geçti; 6 yeni test kod yazılmadan başarısızdı. Lint ve build temiz. `npm run e2e` geçti.

Ayrı Compose projesi, gerçek API, Chromium ve Firefox: üç durum, kargo adımı atlanmış sipariş (adım dolu, tarihsiz) ve teslimat bilgisi olmayan sipariş (bölüm yok) doğru göründü. Ekran okuyucu her adımda `tamamlandı`, `şu anki durum` ya da `bekliyor` duyar. Konsolda hata yok.

Görünüm `7.jpeg` ile karşılaştırıldı. İki bilerek bırakılan fark: etiket ile ürün adedi arasında boşluk var; ilçe ve il, `8.jpeg`'deki gibi adresin altında ayrı satırda.

## 2026-12-23 · Görev 54: yönetim sayfası, siparişleri görme (site)

**Vitest:** 152 test geçti; 17 yeni test kod yazılmadan başarısızdı. Lint ve build temiz.

`vibe-shop-web` token'ında `admin` rolü var, Keycloak ayarı değişmedi.

Ayrı Compose projesi, 13 sipariş, Chromium ve Firefox: müşteri bağlantıyı görmedi, adreste bulunamadı sayfasını gördü. Yönetici siparişleri açtı, süzdü, gezdi, yeniledi, geri döndü. `sayfa=99` son sayfaya gitti, `durum=abc` hepsini gösterdi. Adı bilinmeyen eski müşteri `Müşteri 2`, eski sipariş `Teslimat bilgisi yok` diye göründü. 1280 pikselde yana kaydırma yok, konsolda hata yok.

Görünüm `8.jpeg` ile karşılaştırıldı. Sayfa düğmeleri ana sayfadaki gibi tablonun altında ve ortada, son adımda kutu simgesi var.

## 2026-12-23 · Görev 55: yönetim sayfası, durum değiştirme (site)

**Vitest:** 157 test geçti; 5 yeni test kod yazılmadan başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, gerçek API ve Keycloak, Chromium ve Firefox:
- `Kargoya verildi` süzgeci açıkken `Teslim edildi` kaydedildi: sipariş tablodan çıktı, ayrıntısı açık kaldı. Çift tıklama tek `PUT` gönderdi.
- API kapalıyken kaydedilemedi: hata göründü, seçim kaldı. API açılınca aynı düğmeyle kaydedildi.
- `İptal` seçimi geri aldı, seçim klavyeyle de değişti.
- Müşteri yeni durumları kendi sayfasında gördü.
- Log'da ad, telefon, adres ve token yok.

İlk denemede Docker Hub'ın sertifikası doğrulanamadı ve imaj derlenmedi; bağlantı kendiliğinden düzeldi, deneme yeni imajla baştan yapıldı.

## 2026-12-23 · Görev 56 ve V13 son kontrolü

- **Uçtan uca:** art arda 3 kez geçti (42, 37, 36 sn). Müşteri formu doldurup sipariş verdi; yönetici sitede adını, telefonunu ve adresini gördü, kargoya verdi; müşteri yenileyince `Kargoya verildi` gördü. Log'da token, parola, ad, telefon ve adres yok.
- **Go:** bütün testler `-race` ile geçti; `gofmt`, `go vet` ve build temiz.
- **Arayüz:** 157 Vitest testi geçti; lint ve build temiz.
- **Temiz kopya:** README'deki adımla (`docker compose up --build`, `.env` yok, yalnızca portlar farklı) açıldı. `api.http`'deki 62 isteğin hepsi beklenen yanıtı verdi.
- **V12 verisi:** Görev 52'de gerçek V12 verisinin kopyasıyla denendi; API kodu o günden beri değişmedi, yeniden denenmedi. V12 tablolarıyla açılış testi (`TestOpenKeepsOrdersFromV12`) yine geçti.
- Bitti listesinin her satırı bir testle eşleşti (`todo.md`).

## 2026-12-24 · Görev 57: stok süzgeci ve sayılar (API)

**Go testleri, `-race`:** hepsi geçti; 2 yeni test ve değişen yönetici listesi testi kod yazılmadan başarısızdı. `gofmt`, `go vet`, build temiz.

Ayrı Compose projesi, gerçek Keycloak. Önce V13 imajıyla açılıp sipariş, sepet ve durum eklendi, sonra yeni API ile açıldı: ürünler, kategoriler, sepet ve siparişler aynı.

| İstek | Yönetici | Müşteri | Bozuk ya da eksik token |
|---|---|---|---|
| `?stock=out`, `?stock=in&q=tisort` | `200`, `stock_counts` ile | `403` | `401` |
| `?stock=0` | `400` | `403` | `401` |

10.003 ürün, yönetici, her istek 30 kez, HTTP dahil:

| İstek | Ortanca | En uzun |
|---|---|---|
| İlk sayfa | 2,5 ms | 12,9 ms |
| Son sayfa (834) | 3,7 ms | 5,4 ms |
| `stock=in`, son sayfa (667) | 3,8 ms | 4,5 ms |
| `stock=out` ve arama | 15,6 ms | 19,6 ms |

## 2026-12-24 · Görev 58: stok bu arada değiştiyse kaydetmeme (API)

**Go testleri, `-race`:** hepsi geçti; 3 yeni test kod yazılmadan başarısızdı. `gofmt`, `go vet`, build temiz.

Aynı anda 20 sipariş (60 adet) ve 100 kayıt gönderen test, kontrol yokken stoku 1000'den 940'a değil 997'ye indirdi: 57 satış kayboldu. Kontrolle her seferinde 940.

Ayrı Compose projesi, gerçek Keycloak: ürün 100 stokla okundu, müşteri 2 adet aldı, `expected_stock` 100 ile kayıt `409` aldı ve ürün aynı kaldı; 98 ile kaydedildi. Alan olmadan bugünkü gibi çalıştı. Müşteri `403`.

### V14 ara kontrol (API)
Bütün Go testleri `-race` ile geçti, `api.http`'deki 68 isteğin 68'i beklenen kodu verdi.

## 2026-12-24 · Görev 59: Kategoriler sayfası (site)

**Vitest:** 175 test geçti; 18 yeni testin 17'si eski kodda başarısızdı (18'incisi müşterinin sayfayı bulamadığını korur). Lint ve build temiz.

Ayrı Compose projesi, gerçek API ve Keycloak, Chromium ve Firefox:
- Ekleme, ad değiştirme, silme. Çift tıklama tek kategori ekledi. `OYUNCAK` yazımı `Oyuncak` varken reddedildi, imleç kutuya döndü.
- Dolu kategoride pencere nedenini söyledi. Pencere açıkken kategoriye ürün eklenince silinmedi ve yeni sayı yazdı; kategori başka yerden silinince `Bu kategori artık yok` çıktı.
- Klavye: pencere `Vazgeç` seçili açıldı, `Esc` kapattı ve basılan düğmeye döndü.
- Sepetteki teslimat formu aynı göründü, beş alanın hatası yine altında çıktı.

Görünüm `11.jpeg` ve `12.jpeg` ile karşılaştırıldı. Pencerenin arkası, giriş penceresindeki gibi açık ve bulanıktır; tasarımda koyudur.

## 2026-12-24 · Görev 60: Ürünler sayfası, görme (site)

**Vitest:** 191 test geçti; 16 yeni testin 15'i eski kodda başarısızdı (16'ncısı müşterinin sayfayı bulamadığını korur). Lint ve build temiz.

Ayrı Compose projesi, 34 ürün, Chromium ve Firefox: kutularla süzme, arama, sayfalar, yenileme, geri gitme, `sayfa=99` (son sayfa açıldı), bulunamayan arama, kesilen istek ve `Tekrar dene`. 200 harflik ad 1280 pikselde sayfayı yana kaydırmadı. Müşteri `Sayfa bulunamadı` gördü.

`10.jpeg` ile karşılaştırıldı. Sayfa düğmeleri, Siparişler sayfasındaki gibi tablonun altında ve ortadadır; tasarımda tablonun kutusu içindedir. Son sayfaya gitme kodu üç sayfada ortak oldu (`useLastPage`).

## 2026-12-24 · Görev 61: ürün ekleme ve düzenleme (site)

**Vitest:** 232 test geçti; ürünler sayfasının 14 yeni testi eski kodda başarısızdı. Fiyat okuma ayrıca 27 örnekle denendi. Lint ve build temiz.

Testler yazılırken bulunan hata: formda ad sınırı 200 yazılmıştı, API'ninki 100. Düzeltildi.

Ayrı Compose projesi, Chromium ve Firefox:
- Çift tıklama tek ürün ekledi; `1.249,5` 1.249,50 TL oldu.
- **Form açıkken müşteri 3 adet aldı** (10 → 7). `Kaydet` hiçbir şeyi değiştirmedi, uyarı ve yeni stok çıktı, yazılan fiyat kaldı. İkinci `Kaydet` 1.300,00 TL ve 7 stokla kaydetti.
- İstek kesilince yazılanlar kaldı, `Enter` ile yeniden kaydedildi. Kategoriler yüklenemezken stok kaydedildi, kategori aynı kaldı.
- Müşteri ürün sayfasında yeni fiyatı ve `Tükendi` yazısını gördü.

`10.jpeg` ile karşılaştırıldı; `Stok` alanı spec'teki gibi `Fiyat (TL)`'nin altındadır.

## 2026-12-24 · Görev 62: ürün silme (site)

**Vitest:** 237 test geçti; 5 yeni test kod yazılmadan başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, Chromium ve Firefox: 13 ürünün ikinci sayfadaki sonuncusu silindi. Birinci sayfa açıldı, ürünün açık formu kapandı, müşterinin sepetinden çıktı, eski siparişinde kaldı. Başka yerden silinen üründe `Bu ürün artık yok` yazdı. İstek kesilince pencere açık kaldı, ikinci deneme sildi. 1280 pikselde sayfa yana kaymadı.

## 2026-12-24 · Görev 63 ve V14 son kontrol

- **Uçtan uca test** yeni adımlarla art arda 3 kez geçti (41-46 sn). Yönetici kategori ve ürün ekler, müşteri satın alır, formu açık kalan yönetici stok uyarısını görüp stoku değiştirir, sonra ürünü siler; müşterinin siparişi kalır.
- **Temiz kopya:** `npm ci`, lint, build, 237 Vitest testi; `gofmt`, `go vet`, build ve bütün Go testleri `-race` ile geçti.
- **V13'ten yükseltme:** temiz kopya V13 koduyla açıldı, ürün, sepet ve sipariş eklendi, aynı veriyle V14'e geçildi. Ürünler, kategoriler, sepet ve siparişler aynı kaldı.
- **`api.http`:** 68 isteğin 68'i beklenen kodu verdi.
- **Gizlilik:** token'sız isteğin ve gerçek bir müşteri token'ının yanıtlarında (ürünler, tek ürün, arama, sepet, siparişler, kategoriler) stok adedi ve `stock_counts` yok; aynı arama yönetici yanıtında bunları buldu. `stock=in` token'sız `401`, müşteriye `403`. API log'unda token, parola ve teslimat bilgisi yok.

## 2026-12-24 · Görev 64: fotoğraf kaydetme, okuma, silme (API)

**Go testleri, `-race`:** 121 test geçti; 6 yeni test kod yazılmadan başarısızdı. Yanıtı harfi harfine karşılaştıran 5 eski testin beklentisine `photo_url` eklendi. `gofmt`, `go vet`, build temiz. Aynı anda 4 yükleme, 1 fotoğraf silme ve ürün silme 30 kez denendi: sahipsiz fotoğraf ve `500` yok.

Ayrı Compose projesi, gerçek Keycloak, curl ile:

| Dosya | API'ye | Site adresinden |
|---|---|---|
| JPEG, PNG, WebP | `200` | `200` |
| tam 1 MB | `200`, okununca aynı baytlar | `200` |
| 1 MB ve bir bayt | `400` | `413`, nginx'in kendi sınırı |
| adı `.jpg` olan metin, boş dosya | `400` | `400` |

Müşteri `403`, token'sız `401`. `api.http`'deki 76 isteğin 76'sı beklenen kodu verdi.

## 2026-12-24 · Görev 65: sepet, sipariş ve örnek fotoğraflar (API)

**Go testleri, `-race`:** 123 test geçti; 2 yeni test ve beklentisi değişen eskiler kod yazılmadan başarısızdı. `gofmt`, `go vet`, build temiz.

**V14'ten yükseltme** (ayrı Compose projesi): V14 koduyla ürün, sepet ve sipariş eklendi, aynı veriyle yeni koda geçildi. `photo_url` dışında ürünler, kategoriler, sepet ve siparişler bayt bayt aynı. 1, 2 ve 3 numaralı ürünler fotoğraflarını aldı; kaldırılan Kupa fotoğrafı yeniden başlatınca geri gelmedi.

**Hız:** 10.000 ürün, her birinde yaklaşık 20 KB'lık fotoğraf (212 MB), 60 isteğin ortancası, yönetici olarak:

| İstek | V14 | V15 |
|---|---|---|
| ilk sayfa | 3,0 ms | 3,4 ms |
| 800. sayfa | 3,8 ms | 4,7 ms |
| arama | 15,0 ms | 15,4 ms |
| `stock=in` | 3,8 ms | 3,4 ms |

### V15 ara kontrol (API)
Bütün Go testleri `-race` ile geçti, `api.http`'deki 76 isteğin 76'sı beklenen kodu verdi.

## 2026-12-24 · Görev 66: fotoğrafları gösterme (site)

**Vitest:** 238 test geçti; 1 yeni ve beklentisi değişen 5 test kod yazılmadan başarısızdı. Lint ve build temiz.

Ayrı Compose projesi, dik (600x1200) ve yatay (1200x400) fotoğraf, Chromium ve Firefox:
- Kart, ürün sayfası, sepet, sipariş ve yönetim tablosu fotoğrafı gösterdi, taşanı ortadan kırptı. Silinen ürün eski siparişte gri kutuyla göründü.
- Yüklenemeyen fotoğraf (`500`) gri kutu oldu.
- Bir oturumda ana sayfa iki kez, ayrıca dört sayfa daha açıldı; nginx kaydına göre her fotoğraf bir kez indi.
- 1280 pikselde sayfa yana kaymadı. Fiyatı 999.999,99 TL ve stoku 1.000.000 olan üründe tablo kendi kutusu içinde 32 piksel kayar.

## 2026-12-24 · Görev 67: seçme, değiştirme, kaldırma (site)

**Vitest:** 248 test geçti; 10 yeni test kod yazılmadan başarısızdı. Lint ve build temiz. `canvas` Vitest'te olmadığı için küçültme aşağıda gerçek tarayıcıda denendi.

Ayrı Compose projesi, Chromium ve Firefox, ikisinde de aynı sonuç:

| Dosya | Kaydedilen |
|---|---|
| 4608x3456, 3,8 MB, yan çekilmiş ve konum bilgili JPEG | 900x1200 JPEG, dik, 277 KB (Firefox 323 KB), kamera bilgisi yok; küçültme 0,3 saniye |
| saydam PNG, 800x500 | aynı boyda, zemini beyaz |
| sıkışmayan 4000x4000 PNG, 48 MB | 1200x1200, 538 KB (Firefox 887 KB) |
| 40x30 WebP | aynı boyda |
| yarım JPEG, adı `.jpg` olan metin | `Bu dosya açılamadı...`, eski fotoğraf kaldı |

- `Kaydet`'e çift tık tek ürün ve tek fotoğraf ekledi; ondan önce hiçbir şey gitmedi. `İptal` kayıtlı fotoğrafı geri getirdi, aynı dosya ikinci kez seçilebildi.
- Fotoğraf isteği kesilince mesaj çıktı ve seçim kaldı; ikinci `Kaydet` fotoğrafı koydu, ürün tek kaldı.
- Klavyeyle kaldırma ve dosya penceresini açma çalıştı. 1280 pikselde sayfa yana kaymadı.

`13.jpeg` ile karşılaştırıldı; önizleme spec'teki gibi ürün kartının oranındadır. Bir fotoğraf 300 KB sayılırsa 1.000 fotoğraf yaklaşık 300 MB tutar, plandaki tahmin gibi.

### V15 ara kontrol (site)
Bütün Vitest testleri, lint ve build temiz. Yöneticinin yüklediği fotoğraf tabloda ve mağazada göründü.

## 2026-12-24 · Görev 68: uçtan uca test, belgeler, V15 son kontrol

- `npm run e2e` art arda 3 kez geçti, her biri yaklaşık 1 dakika. Yeni adımlar: yönetici fotoğraflı ürün ekler; müşteri aynı fotoğrafı kartta, sepette ve siparişte görür; yönetici değiştirir, müşteri yenileyince başka adresli fotoğrafı görür; yönetici kaldırır, siparişte görsel kalmaz.
- Go: 123 testin hepsi `-race` ile geçti, `gofmt`, `go vet`, build temiz. Arayüz: 248 test geçti, lint ve build temiz.
- README adımları temiz kopyada çalıştı, yeni fotoğraf komutu `200` verdi. `api.http`: 76 istek, hepsi beklenen yanıtı verdi. Log'larda token, parola ve teslimat bilgisi yok.

| V15 son kontrol | Sonuç |
|---|---|
| Uçtan uca test eklemeyi, görmeyi, değiştirmeyi, kaldırmayı dener | geçti, 3 kez |
| 4608x3456 fotoğraf ve saydam PNG, Chromium ve Firefox | geçti (Görev 67) |
| Fotoğraf olmayan `.jpg`, başlığı `image/jpeg` | API `400` verdi |
| V14 verisi sıfırlamadan açılır, üç fotoğraf yerinde, kaldırılan geri gelmez | geçti (Görev 65); geri gelmediği bugün yeniden denendi |
| 10.000 ürün ve fotoğrafla liste V14 hızında | 3,4 ms, V14'te 3,0 ms (Görev 65). Sunucu kodu o günden beri değişmedi |

## 2026-12-24 · Görev 69: müşteri iptali (API)

- Go: 132 testin hepsi `-race` ile geçti, `gofmt`, `go vet`, build temiz. Aynı anda gelen 20 iptalden biri `200`, 19'u `409` aldı ve stok bir kez arttı. 20 siparişin her birinde aynı anda gelen iptal ve kargoya vermeden yalnızca biri geçti.
- V15 koduyla açılmış mağaza (4 sipariş) V16 ile sıfırlamadan açıldı: eski siparişler ve stoklar aynı, iki yeni alan `null`.

| curl, sipariş #1 | Yanıt |
|---|---|
| başka müşteri, yönetici | `404 order not found` |
| token'sız | `401` |
| `changed_mind` ile not | `400` |
| kargodaki ve teslim edilmiş sipariş | `409 order has already been shipped` |
| sahibi, `other` ve notla | `200`, stok 93'ten 94'e çıktı |
| yeniden iptal, kargoya verme | `409 order is cancelled` |

Neden ve not yalnızca yönetici listesinde göründü; müşteri yanıtlarında ve log'da yok.

## 2026-12-24 · Görev 70: yönetici iptali (API)

- Go: 136 testin hepsi `-race` ile geçti, `gofmt`, `go vet`, build temiz. Spec'teki her `400` satırı ayrı denendi, hiçbiri siparişi ya da stoku değiştirmedi. 20 siparişin her birinde müşteri ve yönetici aynı anda iptal etti; biri geçti, stok bir kez arttı.
- curl: teslim edilmiş 3 Kupa'lık sipariş bir kırıkla iptal edildi, stok 94'ten 96'ya çıktı. Müşteri `cancelled_by: admin` gördü, nedeni görmedi. Müşterinin yönetici adresi `403`, ikinci iptal `409`.

### V16 ara kontrol (API)
`api.http`: 86 isteğin 85'i beklenen yanıtı verdi; kalan giriş isteği, deneme hesabının parolası dosyadakinden farklı olduğu için `400` aldı (Görev 73'te 86'sı da geçti). Log'da not yok.

## 2026-12-24 · Görev 71: müşteri iptali (site)

- 265 arayüz testi geçti, lint ve build temiz.
- Chromium ve Firefox, gerçek API ile: iptal yalnızca klavyeyle yapıldı; `Escape` istek göndermedi ve odak düğmeye döndü; çift tık tek istek gönderdi; pencere açıkken kargoya verilen siparişte `Sipariş kargoya verildi, artık iptal edilemez` çıktı ve sipariş yenilendi; mağazanın iptal ettiği siparişte neden sayfada yok.
- Tarayıcıda iki hata bulundu ve düzeltildi: `Kapat` odağı almıyordu; dört adımlı çizgi (teslimden sonra iptal) yan yana sığmıyordu, artık alt alta çizilir. Kullanıcı deneme mağazasında görüp onayladı.

## 2026-12-24 · Görev 72: yönetici iptali (site)

- 275 arayüz testi geçti, lint ve build temiz.
- Chromium ve Firefox, gerçek API ile: teslim edilmiş siparişte üç alan boş geldi, boşken istek gitmedi; bir ürün kırık, biri `Diğer` ve notla iptal edildi, stok yalnızca uygun adetler kadar arttı. Çift tık tek istek gönderdi, fare tekerleği adedi değiştirmedi. Silinmiş üründe `Ürün silinmiş, stoka dönmedi` yazdı. Pencere açıkken müşterinin iptal ettiği sipariş, süzgeçten çıkmış olsa da son haliyle göründü.
- Bulunan ve düzeltilen hata: 480 piksel yükseklikte, altı ürünlü siparişte pencerenin içi Chromium'da kaymıyor, düğmeler alanların üstüne biniyordu.
- `15.jpeg` ve `16.jpeg` ile karşılaştırıldı.

### V16 ara kontrol (site)
Müşteri ve yönetici iptali sitede baştan sona denendi.

## 2026-12-24 · Görev 73: uçtan uca test, belgeler, V16 son kontrol

- `npm run e2e` art arda 3 kez geçti, her biri yaklaşık 1 dakika. Yeni adımlar: müşteri siparişini notla iptal eder, iki araba stoka döner; yönetici teslim edilmiş siparişi bir tişörtü kırık olarak iptal eder, stoka bir tişört döner; müşteri `Mağaza iptal etti` yazısını görür, nedeni görmez.
- Go: 136 testin hepsi `-race` ile geçti, `gofmt`, `go vet`, build temiz. Arayüz: 275 test geçti, lint ve build temiz.
- Temiz kopyadan kurulan mağaza açıldı. `api.http`: 86 istek, hepsi beklenen yanıtı verdi. Log'larda token, parola, teslimat bilgisi ve iptal notu yok.

| V16 son kontrol | Sonuç |
|---|---|
| Uçtan uca test iki iptali de baştan sona dener | geçti, 3 kez |
| İki iptal stoku bir kez artırır; iptal ve kargoya vermeden yalnızca biri geçer | geçti (Görev 69, 70) |
| Müşteri yanıtlarında stok nedeni ve not yok; notlar log'da yok | geçti |
| V15 verisi sıfırlamadan açılır, eski siparişler değişmez | geçti (Görev 69) |
