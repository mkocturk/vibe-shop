# Spec: vibe-shop Backend — V6

Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si. Adım adım büyür:

| Sürüm | Ne | Durum |
|---|---|---|
| V1 | Boş iskelet, 8080'de sunucu | tamam |
| V2 | `GET /health` | tamam |
| V3 | Ürünleri PostgreSQL'den okuma | tamam |
| V4 | Sepet | tamam |
| V5 | Sipariş (sepeti siparişe çevirir) | tamam |
| **V6** | **Ürün yönetimi (ekleme, güncelleme, silme)** | **yapılıyor** |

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
Adımlar ve sık görülen hatalar `README.md`'de.
- `docker compose up --build` API'yi ve PostgreSQL'i birlikte açar; Go kurmak gerekmez. Veriler `docker compose down` sonrasında kalır.
- Geliştirirken yalnızca veritabanı Docker'da açılır (`docker compose up -d db`), API `backend/` içinde `go run .` ile çalışır.
- Yalnızca yerel geliştirme içindir: parola yok, API'nin ve veritabanının Docker portlarına yalnızca bu bilgisayardan erişilir.
- Bağlantı adresi `DATABASE_URL` ortam değişkeninden okunur; boşsa `127.0.0.1:5432` kullanılır. PostgreSQL kapalıysa sunucu hatayı yazıp çıkar.

## Testler
`go test ./...` geçici bir PostgreSQL açar (testcontainers), bitince siler; `vibe-shop-db`'yi kullanmaz. Mock yok.
Docker çalışmıyorsa testler başarısız olur.
Yukarıdaki tabloların `500` dışındaki her satırı test edilir. `500` ve açılış hatası elle denenir.

## V5 ne zaman biter
- [x] Bütün testler geçer, geride container kalmaz; `gofmt`, `go vet` ve build temiz.
- [x] curl: 2 Kupa ve 1 Defter ile sipariş ver (`201`, `22480`, `224,80 TL`), siparişi numarasıyla gör, sepet boş.
- [x] Aynı istek yeniden gönderilince `400`, ikinci sipariş oluşmaz. Aynı anda gelen iki istekten de tek sipariş çıkar.
- [x] Ürünün adı ve fiyatı değişince eski sipariş aynı kalır.
- [x] Boşalan sepete yeniden ürün eklenip ikinci sipariş verilebilir.
- [x] curl: hata tablosunun siparişle ilgili her satırı beklenen kodu döner.
- [x] Sunucu kapatılıp açılınca sipariş yerinde durur; ürün ve sepet adresleri eskisi gibi çalışır.
- [x] PostgreSQL kapatılınca (önce kullanıcıya sorulur) sipariş `500`, `/health` `200`; yeniden açılınca düzelir.
- [x] Kullanıcı kendisi denedi ve onayladı; `vibe-shop-db` ancak bundan sonra kapatılır.

## V6: Ürün yönetimi
Yukarıdaki bölümler V5'i anlatır; V6 bitince bu bölüm onlara işlenir.

| İstek | Yanıt |
|---|---|
| `POST /api/products`, gövde `{"name": "Kalem", "price": 1500}` | `201`, yeni ürün |
| `PUT /api/products/{id}`, gövde `{"name": "Kupa", "price": 9990}` | `200`, ürünün son hali |
| `DELETE /api/products/{id}` | `204`, gövdesiz |

| Durum | Yanıt |
|---|---|
| Ad ya da fiyat yazılmamış (`PUT`'ta da ikisi zorunlu) | `400` |
| Ad, baştaki ve sondaki boşluklar silindikten sonra 1-100 karakter değil ya da `\u0000` içeriyor | `400` |
| Fiyat 1-100.000.000 kuruş (1 milyon TL) dışında ya da tam sayı değil | `400` |
| Güncellenecek ya da silinecek ürün yok | `404` |

Diğer hatalar V5'teki gibidir. Hatalı istek hiçbir şeyi değiştirmez.

- Giriş yok: herkes ürün ekler, değiştirir ve siler.
- Numarayı sunucu verir. Silinen numara yeniden kullanılmaz.
- Aynı adla birden fazla ürün olabilir.
- Fiyat ya da ad değişince sepetler yeni halini gösterir, verilmiş siparişler değişmez.
- Silinen ürün bütün sepetlerden de çıkar; ikisi tek işlemdir. Sepet sahibine haber verilmez.
- Silinen ürün verilmiş siparişlerde görünmeye devam eder. Bu yüzden `order_items`, `products` tablosuna foreign key ile bağlanmaz (V5'te de).
- Örnek ürünler sunucu açılırken yalnızca hiç ürün yoksa eklenir. Silinen örnek ürün, başka ürün varken geri gelmez.

### V6 ne zaman biter
- [ ] Bütün testler geçer, geride container kalmaz; `gofmt`, `go vet` ve build temiz.
- [ ] curl: ürün ekle (`201`), güncelle (`200`), sil (`204`); silinen ürün `404` döner ve yeniden silinince de `404` gelir.
- [ ] curl: V6 hata tablosunun her satırı beklenen kodu döner, ürünler değişmez.
- [ ] Fiyatı değişen ürün sepette yeni, eski siparişte eski fiyatla görünür.
- [ ] Sepetteki ürün silinince sepetten çıkar ve toplam düşer; o ürünün olduğu eski sipariş aynı kalır.
- [ ] V5'ten kalan veritabanında ürün eklenebilir, yeni numara var olanlarla çakışmaz.
- [ ] Bir örnek ürün silinip sunucu yeniden açılınca geri gelmez; hiç ürün yokken üçü de eklenir.
- [ ] PostgreSQL kapatılınca (önce kullanıcıya sorulur) yeni istekler `500` döner; yeniden açılınca düzelir.
- [ ] Kullanıcı kendisi denedi ve onayladı.

## Şimdilik yok
- Web arayüzü, giriş, ödeme, stok, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Ürün arama, kategori, sayfalama. Ürün ekleme, güncelleme ve silme V6'da.
- Sepetleri listeleme, sepet silme, eski sepetleri temizleme.
- Siparişleri listeleme, iptal, sipariş durumu, müşteri bilgisi.
- Canlıya alma, zaman aşımı ayarları, CI.

## Sonrası için
- Canlıya almadan önce sepet ve sipariş numaraları tahmin edilemez hale getirilmeli.
- Canlıya almadan önce ürün ekleme, güncelleme ve silme yalnızca yöneticiye açık olmalı.
