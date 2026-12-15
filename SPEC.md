# Spec: vibe-shop Backend — V3

## Objective
`backend/` altında bir e-ticaret JSON API'si. Adım adım büyür:
- **V1 (tamam):** boş iskelet, 8080'de sunucu.
- **V2 (tamam):** `GET /health`.
- **V3:** ürün listesi ve ürün detayı (`products`); ürünler yerel PostgreSQL'den okunur.
- V4 (sonra): sepet (`cart`). V5 (sonra): sipariş (`orders`).

Kullanıcı: projeyi yerelde geliştiren kişi; API curl ile kullanılır, arayüz yok.

## Özellik Haritası
| Modül | Ne yapar | Neye bağlı | Sürüm |
|---|---|---|---|
| `products` | Ürünleri listeler, tek ürünü gösterir | — | V3 |
| `cart` | Sepet oluşturur, ürün ekler/çıkarır, gösterir | `products` | V4 |
| `orders` | Sepeti siparişe çevirir, siparişi gösterir | `cart`, `products` | V5 |

Yapım sırası: `products` → `cart` → `orders`. Her sürüm ayrı spec → plan → build → insan kontrolü döngüsünden geçer.

## Kararlar ve Varsayımlar
Kullanıcıyla tek tek kararlaştırıldı (2026-12-13):
- Arayüz yok, yalnızca JSON API (curl ile).
- Giriş yok; sepet `POST /carts` ile açılır ve numarasıyla kullanılır (V4).
- Ödeme yok; sipariş yalnızca kaydedilir (V5).
- API salt okunur: ürün ekleme/silme/güncelleme yok.
- Fiyatlar kuruş cinsinden tam sayı.
- Stok yok.
- Ürün alanları: `id`, `name`, `price`. Örnek ürünler:

| id | name | price (kuruş) |
|---|---|---|
| 1 | Tişört | 19999 (199,99 TL) |
| 2 | Kupa | 8990 (89,90 TL) |
| 3 | Defter | 4500 (45,00 TL) |

2026-12-15'te değişti:
- Ürünler kodda sabit değil, yerel PostgreSQL'deki `products` tablosunda. Kullanıcı tüm ürünleri okuyabilir.
- Veritabanına ORM ile erişilir: GORM (`gorm.io/gorm` + `gorm.io/driver/postgres`).
- Tabloyu ve örnek ürünleri sunucu açılırken GORM oluşturur (`AutoMigrate`); SQL dosyası yok.
- PostgreSQL en basit şekilde kurulur: tek bir Docker container'ı (bkz. "Yerel PostgreSQL").
- Testler PostgreSQL'i kendileri açar: `testcontainers-go`. Proje git ile paylaşılacağı için testler elle kurulum istememeli.
- Git deposu V3'ten önce kurulur; ilk commit V1 ve V2'yi içerir, V3'ün her görevi ayrı commit olur.
- Sepet ve siparişin nerede tutulacağı (bellek ya da PostgreSQL) V4'te sorulacak.

Genel:
1. Modül `vibe-shop`, Go 1.27, program `backend/main.go`, port sabit `:8080`.
2. Standart kütüphane + iki istisna: GORM (PostgreSQL sürücüsüyle) ve yalnızca testlerde `testcontainers-go`. HTTP tarafında framework yok.
3. Kullanıcı/giriş yok, ödeme yok, arayüz yok.
4. Fiyatlar kuruş cinsinden tam sayı (`19999` = 199,99 TL); ondalık sayı kullanılmaz.
5. Route'lar `main.go`'da Go 1.22+ desenle, varsayılan mux'a kaydedilir; yanlış metot otomatik `405`.
6. Hata yanıtları `http.Error` ile düz metin (ör. `404 product not found`).

V2 (`/health`): `200`, düz metin `ok`; bağımlılık yoklamaz.

V3 (`products`):
7. Ürünler `products` tablosundan okunur; `Product` modeli ve üç örnek ürün `internal/store/products.go` içinde.
8. Ürün JSON'u: `{"id": 1, "name": "Tişört", "price": 19999}` (`id` int, `price` kuruş).
9. `GET /products` → `200`, `Content-Type: application/json`, tüm ürünler id sırasıyla (dizi).
10. `GET /products/{id}` → `200` ve tek ürün; sayı olmayan id → `400`; olmayan id → `404`.
11. Store üç düz fonksiyon: `store.Open(dsn string) error` (bağlanır, tabloyu ve örnek ürünleri hazırlar;
    `main.go` yerel adresi, testler geçici container'ın adresini verir), `store.Products() ([]Product, error)`,
    `store.ProductByID(id int) (Product, bool, error)`. Arayüz (interface) yok.
12. Sunucu açılırken PostgreSQL kapalıysa sunucu başlamaz, hatayı yazıp çıkar.
13. Sunucu çalışırken veritabanına ulaşılamazsa `/products` ve `/products/{id}` → `500`, gövde `internal server error`;
    asıl hata log'a yazılır, kullanıcıya gösterilmez. `/health` etkilenmez.

## Yerel PostgreSQL
Docker'daki `postgres:17` imajı kullanılır. İlk kurulum (bir kez, herhangi bir klasörden):
```
docker run -d --name vibe-shop-db \
  -e POSTGRES_DB=vibeshop \
  -e POSTGRES_HOST_AUTH_METHOD=trust \
  -p 127.0.0.1:5432:5432 \
  postgres:17
```
Sonraki kullanım:
```
docker start vibe-shop-db                                    # aç
docker stop vibe-shop-db                                     # kapat, veri durur
docker exec -it vibe-shop-db psql -U postgres -d vibeshop    # tabloya SQL ile bak
docker rm -v vibe-shop-db                                    # sil (veri de gider), sonra baştan kur
```
- Tabloyu elle kurmak gerekmez: sunucu açılırken GORM `AutoMigrate` `products` tablosunu `Product` yapısından
  oluşturur, sonra üç örnek ürün eklenir. Ürün zaten varsa tekrar eklenmez ve değiştirilmez.
- Bu container yalnızca `go run .` içindir; testler onu kullanmaz ve verisine dokunmaz.
- Bağlantı adresi `main.go`'da sabit: `postgres://postgres@127.0.0.1:5432/vibeshop?sslmode=disable`.
- Parola yok (`trust`). Port yalnızca `127.0.0.1`'e açık, ağdaki başka makineler bağlanamaz. Yalnızca yerel geliştirme içindir.

## Tech Stack
Go 1.27, standart kütüphane (`net/http`, `encoding/json`, `strconv`, `net/http/httptest`, `testing`, `log`).
PostgreSQL 17 (Docker). Doğrudan harici bağımlılıklar: `gorm.io/gorm` ve `gorm.io/driver/postgres`
(sürücü arkada `pgx` kullanır); yalnızca testler için `github.com/testcontainers/testcontainers-go` ve onun
`modules/postgres` modülü. `go.sum` oluşur.

## Commands
```
cd backend
DB:    docker start vibe-shop-db     # yalnızca run'dan önce açık olmalı
Test:  go test ./...                 # Docker çalışıyor olmalı; PostgreSQL'i test kendisi açar
Build: go build -o /dev/null .   # ./... backend/ içine binary bırakır
Vet:   go vet ./...
Run:   go run .
Check: curl -i localhost:8080/products
       curl -i localhost:8080/products/1
```

## Project Structure
```
backend/
  go.mod                               → module vibe-shop, go 1.27
  main.go                              → 8080'de sunucu, route kaydı
  internal/handlers/health.go          → GET /health
  internal/handlers/health_test.go
  internal/handlers/products.go        → GET /products, GET /products/{id}   (V3)
  internal/handlers/products_test.go   (V3)
  internal/store/products.go           → GORM bağlantısı, Product modeli, Products, ProductByID   (V3)
```

## Code Style
`gofmt` biçimi, hata yutulmaz, gereksiz soyutlama yok:
```go
func GetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}
	p, ok, err := store.ProductByID(id)
	if err != nil {
		log.Printf("get product %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}
```

## Testing Strategy
`net/http/httptest` ile, `main.go`'daki desenlerle kaydedilmiş bir `ServeMux` üzerinden (TDD: önce kırmızı test).
- V2: `GET /health` → 200 `ok`; `POST /health` → 405.
- V3: `GET /products` → 200, JSON dizi, store'daki tüm ürünler; `GET /products/1` → 200 doğru ürün;
  `GET /products/abc` → 400; `GET /products/999` → 404; `POST /products` → 405.
  Testler başlarken (`TestMain`) `testcontainers-go` rastgele bir portta geçici bir `postgres:17` açar,
  bitince siler. Sahte veritabanı (mock) yok. Docker çalışmıyorsa testler başarısız olur, atlanmaz.

## Boundaries
- Always: `gofmt`, `go vet`, `go test` temiz; standart kütüphane + GORM + testlerde testcontainers; para kuruş tam sayı.
- Ask first: başka bir harici bağımlılık, yeni tablo, klasör yapısını değiştirmek, spec dışı route.
- Never: `backend/` dışında kod dosyası oluşturmak, sır/config dosyası eklemek, fiyatı float tutmak.

## Success Criteria
V1 (tamam):
- [x] `backend/go.mod` içinde `module vibe-shop` var, `require` satırı yok.
- [x] Build ve vet hatasız; `go run .` 8080'de dinler.
- [x] `internal/handlers/` ve `internal/store/` var.

V2 (tamam):
- [x] `go test ./...` geçer; testler önce başarısız olduğu görülerek yazıldı.
- [x] `curl -i localhost:8080/health` → `200`, gövde `ok`.
- [x] `curl -i -X POST localhost:8080/health` → `405`.
- [x] `curl -i localhost:8080/` → `404` (değişmedi).
- [x] `go.mod`'da hâlâ `require` yok; `gofmt`, build, vet temiz.

V3:
- [ ] `go test ./...`, `vibe-shop-db` kapalıyken de geçer ve geride test container'ı bırakmaz.
- [ ] `docker run` PostgreSQL'i açar; sunucu ilk açılışta `products` tablosunu ve üç ürünü oluşturur,
  ikinci açılışta ürün sayısı yine üçtür.
- [ ] `go test ./...` geçer; testler önce başarısız olduğu görülerek yazıldı.
- [ ] `curl -i localhost:8080/products` → `200`, `application/json`, veritabanındaki tüm ürünler.
- [ ] `curl -i localhost:8080/products/1` → `200`, tek ürün; `/products/abc` → `400`; `/products/999` → `404`.
- [ ] Sunucu çalışırken PostgreSQL kapatılınca `/products` → `500`, `/health` → `200`.
- [ ] PostgreSQL kapalıyken `go run .` anlaşılır bir hatayla çıkar.
- [ ] `/health` ve `/` davranışı değişmedi; `go.mod`'da doğrudan bağımlılık yalnızca GORM, PostgreSQL sürücüsü ve testcontainers; `gofmt`, build, vet temiz.

## Out of Scope (Deferred)
- Sepet (V4) ve sipariş (V5): sıradaki adımlar.
- Ayrı migration aracı, docker-compose: tek tablo için gereksiz.
- Ürün ekleme/silme/güncelleme, stok, kategori, arama, sayfalama: istenmedi.
- Kullanıcı/giriş, ödeme, web arayüzü: istenmedi.
- JSON hata gövdesi (`{"error": "..."}`): düz metin yeterli.
- JSON sağlık yanıtı, readiness kontrolleri.
- Graceful shutdown, timeout'lar: üretim öncesi gerekli, şimdi değil.
- Port için env/flag, Makefile, Dockerfile, CI: istenmedi.
- GitHub'a gönderme (push): ayrıca kararlaştırılacak.

## Open Questions
V3 için yok. V4 (sepet) ve V5 (sipariş) ayrıntıları kendi sürümlerinde tek tek sorulacak.
