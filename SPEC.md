# Spec: vibe-shop Backend — V4

## Amaç
Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si. Adım adım büyür:

| Sürüm | Ne | Durum |
|---|---|---|
| V1 | Boş iskelet, 8080'de sunucu | tamam |
| V2 | `GET /health` | tamam |
| V3 | Ürünleri PostgreSQL'den okuma | tamam |
| **V4** | **Sepet** | **yapılıyor** |
| V5 | Sipariş (sepeti siparişe çevirir) | sonra |

## API
Ürün ve sepet adresleri `/api` ile başlar, `/health` başlamaz. V3'teki `/products` adresleri V4'te `/api/products` olur; eskileri `404` döner.

| İstek | Yanıt |
|---|---|
| `GET /health` | `200`, düz metin `ok`; veritabanına bakmaz |
| `GET /api/products` | `200`, tüm ürünler, id sırasıyla JSON dizi |
| `GET /api/products/{id}` | `200`, tek ürün; id sayı değilse `400`, ürün yoksa `404` |
| Yanlış metot (ör. `POST /api/products`) | `405` |
| `POST /api/carts` | `201`, yeni boş sepet |
| `GET /api/carts/{id}` | `200`, sepet |
| `POST /api/carts/{id}/items`, gövde `{"product_id": 2, "quantity": 1}` | `200`, sepetin son hali; ürün zaten sepetteyse adetler toplanır |
| `PUT /api/carts/{id}/items/{product_id}`, gövde `{"quantity": 3}` | `200`, sepetin son hali; adet verilen sayı olur |
| `DELETE /api/carts/{id}/items/{product_id}` | `200`, sepetin son hali; ürün sepetten çıkar |
| Veritabanına ulaşılamazsa `/health` dışındaki her istek | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |

Ürün: `{"id": 1, "name": "Tişört", "price": 19999, "price_text": "199,99 TL"}`.
Hata yanıtları düz metindir.

Örnek ürünler: 1 Tişört `19999`, 2 Kupa `8990`, 3 Defter `4500`.

### Fiyat
- Her tutar iki alanla döner: hesap için kuruş cinsinden tam sayı (`price`), göstermek için hazır metin (`price_text`).
  `subtotal` ve `total` için de aynıdır.
- Metin biçimi: kuruş iki hane, binlik ayırıcı nokta, sonda ` TL`. Örnek: `0,05 TL`, `89,90 TL`, `1.999,90 TL`.
- Veritabanında yalnızca kuruş saklanır, metin yanıt hazırlanırken üretilir.
- Para birimi yalnızca TL'dir. Fiyatlara KDV dahildir. Kargo ve indirim yok.
- Fiyat eksi olamaz; veritabanı eksi fiyatı kabul etmez.

### Sepet
```json
{
  "id": 1,
  "items": [
    {
      "product_id": 2, "name": "Kupa",
      "price": 8990, "price_text": "89,90 TL",
      "quantity": 2,
      "subtotal": 17980, "subtotal_text": "179,80 TL"
    }
  ],
  "total": 17980, "total_text": "179,80 TL"
}
```
- Sepet numarası sıralı sayıdır (1, 2, 3). Giriş yok: numarayı bilen herkes sepeti görür ve değiştirir.
- Ürünler numara sırasıyla gelir. Boş sepette `items` `[]`, `total` `0`, `total_text` `0,00 TL` olur.
- `price` tek ürünün güncel fiyatıdır, her seferinde ürünler tablosundan okunur. Ürün sepetteyken fiyatı değişirse sepet
  yeni fiyatı gösterir, ayrıca haber vermez.
- `subtotal`, `price × quantity`'dir. `total`, bütün `subtotal`'ların toplamıdır.
- Bir üründen sepette en az 1, en fazla 100 tane olabilir.

Sepet hataları (hiçbirinde sepet değişmez):

| Durum | Yanıt |
|---|---|
| URL'deki numara sayı değil, gövde geçerli JSON değil, adet 1-100 dışında | `400` |
| Ekleyince sepetteki adet 100'ü geçiyor | `400` |
| Sepet yok | `404` |
| Eklenmek istenen ürün yok | `404` |
| Değiştirilmek ya da çıkarılmak istenen ürün sepette değil | `404` |

## Teknoloji
- Go 1.27, HTTP için yalnızca standart kütüphane.
- PostgreSQL 17, Docker'da.
- GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`): tabloyu ve örnek ürünleri sunucu açılırken oluşturur
  (`AutoMigrate`). Var olan ürünü tekrar eklemez ve değiştirmez.
- V4'te iki yeni tablo: `carts` (sepet numarası) ve `cart_items` (sepet, ürün, adet). Bir ürün bir sepette tek satırdır.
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
curl -i localhost:8080/api/products
```
- Bağlantı adresi `main.go`'da sabit: `postgres://postgres@127.0.0.1:5432/vibeshop?sslmode=disable`.
- Parola yok, veritabanına yalnızca bu bilgisayardan erişilir. Yalnızca yerel geliştirme içindir.
- PostgreSQL kapalıysa sunucu başlamaz, hatayı yazıp çıkar.

## Dosyalar
```
backend/
  main.go                              → veritabanına bağlanır, route'ları kaydeder, sunucuyu açar
  internal/handlers/health.go          → GET /health
  internal/handlers/products.go        → GET /api/products, GET /api/products/{id}
  internal/handlers/carts.go           → sepet istekleri   (V4)
  internal/handlers/*_test.go          → testler
  internal/store/products.go           → bağlantı, Product modeli ve ürün fonksiyonları
  internal/store/carts.go              → sepet modelleri ve fonksiyonları   (V4)
```
Store'daki fonksiyonlar:
```go
func Open(dsn string) error                     // bağlanır, tabloyu ve örnek ürünleri hazırlar
func Products() ([]Product, error)
func ProductByID(id int) (Product, bool, error) // ürün yoksa false

// V4; sepet ya da ürün bulunamazsa ve adet 100'ü geçerse ayırt edilebilen bir hata döner
func CreateCart() (Cart, error)
func CartByID(id int) (Cart, error)
func AddItem(cartID, productID, quantity int) error     // adetleri toplar
func SetQuantity(cartID, productID, quantity int) error // adedi değiştirir
func RemoveItem(cartID, productID int) error
```

## Testler
`go test ./...` yeterli, Docker çalışıyor olmalı. Testler geçici bir PostgreSQL açar, bitince siler;
`vibe-shop-db`'yi kullanmaz. Sahte veritabanı (mock) yok. Docker çalışmıyorsa testler başarısız olur, atlanmaz.

Test edilenler: "API" ve "Sepet hataları" tablolarındaki `500` dışındaki her satır. `500` ve açılış hatası curl ile elle denenir.

## V4 ne zaman biter
- [ ] `go test ./...` geçer (önce başarısız olduğu görüldü), V3 testleri de geçer, geride container kalmaz.
- [x] curl: `/api/products` ve `/api/products/1` `200`, eski `/products` `404`.
- [ ] curl ile baştan sona: sepet aç, 2 Kupa ekle, 1 Kupa daha ekle (adet 3, toplam `26970`), adedi 1 yap (toplam `8990`), Kupa'yı çıkar (sepet boş).
- [ ] Ürünlerde ve sepette fiyatlar hem kuruş hem metin olarak döner; ürünün fiyatı değişince sepet yeni fiyatı gösterir.
- [ ] curl ile hatalar: "Sepet hataları" tablosundaki her satır beklenen kodu döner.
- [ ] Sunucu kapatılıp açılınca sepet ve içindekiler yerinde durur.
- [ ] Sunucu çalışırken PostgreSQL kapatılınca sepet istekleri `500`, `/health` `200`; yeniden açılınca düzelir.
- [ ] `gofmt`, `go vet` ve build temiz; sonuçlar `tasks/test-log.md`'ye yazıldı.
- [ ] Kullanıcı, veritabanı açıkken kendisi denedi ve onayladı; `vibe-shop-db` ancak bundan sonra kapatılır.

## Sınırlar
- **Önce sor:** başka bir dış kütüphane, yeni tablo, yeni route, klasör yapısında değişiklik.
- **Asla:** fiyatı ondalık sayıyla tutmak, `backend/` dışına kod koymak, gerçek parola ya da anahtar eklemek.

## Şimdilik yok
- Web arayüzü, giriş, ödeme, stok.
- Kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Ürün ekleme/silme/güncelleme, arama, kategori, sayfalama.
- Sepetleri listeleme, sepet silme, eski sepetleri temizleme.
- Canlıya alma, zaman aşımı ayarları, CI, GitHub'a gönderme.

## Sonraki sürümler için kararlar
- V5: ödeme yok; sipariş yalnızca kaydedilir.
- Siparişin nerede tutulacağı, fiyatın sipariş anında sabitlenmesi ve diğer ayrıntılar, sırası gelince sorulacak.
- Canlıya almadan önce: sıralı sepet numarası tahmin edilebilir, değiştirilmeli.
