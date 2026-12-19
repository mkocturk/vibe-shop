# Spec: vibe-shop Backend

Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si.

Tamamlanan sürümler: V1 iskelet, V2 `/health`, V3 ürünler, V4 sepet, V5 sipariş, V6 ürün yönetimi, V7 giriş ve yetki.

## API
| İstek | Kim | Yanıt |
|---|---|---|
| `GET /health` | herkes | `200`, düz metin `ok`; veritabanına bakmaz |
| `POST /api/register`, gövde `{"username": "ayse", "password": "..."}` | herkes | `201`, `{"id": 2, "username": "ayse"}` |
| `POST /api/login`, aynı gövde | herkes | `200`, `{"token": "...", "expires_at": "2026-12-20T10:30:00Z"}` |
| `GET /api/products` | herkes | `200`, tüm ürünler |
| `GET /api/products/{id}` | herkes | `200`, ürün |
| `POST /api/products`, gövde `{"name": "Kalem", "price": 1500}` | yönetici | `201`, yeni ürün |
| `PUT /api/products/{id}`, gövde `{"name": "Kupa", "price": 9990}` | yönetici | `200`, ürünün son hali; iki alan da zorunlu |
| `DELETE /api/products/{id}` | yönetici | `204`, gövdesiz |
| `GET /api/cart` | giriş yapan | `200`, kendi sepeti |
| `POST /api/cart/items`, gövde `{"product_id": 2, "quantity": 1}` | giriş yapan | `200`, sepetin son hali; ürün zaten sepetteyse adetler toplanır |
| `PUT /api/cart/items/{product_id}`, gövde `{"quantity": 3}` | giriş yapan | `200`, sepetin son hali; adet verilen sayı olur |
| `DELETE /api/cart/items/{product_id}` | giriş yapan | `200`, sepetin son hali |
| `POST /api/orders`, gövdesiz | giriş yapan | `201`, kendi sepetinden yeni sipariş; sepet boşalır |
| `GET /api/orders/{id}` | sahibi ya da yönetici | `200`, sipariş |

Hatalar düz metin döner. Hatalı istek hiçbir şeyi değiştirmez. Yanlış metot dışında, giriş ve yetki diğer hatalardan önce kontrol edilir:

| Durum | Yanıt |
|---|---|
| URL'deki numara sayı değil, gövde geçerli JSON değil ya da 1 MB'tan büyük | `400` |
| `product_id` yok ya da 1'den küçük | `400` |
| Adet 1-100 dışında ya da ekleyince sepetteki adet 100'ü geçiyor | `400` |
| Ürün adı yok, baştaki ve sondaki boşluklar silinince 1-100 karakter değil ya da `\u0000` içeriyor | `400` |
| Ürün fiyatı yok, tam sayı değil ya da 1-100.000.000 kuruş (1 milyon TL) dışında | `400` |
| Kayıtta kullanıcı adı ya da parola kurala uymuyor | `400` |
| Boş sepetle sipariş veriliyor | `400`, `cart is empty` |
| Token yok, bozuk, süresi dolmuş ya da kullanıcısı artık yok | `401` |
| Girişte kullanıcı adı ya da parola yanlış | `401`; hangisinin yanlış olduğu söylenmez |
| Müşteri ürün eklemeye, değiştirmeye ya da silmeye çalışıyor | `403` |
| Ürün ya da sipariş yok; değiştirilecek ya da çıkarılacak ürün sepette değil | `404` |
| Başkasının siparişi | `404`, hiç yokmuş gibi |
| Yanlış metot | `405` |
| Kullanıcı adı alınmış | `409` |
| Veritabanına ulaşılamıyor (`/health` hariç) | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |

## Kurallar
- Para TL'dir, KDV dahildir. Her tutar iki alanla döner: hesap için kuruş (`price`), göstermek için metin (`price_text`, `1.999,90 TL`). Veritabanında yalnızca kuruş saklanır.
- Numaraları sunucu verir, silinen ürünün numarası yeniden kullanılmaz. Listeler ürün numarasına göre sıralıdır.

### Kullanıcı ve giriş
- Kullanıcı adı 3-30 karakterdir; `a-z`, `0-9`, `-`, `_` içerir. Büyük harf küçüğe çevrilir. Parola 8-72 karakterdir.
- Kayıt olan herkes müşteridir. Yönetici `ADMIN_USERNAME` ve `ADMIN_PASSWORD`'den oluşur: sunucu açılırken hiç yönetici yoksa hesabı ekler, varsa dokunmaz. Ayar yoksa yerel örnek `admin` / `admin1234` kullanılır. Bu ad bir müşterideyse ya da ayar kurala uymuyorsa sunucu hatayı yazıp çıkar.
- Token JWT'dir, `Authorization: Bearer <token>` başlığıyla gönderilir ve 24 saat geçerlidir. Çıkış adresi yoktur: istemci token'ı siler, ama süresi dolana kadar token geçerli kalır.
- `JWT_SECRET` yoksa sunucu her açılışta rastgele üretir, yani yeniden başlayınca herkes yeniden giriş yapar. Verilirse en az 32 karakter olmalıdır, kısaysa sunucu açılmaz.
- Parolanın kendisi hiçbir yerde saklanmaz, yalnızca geri çevrilemeyen özeti durur: PBKDF2-HMAC-SHA256, 600.000 tur, her parola için ayrı ve rastgele 16 baytlık tuz (salt). Tur sayısı özetle birlikte saklanır; ileride artırılırsa eski parolalar çalışmaya devam eder.
- Kullanıcı adı yoksa da girişte aynı hesap yapılır, böylece yanıt süresinden kimin kayıtlı olduğu anlaşılmaz.
- Parola, özeti ve token log'a yazılmaz. Parola ve özeti hiçbir yanıtta, token giriş dışında hiçbir yanıtta dönmez.

### Ürün
`{"id": 1, "name": "Tişört", "price": 19999, "price_text": "199,99 TL"}`

- Aynı adla birden fazla ürün olabilir.
- Silinen ürün bütün sepetlerden de çıkar; ikisi tek işlemdir.
- Sunucu açılırken hiç ürün yoksa üç örnek eklenir: Tişört `19999`, Kupa `8990`, Defter `4500`.

### Sepet
```json
{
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
- Her kullanıcının tek sepeti vardır, açmak gerekmez. Yönetici de alışveriş yapabilir.
- Boş sepette `items` `[]`, `total` `0` olur.
- Ürünün her zaman güncel adı ve fiyatı görünür. Fiyat değişirse ya da ürün silinirse haber verilmez.

### Sipariş
Sepetle aynı alanlar, ek olarak numara ve UTC saat: `"id": 1, "created_at": "2026-12-16T10:30:00Z"`.

- Ürünün adı ve fiyatı sipariş anında kopyalanır. Ürün sonradan değişse ya da silinse de sipariş değişmez.
- Siparişi kaydetmek ve sepeti boşaltmak tek işlemdir. Aynı istek iki kez gelirse, aynı anda gelse bile, tek sipariş oluşur.
- Boşalan sepet yeniden kullanılabilir. Verilen sipariş değiştirilemez.

## Teknoloji
- Go 1.27 (`net/http`), GORM, PostgreSQL 17, JWT için `golang-jwt`. Tabloları sunucu açılırken oluşturur. V7'den önceki veritabanıyla açılmaz, sıfırlamak gerekir.
- Çalıştırma adımları `README.md`'de. Yalnızca yerel geliştirme içindir: varsayılan veritabanı ve yönetici parolaları herkese açıktır, API HTTP kullanır, Docker portlarına yalnızca bu bilgisayardan erişilir.
- Veritabanı adresi `DATABASE_URL` ortam değişkenidir, boşsa `127.0.0.1:5432`. Docker Compose port, veritabanı, yönetici ve `JWT_SECRET` ayarlarını `.env`'den okur; `.env` yoksa varsayılanları kullanır. Açılışta veritabanına ulaşılamazsa sunucu hatayı yazıp çıkar.
- Testler geçici bir PostgreSQL açar, mock yok. Yukarıdaki tabloların `500` dışındaki her satırı test edilir; `500` ve açılış hatası elle denenir.

## Şimdilik yok
- Web arayüzü, ödeme, stok, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Ürün arama, kategori, sayfalama.
- Parola değiştirme ve sıfırlama, hesap silme, token iptali, başka yönetici ekleme, art arda yanlış giriş denemesini sınırlama.
- Siparişleri listeleme, iptal, sipariş durumu, müşteri bilgisi.
- Canlıya alma, zaman aşımı ayarları, CI.

**Canlıya almadan önce:** HTTPS, yanlış giriş denemelerini sınırlama, kendi yönetici parolan ve `JWT_SECRET`'ın.
