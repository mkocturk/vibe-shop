# Spec: vibe-shop Backend — V5

Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si. Adım adım büyür:

| Sürüm | Ne | Durum |
|---|---|---|
| V1 | Boş iskelet, 8080'de sunucu | tamam |
| V2 | `GET /health` | tamam |
| V3 | Ürünleri PostgreSQL'den okuma | tamam |
| V4 | Sepet | tamam |
| **V5** | **Sipariş (sepeti siparişe çevirir)** | **yapılıyor** |

## API
| İstek | Yanıt |
|---|---|
| `GET /health` | `200`, düz metin `ok`; veritabanına bakmaz |
| `GET /api/products` | `200`, tüm ürünler, numara sırasıyla |
| `GET /api/products/{id}` | `200`, tek ürün |
| `POST /api/carts` | `201`, yeni boş sepet |
| `GET /api/carts/{id}` | `200`, sepet |
| `POST /api/carts/{id}/items`, gövde `{"product_id": 2, "quantity": 1}` | `200`, sepetin son hali; ürün zaten sepetteyse adetler toplanır |
| `PUT /api/carts/{id}/items/{product_id}`, gövde `{"quantity": 3}` | `200`, sepetin son hali; adet verilen sayı olur |
| `DELETE /api/carts/{id}/items/{product_id}` | `200`, sepetin son hali; ürün sepetten çıkar |
| `POST /api/orders`, gövde `{"cart_id": 7}` | `201`, yeni sipariş; sepet boşalır |
| `GET /api/orders/{id}` | `200`, sipariş |

Hatalar düz metin döner, sepeti değiştirmez ve sipariş oluşturmaz:

| Durum | Yanıt |
|---|---|
| URL'deki numara sayı değil, gövde geçerli JSON değil ya da 1 MB'tan büyük | `400` |
| `product_id` ya da `cart_id` yazılmamış ya da 1'den küçük, adet 1-100 dışında | `400` |
| Ekleyince sepetteki adet 100'ü geçiyor | `400` |
| Boş sepetle sipariş veriliyor | `400`, `cart is empty` |
| Ürün, sepet ya da sipariş yok; değiştirilecek ya da çıkarılacak ürün sepette değil | `404` |
| Yanlış metot | `405` |
| Veritabanına ulaşılamıyor (`/health` hariç) | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |

### Ürün ve fiyat
`{"id": 1, "name": "Tişört", "price": 19999, "price_text": "199,99 TL"}`

- Her tutar iki alanla döner: hesap için kuruş (`price`), göstermek için metin (`price_text`). Metin biçimi: `1.999,90 TL`.
- Veritabanında yalnızca kuruş saklanır. Fiyat eksi olamaz.
- Para birimi TL'dir, KDV dahildir.
- Örnek ürünler: 1 Tişört `19999`, 2 Kupa `8990`, 3 Defter `4500`.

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
- Sepet numarası sıralıdır (1, 2, 3). Giriş yok: numarayı bilen herkes sepeti görür ve değiştirir.
- Ürünler numara sırasıyla gelir. Boş sepette `items` `[]`, `total` `0` olur.
- Sepet her zaman ürünün güncel fiyatını gösterir. Fiyat değişirse haber vermez.
- Bir üründen sepette en az 1, en fazla 100 tane olabilir.

### Sipariş
```json
{
  "id": 1,
  "created_at": "2026-12-16T10:30:00Z",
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
- Ürünün adı ve fiyatı sipariş anındaki haliyle kopyalanır. Ürün sonradan değişse de sipariş değişmez.
- Siparişi kaydetmek ve sepeti boşaltmak tek işlemdir: ya ikisi de olur ya hiçbiri.
- Sepet silinmez, boşalır ve yeniden kullanılabilir. Aynı istek iki kez gelirse, aynı anda gelse bile, tek sipariş oluşur; ikincisi `cart is empty` alır.
- Sipariş numarası sıralı artar, arada atlama olabilir. Giriş yok: numarayı bilen herkes siparişi görür.
- Saat UTC'dir. Müşteri bilgisi ve ödeme yoktur. Verilen sipariş değiştirilemez.

## Teknoloji
- Go 1.27, standart kütüphane (`net/http`).
- PostgreSQL 17, Docker'da. Tablolar: `products`, `carts`, `cart_items`, `orders`, `order_items`.
- GORM: tabloları ve örnek ürünleri sunucu açılırken oluşturur, var olan ürüne dokunmaz.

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
docker start vibe-shop-db      # kapatmak için: docker stop vibe-shop-db
cd backend
go run .
curl -i localhost:8080/api/products
```
- Yalnızca yerel geliştirme içindir: parola yok, veritabanına yalnızca bu bilgisayardan erişilir.
- Bağlantı adresi `main.go`'da sabittir. PostgreSQL kapalıysa sunucu hatayı yazıp çıkar.

## Testler
`go test ./...` geçici bir PostgreSQL açar (testcontainers), bitince siler; `vibe-shop-db`'yi kullanmaz. Mock yok.
Docker çalışmıyorsa testler başarısız olur.
Yukarıdaki tabloların `500` dışındaki her satırı test edilir. `500` ve açılış hatası elle denenir.

## V5 ne zaman biter
- [ ] Bütün testler geçer, geride container kalmaz; `gofmt`, `go vet` ve build temiz.
- [ ] curl: 2 Kupa ve 1 Defter ile sipariş ver (`201`, `22480`, `224,80 TL`), siparişi numarasıyla gör, sepet boş.
- [ ] Aynı istek yeniden gönderilince `400`, ikinci sipariş oluşmaz. Aynı anda gelen iki istekten de tek sipariş çıkar.
- [ ] Ürünün adı ve fiyatı değişince eski sipariş aynı kalır.
- [ ] Boşalan sepete yeniden ürün eklenip ikinci sipariş verilebilir.
- [ ] curl: hata tablosunun siparişle ilgili her satırı beklenen kodu döner.
- [ ] Sunucu kapatılıp açılınca sipariş yerinde durur; ürün ve sepet adresleri eskisi gibi çalışır.
- [ ] PostgreSQL kapatılınca (önce kullanıcıya sorulur) sipariş `500`, `/health` `200`; yeniden açılınca düzelir.
- [ ] Kullanıcı kendisi denedi ve onayladı; `vibe-shop-db` ancak bundan sonra kapatılır.

## Şimdilik yok
- Web arayüzü, giriş, ödeme, stok, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Ürün ekleme/silme/güncelleme, arama, kategori, sayfalama.
- Sepetleri listeleme, sepet silme, eski sepetleri temizleme.
- Siparişleri listeleme, iptal, sipariş durumu, müşteri bilgisi.
- Canlıya alma, zaman aşımı ayarları, CI, GitHub'a gönderme.

## Sonrası için
- Canlıya almadan önce sepet ve sipariş numaraları tahmin edilemez hale getirilmeli.
