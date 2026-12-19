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

## V7 · Giriş ve yetki (planlanan)
Bu bölüm bitince yukarıdaki bölümlere işlenir; o zamana kadar yukarısı bugünkü davranışı anlatır.

Amaç: ürünleri yalnızca yönetici değiştirsin, herkes yalnızca kendi sepetini ve siparişini görsün.

| İstek | Kim | Yanıt |
|---|---|---|
| `POST /api/register`, gövde `{"username": "ayse", "password": "..."}` | herkes | `201`, `{"id": 2, "username": "ayse"}` |
| `POST /api/login`, aynı gövde | herkes | `200`, `{"token": "...", "expires_at": "2026-12-20T10:30:00Z"}` |
| `GET /health`, `GET /api/products`, `GET /api/products/{id}` | herkes | değişmez |
| `POST`, `PUT`, `DELETE` `/api/products...` | yönetici | değişmez |
| `GET /api/cart` | giriş yapan | `200`, kendi sepeti; hiç ürün eklemediyse boş sepet |
| `POST /api/cart/items`, `PUT` ve `DELETE` `/api/cart/items/{product_id}` | giriş yapan | `200`, sepetin son hali; gövdeler değişmez |
| `POST /api/orders`, gövdesiz | giriş yapan | `201`, kendi sepetinden sipariş |
| `GET /api/orders/{id}` | sahibi ya da yönetici | `200`, sipariş |

`/api/carts` ile başlayan bütün adresler kalkar. Sepet yanıtında artık `id` yoktur.

| Durum | Yanıt |
|---|---|
| Kayıtta kullanıcı adı ya da parola kurala uymuyor | `400` |
| Token yok, bozuk, süresi dolmuş ya da kullanıcısı artık yok | `401` |
| Girişte kullanıcı adı ya da parola yanlış | `401`; hangisinin yanlış olduğu söylenmez |
| Müşteri ürün eklemeye, değiştirmeye ya da silmeye çalışıyor | `403` |
| Başkasının siparişi | `404`, hiç yokmuş gibi |
| Kullanıcı adı alınmış | `409` |

Kurallar:
- Token JWT'dir, `Authorization: Bearer <token>` başlığıyla gönderilir ve 24 saat geçerlidir. Çıkış adresi yoktur: istemci token'ı siler, ama süresi dolana kadar token geçerli kalır.
- Giriş ve yetki, istekteki diğer hatalardan önce kontrol edilir.
- Kullanıcı adı 3-30 karakterdir; `a-z`, `0-9`, `-`, `_` içerir. Büyük harf küçüğe çevrilir.
- Parola 8-72 karakterdir, korunması aşağıda.
- Her kullanıcının tek sepeti vardır. Yönetici de alışveriş yapabilir.
- Kayıt olan herkes müşteridir. Yönetici `ADMIN_USERNAME` ve `ADMIN_PASSWORD`'den oluşur: sunucu açılırken hiç yönetici yoksa hesabı ekler, varsa dokunmaz. Ayar yoksa yerel örnek `admin` / `admin1234` kullanılır. Bu ad bir müşterideyse ya da ayar kurala uymuyorsa sunucu hatayı yazıp çıkar.
- `JWT_SECRET` yoksa sunucu her açılışta rastgele üretir, yani yeniden başlayınca herkes yeniden giriş yapar. Verilirse en az 32 karakter olmalıdır, kısaysa sunucu açılmaz.
- Yeni tablo: `users`. Yeni dış kütüphane: `golang-jwt/jwt/v5`.
- V7'ye geçerken veritabanı bir kez sıfırlanır (`docker compose down -v`), eski veriler taşınmaz.

Parolaların korunması:
- Parola hiçbir yerde saklanmaz; `users` tablosunda yalnızca geri çevrilemeyen özeti durur. Yöntem PBKDF2-HMAC-SHA256, 600.000 tur, Go'nun standart kütüphanesinden (`crypto/pbkdf2`).
- Her parola için ayrı, rastgele 16 baytlık bir tuz (salt) üretilir: aynı parolayı seçen iki kişinin özeti farklı olur.
- Tur sayısı ve tuz özetle birlikte saklanır; tur sayısı ileride artırılırsa eski parolalar çalışmaya devam eder.
- Özetler sabit sürede karşılaştırılır (`crypto/subtle`). Kullanıcı adı yoksa da aynı hesap yapılır, böylece yanıt süresinden kimin kayıtlı olduğu anlaşılmaz.
- Parola, özeti ve token log'a yazılmaz. Parola ve özeti hiçbir yanıtta, token giriş dışında hiçbir yanıtta dönmez.
- Parola ve token ağda şifrelenmeden gider, çünkü API HTTP kullanır. Yerelde portlar yalnızca bu bilgisayara açıktır; canlıya almadan önce HTTPS şarttır.

Bitti sayılması için:
- [ ] Yukarıdaki iki tablonun her satırı test edilir; token süresi ve başka algoritmayla imzalanmış token dahil.
- [ ] Bir müşteri, başka müşterinin sepetini ve siparişini hiçbir adresle göremez ve değiştiremez.
- [ ] Veritabanında parolanın kendisi yoktur ve aynı parolayı seçen iki kullanıcının özeti farklıdır; ikisi de test edilir.
- [ ] `.env` olmadan `docker compose up --build` açılır; yönetici girişiyle ürün eklenebilir.
- [ ] `README.md`, `.env.example` ve `api.http` yeni akışı anlatır.

Bu sürümde yok: parola değiştirme ve sıfırlama, hesap silme, token iptali, art arda yanlış giriş denemesini sınırlama, başka yönetici ekleme, sipariş listesi.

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
