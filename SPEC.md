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

## V8: Keycloak ile giriş (onaylandı, yapılıyor)
Giriş, kayıt ve parolalar Keycloak'a geçer; API yalnızca Keycloak'ın verdiği token'ı doğrular. Bu bölüm yalnızca değişenleri anlatır, sürüm bitince yukarıdaki bölümlere işlenir.

### Ne değişir
| | Bugün (V7) | V8 |
|---|---|---|
| Kayıt | `POST /api/register` | Keycloak'ın kayıt sayfası; kayıt olan müşteridir |
| Giriş | `POST /api/login` | Keycloak'ın token adresi, kullanıcı adı ve parolayla |
| Token | 24 saat, bizim anahtarımızla imzalı | 1 saat, Keycloak'ın anahtarıyla imzalı |
| Yetki | `users` tablosundan | Token'daki `admin` rolünden |
| Parolalar | Bizim veritabanımızda, özet olarak | Yalnızca Keycloak'ta |

- `/api/register` ve `/api/login` kalkar, `404` döner. `JWT_SECRET` ayarı da kalkar.
- Diğer adreslerin gövdeleri, yanıtları ve kimlerin kullanabildiği değişmez. Ürün okuma ve `/health` herkese açık kalır; ürün ekleme, değiştirme ve silme `admin` rolü, sepet ve sipariş geçerli giriş ister.

Yeni hata satırı:

| Durum | Yanıt |
|---|---|
| Token gönderildi ama API, Keycloak'ın anahtarlarını henüz hiç indiremedi | `503`; asıl hata log'a yazılır |

### Keycloak
- `docker compose up --build` Keycloak 26.8.1'i de açar. Adresi `http://localhost:8081`, yalnızca bu bilgisayardan erişilir; port `.env`'deki `KEYCLOAK_PORT` ile değişir.
- Ayarları repodaki bir dosyadan, ilk açılışta yüklenir: `vibe-shop` alanı (realm), `admin` rolü, curl için bir istemci, token süresi, kayıt kuralları. Elle kurulum gerekmez.
- Mağaza yöneticisi ilk açılışta `ADMIN_USERNAME` ve `ADMIN_PASSWORD`'den oluşur, ayar yoksa `admin` / `admin1234`. Keycloak paneline de aynı ad ve parolayla girilir. Sonradan `.env`'i değiştirmek hesabı değiştirmez. `ADMIN_PASSWORD`'de `"`, `\` ve `$` kullanılmaz, Keycloak bunlarla açılmayabilir. Yeni yönetici panelden, `admin` rolü verilerek eklenir.
- Kayıt formu yalnızca kullanıcı adı ve parola ister. Kurallar aynı kalır: ad 3-30 karakter (`a-z`, `0-9`, `-`, `_`), parola 8-72 karakter.
- Token curl ile tek istekte alınır. Bu yöntem yalnızca yerel geliştirme içindir, web arayüzü gelince kapatılır.
- Keycloak verisi kendi Docker volume'unda durur, yeniden başlatınca silinmez. `docker compose down -v` mağaza verisiyle birlikte onu da siler.

### Token doğrulama
- Token ancak hepsi doğruysa geçerlidir: imza (`RS256`, Keycloak'ın açık anahtarıyla), bitiş zamanı, veren (bizim `vibe-shop` alanımız) ve hedef (bu API). Biri yanlışsa `401`.
- Açık anahtarları indirme ve yenilemeyi kendi kodumuz yapar; `golang-jwt` kalır, yeni kütüphane gelmez. Tanınmayan bir anahtar görülünce liste yeniden indirilir, ama sahte token'lar Keycloak'ı yormasın diye en çok 10 saniyede bir.
- Anahtarlar bir kez indirildiyse Keycloak kapansa da eldeki token'lar çalışır. API, Keycloak olmadan da açılır ve Keycloak gelince yeniden başlatmadan düzelir.
- Yönetici rolü alınan ya da hesabı kapatılan kişi, token'ının süresi dolana kadar (en çok 1 saat) eski yetkisiyle devam eder.

### Veritabanı
- `users` tablosunda yalnızca bizim numaramız ve Keycloak'taki kullanıcı kimliği kalır; ad, parola özeti ve yöneticilik sütunları kalkar. Satır, kişinin giriş isteyen ilk isteğinde kendiliğinden eklenir; aynı anda gelen iki ilk istek tek satır ekler.
- Sepet ve siparişler bugünkü gibi kullanıcı numarasına bağlıdır.
- V8'den önceki veritabanıyla sunucu açılmaz, sıfırlama komutunu yazıp çıkar. Sıfırlama bütün yerel veriyi siler.

### Bitti sayılması için
Testler token'ları kendi anahtarıyla imzalar ve açık anahtarı yerel bir adresten sunar, Keycloak açmaz. Veritabanı gerçek kalır.

- [ ] Testler: ürün yazma token'sız `401`, müşteriyle `403`, yöneticiyle `201`/`200`/`204`; ürün okuma token'sız `200`.
- [ ] Testler: süresi dolmuş, yanlış anahtarla imzalı, başka yerden verilmiş, hedefi başka, bitiş zamanı olmayan ve `RS256` dışında imzalı token'ların her biri `401`.
- [ ] Testler: anahtar hiç indirilemediyse `503`, adres düzelince aynı sunucu çalışır; anahtar değişince yeni token kabul edilir.
- [ ] Testler: kişinin aynı anda gelen iki ilk isteği tek kullanıcı ekler; sepet ve siparişin V7 testleri Keycloak token'ıyla geçer.
- [ ] Gerçek Keycloak ile, boş veritabanında ve `.env` olmadan: kayıt sayfasından müşteri açılır, curl ile token alınır, yönetici ürün ekler, müşteri `403` alır ve sipariş verir.
- [ ] Keycloak kapatılıp açılır, yeniden başlatılır: kullanıcılar durur, eldeki token'lar çalışır.
- [ ] `README.md`, `api.http`, `.env.example` ve `CLAUDE.md` yeni girişe göre güncellenir. Parola ve token log'a yazılmaz.

### V8'de yok
Tarayıcıdan giriş akışı, e-posta, parola sıfırlama, Google ile giriş, çıkışta token iptali, yanlış giriş denemelerini sınırlama, canlı ortam için Keycloak ayarı.

## Şimdilik yok
- Web arayüzü, ödeme, stok, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Ürün arama, kategori, sayfalama.
- Parola değiştirme ve sıfırlama, hesap silme, token iptali, başka yönetici ekleme, art arda yanlış giriş denemesini sınırlama.
- Siparişleri listeleme, iptal, sipariş durumu, müşteri bilgisi.
- Canlıya alma, zaman aşımı ayarları, CI.

**Canlıya almadan önce:** HTTPS, yanlış giriş denemelerini sınırlama, kendi yönetici parolan ve `JWT_SECRET`'ın.
