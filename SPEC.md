# Spec: vibe-shop Backend

Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si.

Tamamlanan sürümler: V1 iskelet, V2 `/health`, V3 ürünler, V4 sepet, V5 sipariş, V6 ürün yönetimi.

## API
| İstek | Yanıt |
|---|---|
| `GET /health` | `200`, düz metin `ok`; veritabanına bakmaz |
| `GET /api/products` | `200`, tüm ürünler |
| `GET /api/products/{id}` | `200`, ürün |
| `POST /api/products`, gövde `{"name": "Kalem", "price": 1500}` | `201`, yeni ürün |
| `PUT /api/products/{id}`, gövde `{"name": "Kupa", "price": 9990}` | `200`, ürünün son hali; iki alan da zorunlu |
| `DELETE /api/products/{id}` | `204`, gövdesiz |
| `POST /api/carts` | `201`, yeni boş sepet |
| `GET /api/carts/{id}` | `200`, sepet |
| `POST /api/carts/{id}/items`, gövde `{"product_id": 2, "quantity": 1}` | `200`, sepetin son hali; ürün zaten sepetteyse adetler toplanır |
| `PUT /api/carts/{id}/items/{product_id}`, gövde `{"quantity": 3}` | `200`, sepetin son hali; adet verilen sayı olur |
| `DELETE /api/carts/{id}/items/{product_id}` | `200`, sepetin son hali |
| `POST /api/orders`, gövde `{"cart_id": 7}` | `201`, yeni sipariş; sepet boşalır |
| `GET /api/orders/{id}` | `200`, sipariş |

Hatalar düz metin döner. Hatalı istek hiçbir şeyi değiştirmez:

| Durum | Yanıt |
|---|---|
| URL'deki numara sayı değil, gövde geçerli JSON değil ya da 1 MB'tan büyük | `400` |
| `product_id` ya da `cart_id` yok ya da 1'den küçük | `400` |
| Adet 1-100 dışında ya da ekleyince sepetteki adet 100'ü geçiyor | `400` |
| Ürün adı yok, baştaki ve sondaki boşluklar silinince 1-100 karakter değil ya da `\u0000` içeriyor | `400` |
| Ürün fiyatı yok, tam sayı değil ya da 1-100.000.000 kuruş (1 milyon TL) dışında | `400` |
| Boş sepetle sipariş veriliyor | `400`, `cart is empty` |
| Ürün, sepet ya da sipariş yok; değiştirilecek ya da çıkarılacak ürün sepette değil | `404` |
| Yanlış metot | `405` |
| Veritabanına ulaşılamıyor (`/health` hariç) | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |

## Kurallar
- Giriş yok: numarayı bilen herkes sepeti ve siparişi görür, sepeti değiştirir. Ürünleri de herkes değiştirir.
- Para TL'dir, KDV dahildir. Her tutar iki alanla döner: hesap için kuruş (`price`), göstermek için metin (`price_text`, `1.999,90 TL`). Veritabanında yalnızca kuruş saklanır.
- Numaraları sunucu verir, silinen ürünün numarası yeniden kullanılmaz. Listeler ürün numarasına göre sıralıdır.

### Ürün
`{"id": 1, "name": "Tişört", "price": 19999, "price_text": "199,99 TL"}`

- Aynı adla birden fazla ürün olabilir.
- Silinen ürün bütün sepetlerden de çıkar; ikisi tek işlemdir.
- Sunucu açılırken hiç ürün yoksa üç örnek eklenir: Tişört `19999`, Kupa `8990`, Defter `4500`.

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
- Boş sepette `items` `[]`, `total` `0` olur.
- Ürünün her zaman güncel adı ve fiyatı görünür. Fiyat değişirse ya da ürün silinirse haber verilmez.

### Sipariş
Sepetle aynı alanlar, ek olarak UTC saat: `"created_at": "2026-12-16T10:30:00Z"`.

- Ürünün adı ve fiyatı sipariş anında kopyalanır. Ürün sonradan değişse ya da silinse de sipariş değişmez.
- Siparişi kaydetmek ve sepeti boşaltmak tek işlemdir. Aynı istek iki kez gelirse, aynı anda gelse bile, tek sipariş oluşur.
- Boşalan sepet yeniden kullanılabilir. Verilen sipariş değiştirilemez.

## Teknoloji
- Go 1.27 (`net/http`), GORM, PostgreSQL 17. Tabloları sunucu açılırken oluşturur.
- Çalıştırma adımları `README.md`'de. Yalnızca yerel geliştirme içindir: veritabanının varsayılan parolası herkese açıktır, Docker portlarına yalnızca bu bilgisayardan erişilir.
- Veritabanı adresi `DATABASE_URL` ortam değişkenidir, boşsa `127.0.0.1:5432`. Docker Compose portları, veritabanı adını, kullanıcıyı ve parolayı `.env`'den okur; `.env` yoksa varsayılanları kullanır. Açılışta veritabanına ulaşılamazsa sunucu hatayı yazıp çıkar.
- Testler geçici bir PostgreSQL açar, mock yok. Yukarıdaki tabloların `500` dışındaki her satırı test edilir; `500` ve açılış hatası elle denenir.

## Şimdilik yok
- Web arayüzü, giriş, ödeme, stok, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Ürün arama, kategori, sayfalama.
- Sepetleri listeleme, sepet silme, eski sepetleri temizleme.
- Siparişleri listeleme, iptal, sipariş durumu, müşteri bilgisi.
- Canlıya alma, zaman aşımı ayarları, CI.

**Canlıya almadan önce:** ürünleri yalnızca yönetici değiştirebilmeli, sepet ve sipariş numaraları tahmin edilemez olmalı.
