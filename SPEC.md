# Spec: vibe-shop Backend

Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si.

Tamamlanan sürümler: V1 iskelet, V2 `/health`, V3 ürünler, V4 sepet, V5 sipariş, V6 ürün yönetimi, V7 giriş ve yetki, V8 Keycloak ile giriş.

## API
| İstek | Kim | Yanıt |
|---|---|---|
| `GET /health` | herkes | `200`, düz metin `ok`; veritabanına bakmaz |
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
| Boş sepetle sipariş veriliyor | `400`, `cart is empty` |
| Token yok, bozuk, süresi dolmuş, başka yerden verilmiş ya da başka bir uygulama için | `401` |
| Müşteri ürün eklemeye, değiştirmeye ya da silmeye çalışıyor | `403` |
| Ürün ya da sipariş yok; değiştirilecek ya da çıkarılacak ürün sepette değil | `404` |
| Başkasının siparişi | `404`, hiç yokmuş gibi |
| Yanlış metot | `405` |
| Veritabanına ulaşılamıyor (`/health` hariç) | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |
| Token gönderildi ama API, Keycloak'ın anahtarlarını henüz hiç indiremedi | `503`; asıl hata log'a yazılır |

## Kurallar
- Para TL'dir, KDV dahildir. Her tutar iki alanla döner: hesap için kuruş (`price`), göstermek için metin (`price_text`, `1.999,90 TL`). Veritabanında yalnızca kuruş saklanır.
- Numaraları sunucu verir, silinen ürünün numarası yeniden kullanılmaz. Listeler ürün numarasına göre sıralıdır.

### Giriş ve yetki
- Kayıt, giriş ve parolalar Keycloak'tadır (`http://localhost:8081`, `vibe-shop` alanı). API yalnızca Keycloak'ın verdiği token'ı doğrular; parola görmez, saklamaz.
- Kayıt, Keycloak'ın sayfasından yalnızca kullanıcı adı ve parolayla yapılır; kayıt olan müşteridir. Ad 3-30 karakterdir; `a-z`, `0-9`, `-`, `_` içerir, büyük harf küçüğe çevrilir. Parola 8-72 karakterdir.
- Token, Keycloak'ın token adresinden kullanıcı adı ve parolayla alınır, `Authorization: Bearer <token>` başlığıyla gönderilir ve 1 saat geçerlidir. Parolayla token alma yalnızca yerel geliştirme içindir, web arayüzü gelince kapatılır.
- Token ancak hepsi doğruysa geçerlidir: imza (`RS256`, Keycloak'ın açık anahtarıyla), bitiş zamanı, veren (bizim `vibe-shop` alanımız) ve hedef (bu API).
- Yönetici, token'ında `admin` rolü olandır. Rolü alınan ya da hesabı kapatılan kişi, token'ının süresi dolana kadar (en çok 1 saat) eski yetkisiyle devam eder.
- İlk yönetici, Keycloak ilk açılırken `ADMIN_USERNAME` ve `ADMIN_PASSWORD`'den oluşur, ayar yoksa `admin` / `admin1234`. Keycloak paneline de bununla girilir. Sonradan ayarı değiştirmek hesabı değiştirmez. Parolada `"`, `\` ve `$` kullanılmaz, Keycloak bunlarla açılmayabilir. Yeni yönetici panelden, `admin` rolü verilerek eklenir.
- API, Keycloak olmadan da açılır. Açık anahtarları ilk token'da indirir; tanımadığı bir anahtar görünce yeniden indirir, ama en çok 10 saniyede bir. Bir kez indirdiyse Keycloak kapansa da eldeki token'lar çalışır; hiç indiremediyse Keycloak gelince yeniden başlatmadan düzelir.
- Veritabanında kullanıcının yalnızca bizdeki numarası ve Keycloak'taki kimliği durur. Satır, kişinin giriş isteyen ilk isteğinde eklenir; aynı anda gelen iki ilk istek tek satır ekler.
- Parola ve token log'a yazılmaz.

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
- Go 1.27 (`net/http`), GORM, PostgreSQL 17, giriş için Keycloak 26.8.1, token doğrulamak için `golang-jwt`. Tabloları sunucu açılırken oluşturur. V8'den önceki veritabanıyla açılmaz, sıfırlamak gerekir.
- Keycloak'ın ayarları `keycloak/vibe-shop-realm.json`'dadır, yalnızca ilk açılışta yüklenir. Verisi kendi Docker volume'undadır; `docker compose down -v` mağaza verisiyle birlikte onu da siler.
- Çalıştırma adımları `README.md`'de. Yalnızca yerel geliştirme içindir: varsayılan veritabanı ve yönetici parolaları herkese açıktır, API HTTP kullanır, Docker portlarına yalnızca bu bilgisayardan erişilir.
- Veritabanı adresi `DATABASE_URL` ortam değişkenidir, boşsa `127.0.0.1:5432`. `KEYCLOAK_ISSUER`, token'da beklenen adrestir, boşsa `http://localhost:8081/realms/vibe-shop`; `KEYCLOAK_KEYS_URL` anahtarların adresidir, boşsa ilkinden bulunur. Docker Compose port, veritabanı ve yönetici ayarlarını `.env`'den okur; `.env` yoksa varsayılanları kullanır. Açılışta veritabanına ulaşılamazsa sunucu hatayı yazıp çıkar.
- Testler geçici bir PostgreSQL açar, veritabanı için mock yok. Token'ları kendi anahtarlarıyla imzalar, Keycloak açmazlar; gerçek Keycloak elle denenir. Yukarıdaki tabloların `500` dışındaki her satırı test edilir; `500` ve açılış hatası elle denenir.

## Şimdilik yok
- Web arayüzü, ödeme, stok, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Ürün arama, kategori, sayfalama.
- Tarayıcıdan giriş akışı, e-posta, parola sıfırlama, Google ile giriş, token iptali, art arda yanlış giriş denemesini sınırlama.
- Siparişleri listeleme, iptal, sipariş durumu, müşteri bilgisi.
- Canlıya alma, zaman aşımı ayarları, CI.

**Canlıya almadan önce:** HTTPS, yanlış giriş denemelerini sınırlama, kendi yönetici parolan, Keycloak'ın canlı ortam ayarı, parolayla token almanın kapatılması.

## V9: Stok

**Amaç:** Her ürünün stoku olsun. Stokta olmayan ürün satılmasın, aynı anda gelen siparişler bile stoktan fazlasını satamasın.

### API'de değişenler
| İstek | Değişiklik |
|---|---|
| `GET /api/products`, `GET /api/products/{id}` | Her üründe `"in_stock": true` ya da `false`. Yönetici token'ıyla adet de gelir: `"stock": 12` |
| `POST /api/products`, `PUT /api/products/{id}` | Gövdede `"stock"` zorunlu: `{"name": "Kalem", "price": 1500, "stock": 40}` |
| `POST /api/cart/items`, `PUT /api/cart/items/{product_id}` | Sepetteki adet stoku geçecekse `409` |
| `POST /api/orders` | Sepetteki bir ürünün stoku yetmezse `409`, sipariş verilmez. Verilirse stok düşer |

Yeni route, tablo ya da dış kütüphane yok; `products` tablosuna `stock` sütunu eklenir.

### Kurallar
- Stok 0-1.000.000 arası tam sayıdır. Yoksa, tam sayı değilse ya da aralık dışındaysa `400`. `0`, tükendi demektir.
- `in_stock`, stok 0'dan büyükse `true`'dur. Adeti yalnızca yönetici görür; müşteriye ve token'sız isteğe hiçbir yerde adet söylenmez, hata mesajında da.
- Ürün okumak token'sız da serbesttir. Ama token gönderildiyse doğru olmalıdır: bozuk ya da süresi dolmuşsa `401`, API Keycloak'ın anahtarlarını hiç indirememişse `503`.
- Stok, sepete eklerken tutulmaz, yalnızca sipariş verilince düşer. Sepete ekleme ve sepetteki adeti değiştirme yalnızca o anki stoka bakar: sepetteki adet stoku geçecekse `409`, `not enough stock: Kupa`. Stoku 0 olan ürün sepete eklenemez.
- Sipariş verilirken her ürünün stoku yeniden kontrol edilir. Biri bile yetmezse `409`, `not enough stock: Kupa`; sipariş, sepet ve stok değişmez. Yetiyorsa siparişi kaydetmek, sepeti boşaltmak ve stoku düşmek tek işlemdir.
- Aynı ürünün son adedine aynı anda iki sipariş gelirse biri `201`, diğeri `409` alır. Stok hiçbir zaman 0'ın altına inmez.
- Yönetici stoku sepetlerdeki adetten aza indirebilir. Sepet değişmez; o sepetle sipariş `409` alır, müşteri adeti azaltır.
- Sepetten ürün çıkarmak stoka bakmaz. Sepet ve siparişin gövdesi değişmez.
- Hata sırası aynı kalır: giriş ve yetki, sonra `400`, sonra `404`, en son `409`.
- Var olan ürünler 100 stokla başlar; veritabanı sıfırlanmaz. Boş veritabanına eklenen üç örnek de 100 stokla gelir.

### Bitti sayılması için
- [ ] Testler: `stock` olmadan, tam sayı olmadan, -1 ve 1.000.001 ile ürün ekleme ve değiştirme `400`; 0 ve 1.000.000 kabul.
- [ ] Testler: ürün listesi ve detayı token'sız ve müşteriyle yalnızca `in_stock`, yöneticiyle `stock` da; bozuk token `401`, anahtar yokken `503`.
- [ ] Testler: stoktan fazlasını sepete ekleme ya da adeti stokun üstüne çıkarma `409`; stoku 0 olan ürün eklenemez; mesajda adet yok.
- [ ] Testler: stok yetmezken sipariş `409` ve hiçbir şey değişmez; yetince stok düşer; son adede aynı anda gelen siparişlerden yalnızca biri geçer.
- [ ] Testler: V8 veritabanı açılınca eski ürünlerin stoku 100; boş veritabanında örnekler 100.
- [ ] Gerçek API ile curl: yönetici stok girer, müşteri son adedi alır, sonraki müşteri `409` alır.
- [ ] `README.md`, `api.http` ve bu dosya stoka göre güncellenir.

### V9'da yok
Sepette stok ayırma, sipariş iptal edilince stokun geri gelmesi, az stok uyarısı, stok geçmişi, stoka göre listeleme ya da filtreleme.
