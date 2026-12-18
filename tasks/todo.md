# Görevler: vibe-shop Backend — V5 (sipariş)

Source spec: SPEC.md · Plan: tasks/plan.md · Test sonuçları: tasks/test-log.md

- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5-9: sepet (V4)
- [x] Görev 10: sepetin ortak kodunu ayır
- [x] Görev 11: sipariş ver
- [x] Ara kontrol: kullanıcı sipariş vermeyi görür
- [x] Görev 12: siparişi gör
- [x] Son kontrol: V5 tamam

## Görev 10: sepetin ortak kodunu ayır

Davranış değişmez, o yüzden yeni test yok: var olan testler korur.

**Kabul:**
- [x] `respondCart` her gövdeyi yazabilen `respond` olur
- [x] Ara toplam ve toplam hesabı `CartByID`'den ayrı bir fonksiyona taşınır
- [x] Test dosyalarına dokunmadan bütün testler geçer; `gofmt`, `go vet`, build temiz; curl ile sepet eskisi gibi; commit atıldı

**Dosyalar:** `store/carts.go`, `handlers/carts.go`

## Görev 11: sipariş ver

Görev 10'a dayanır.

**Kabul:**
- [x] 2 Kupa ve 1 Defter olan sepetle `POST /api/orders` → `201`, gövde SPEC'teki biçimde, toplam `22480`, `224,80 TL`; sepet boş
- [x] Aynı istek yeniden → `400`, `cart is empty`. Aynı anda 20 istek → biri `201`, 19'u `400`
- [x] Boşalan sepete yeniden ürün eklenip ikinci sipariş verilir, numarası farklıdır
- [x] Bozuk ya da 1 MB'tan büyük gövde, `cart_id` yok ya da 1'den küçük → `400`; olmayan sepet → `404`; `GET /api/orders` → `405`
- [x] Sipariş yazılamazsa `500` döner, sepet olduğu gibi kalır
- [x] `CLAUDE.md`'deki görev adımlarının hepsi yapıldı, commit atıldı

**Store'a eklenecekler:** `CreateOrder(cartID int) (Order, error)`

**Dosyalar:** yeni `store/orders.go`, `handlers/orders.go`, `handlers/orders_test.go`; küçük değişiklik `store/products.go` (`AutoMigrate`), `handlers/carts.go` (boş sepet hatası), `handlers/health_test.go`, `main.go`

**Elle:** `vibe-shop-db` açılır, curl ile sipariş verilir, tablolara `psql` ile bakılır.

## Ara kontrol
- [x] Bütün testler `-race` ile geçer, build temiz
- [x] Kullanıcıya curl sonucu gösterilir, devam onayı alınır

## Görev 12: siparişi gör

Görev 11'e dayanır.

**Kabul:**
- [x] `GET /api/orders/N` → `200`, gövde `POST` yanıtıyla birebir aynı, ürünler numara sırasıyla
- [x] Ürünün adı ve fiyatı değişince sipariş aynı kalır
- [x] Numara sayı değil → `400`; olmayan sipariş → `404`, `order not found`; `PUT` ve `DELETE` → `405`
- [x] `CLAUDE.md`'deki görev adımlarının hepsi yapıldı, commit atıldı

**Store'a eklenecekler:** `OrderByID(id int) (Order, error)`

**Dosyalar:** `store/orders.go`, `handlers/orders.go`, `handlers/orders_test.go`; küçük değişiklik `handlers/carts.go` (sipariş yok hatası), `handlers/health_test.go`, `main.go`

## Son kontrol
- [x] curl ile baştan sona: SPEC.md'deki "V5 ne zaman biter" listesi
- [x] Sunucu kapatılıp açılınca sipariş yerinde; V4 adresleri eskisi gibi çalışır
- [x] Kullanıcıya sorulduktan sonra `vibe-shop-db` durdurulur: sipariş `500`, `/health` `200`; açılınca düzelir
- [x] Kullanıcı kendisi denedi ve onayladı; SPEC.md'de V5 tamam olarak işaretlendi
