# Spec: vibe-shop Backend — V3

## Amaç
Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si. Adım adım büyür:

| Sürüm | Ne | Durum |
|---|---|---|
| V1 | Boş iskelet, 8080'de sunucu | tamam |
| V2 | `GET /health` | tamam |
| **V3** | **Ürünleri PostgreSQL'den okuma** | **kontrol tamam, kullanıcı onayı bekliyor** |
| V4 | Sepet | sonra |
| V5 | Sipariş (sepeti siparişe çevirir) | sonra |

## API
| İstek | Yanıt |
|---|---|
| `GET /health` | `200`, düz metin `ok`; veritabanına bakmaz |
| `GET /products` | `200`, tüm ürünler, id sırasıyla JSON dizi |
| `GET /products/{id}` | `200`, tek ürün; id sayı değilse `400`, ürün yoksa `404` |
| Yanlış metot (ör. `POST /products`) | `405` |
| Veritabanına ulaşılamazsa `/products` ve `/products/{id}` | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |

Ürün: `{"id": 1, "name": "Tişört", "price": 19999}`. `price` kuruş cinsinden tam sayıdır (199,99 TL).
Hata yanıtları düz metindir.

Örnek ürünler: 1 Tişört `19999`, 2 Kupa `8990`, 3 Defter `4500`.

## Teknoloji
- Go 1.27, HTTP için yalnızca standart kütüphane.
- PostgreSQL 17, Docker'da.
- GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`): tabloyu ve örnek ürünleri sunucu açılırken oluşturur
  (`AutoMigrate`). Var olan ürünü tekrar eklemez ve değiştirmez.
- `testcontainers-go` (`modules/postgres` ile): yalnızca testlerde.

## Çalıştırma
PostgreSQL'i bir kez kur:
```
docker run -d --name vibe-shop-db \
  -e POSTGRES_DB=vibeshop \
  -e POSTGRES_HOST_AUTH_METHOD=trust \
  -p 127.0.0.1:5432:5432 \
  postgres:17
```
Sonra her seferinde:
```
docker start vibe-shop-db      # veritabanını aç (kapatmak için: docker stop vibe-shop-db)
cd backend
go run .                       # sunucuyu aç
curl -i localhost:8080/products
```
- Bağlantı adresi `main.go`'da sabit: `postgres://postgres@127.0.0.1:5432/vibeshop?sslmode=disable`.
- Parola yok, veritabanına yalnızca bu bilgisayardan erişilir. Yalnızca yerel geliştirme içindir.
- PostgreSQL kapalıysa sunucu başlamaz, hatayı yazıp çıkar.

## Dosyalar
```
backend/
  main.go                              → veritabanına bağlanır, route'ları kaydeder, sunucuyu açar
  internal/handlers/health.go          → GET /health
  internal/handlers/products.go        → GET /products, GET /products/{id}   (V3)
  internal/handlers/*_test.go          → testler
  internal/store/products.go           → Product modeli ve veritabanı fonksiyonları   (V3)
```
Store'daki fonksiyonlar:
```go
func Open(dsn string) error                     // bağlanır, tabloyu ve örnek ürünleri hazırlar
func Products() ([]Product, error)
func ProductByID(id int) (Product, bool, error) // ürün yoksa false
```

## Testler
`go test ./...` yeterli, Docker çalışıyor olmalı. Testler geçici bir PostgreSQL açar, bitince siler;
`vibe-shop-db`'yi kullanmaz. Sahte veritabanı (mock) yok. Docker çalışmıyorsa testler başarısız olur, atlanmaz.

Test edilenler: "API" tablosundaki `500` dışındaki her satır. `500` ve açılış hatası curl ile elle denenir.

## V3 ne zaman biter
- [x] `go test ./...` geçer (önce başarısız olduğu görüldü), geride container kalmaz.
- [x] `go run .` ilk açılışta tabloyu ve üç ürünü oluşturur; ikinci açılışta ürün sayısı yine üçtür.
- [x] curl: `/products` ve `/products/1` `200`, `/products/abc` `400`, `/products/999` `404`, `/health` `200`.
- [x] Sunucu çalışırken PostgreSQL kapatılınca `/products` `500`, `/health` `200`.
- [x] PostgreSQL kapalıyken `go run .` anlaşılır bir hatayla çıkar.
- [x] `gofmt`, `go vet` ve build temiz.
- [ ] Kullanıcı, veritabanı açıkken kendisi denedi ve onayladı; `vibe-shop-db` ancak bundan sonra kapatılır.

## Sınırlar
- **Önce sor:** başka bir dış kütüphane, yeni tablo, yeni route, klasör yapısında değişiklik.
- **Asla:** fiyatı ondalık sayıyla tutmak, `backend/` dışına kod koymak, gerçek parola ya da anahtar eklemek.

## Şimdilik yok
- Web arayüzü, giriş, ödeme, stok.
- Ürün ekleme/silme/güncelleme, arama, kategori, sayfalama.
- Canlıya alma, zaman aşımı ayarları, CI, GitHub'a gönderme.

## Sonraki sürümler için kararlar
- V4: giriş yok; sepet `POST /carts` ile açılır ve numarasıyla kullanılır.
- V5: ödeme yok; sipariş yalnızca kaydedilir.
- Sepet ve siparişin nerede tutulacağı ve diğer ayrıntılar, sırası gelince sorulacak.
