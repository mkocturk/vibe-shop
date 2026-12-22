# Spec: vibe-shop Backend

Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si.

Tamamlanan sürümler: V1 iskelet, V2 `/health`, V3 ürünler, V4 sepet, V5 sipariş, V6 ürün yönetimi, V7 giriş ve yetki, V8 Keycloak ile giriş, V9 stok.

## API
| İstek | Kim | Yanıt |
|---|---|---|
| `GET /health` | herkes | `200`, düz metin `ok`; veritabanına bakmaz |
| `GET /api/products` | herkes | `200`, tüm ürünler; yöneticiye stok adetleriyle |
| `GET /api/products/{id}` | herkes | `200`, ürün; yöneticiye stok adediyle |
| `POST /api/products`, gövde `{"name": "Kalem", "price": 1500, "stock": 40}` | yönetici | `201`, yeni ürün |
| `PUT /api/products/{id}`, gövde `{"name": "Kupa", "price": 9990, "stock": 100}` | yönetici | `200`, ürünün son hali; üç alan da zorunlu |
| `DELETE /api/products/{id}` | yönetici | `204`, gövdesiz |
| `GET /api/cart` | giriş yapan | `200`, kendi sepeti |
| `POST /api/cart/items`, gövde `{"product_id": 2, "quantity": 1}` | giriş yapan | `200`, sepetin son hali; ürün zaten sepetteyse adetler toplanır |
| `PUT /api/cart/items/{product_id}`, gövde `{"quantity": 3}` | giriş yapan | `200`, sepetin son hali; adet verilen sayı olur |
| `DELETE /api/cart/items/{product_id}` | giriş yapan | `200`, sepetin son hali |
| `POST /api/orders`, gövdesiz | giriş yapan | `201`, kendi sepetinden yeni sipariş; sepet boşalır, stok düşer |
| `GET /api/orders/{id}` | sahibi ya da yönetici | `200`, sipariş |

Hatalar düz metin döner. Hatalı istek hiçbir şeyi değiştirmez. Yanlış metot dışında, giriş ve yetki diğer hatalardan önce kontrol edilir; sonra `400`, `404`, en son `409`:

| Durum | Yanıt |
|---|---|
| URL'deki numara sayı değil, gövde geçerli JSON değil ya da 1 MB'tan büyük | `400` |
| `product_id` yok ya da 1'den küçük | `400` |
| Adet 1-100 dışında ya da ekleyince sepetteki adet 100'ü geçiyor | `400` |
| Ürün adı yok, baştaki ve sondaki boşluklar silinince 1-100 karakter değil ya da `\u0000` içeriyor | `400` |
| Ürün fiyatı yok, tam sayı değil ya da 1-100.000.000 kuruş (1 milyon TL) dışında | `400` |
| Ürün stoku yok, tam sayı değil ya da 0-1.000.000 dışında | `400` |
| Boş sepetle sipariş veriliyor | `400`, `cart is empty` |
| Token yok, bozuk, süresi dolmuş, başka yerden verilmiş ya da başka bir uygulama için | `401`; ürün okurken token'sız istek serbest, ama gönderilen token doğru olmalı |
| Müşteri ürün eklemeye, değiştirmeye ya da silmeye çalışıyor | `403` |
| Ürün ya da sipariş yok; değiştirilecek ya da çıkarılacak ürün sepette değil | `404` |
| Başkasının siparişi | `404`, hiç yokmuş gibi |
| Yanlış metot | `405` |
| Sepete eklerken ya da adeti değiştirirken sepetteki adet stoku geçecek; sipariş verilirken bir ürünün stoku yetmiyor | `409`, `not enough stock: Kupa`; adet söylenmez |
| Veritabanına ulaşılamıyor (`/health` hariç) | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |
| Token gönderildi ama API, Keycloak'ın anahtarlarını henüz hiç indiremedi | `503`; asıl hata log'a yazılır |

## Kurallar
- Para TL'dir, KDV dahildir. Her tutar iki alanla döner: hesap için kuruş (`price`), göstermek için metin (`price_text`, `1.999,90 TL`). Veritabanında yalnızca kuruş saklanır.
- Numaraları sunucu verir, silinen ürünün numarası yeniden kullanılmaz. Listeler ürün numarasına göre sıralıdır.

### Giriş ve yetki
- Kayıt, giriş ve parolalar Keycloak'tadır (`vibe-shop` alanı). API yalnızca Keycloak'ın verdiği token'ı doğrular; parola görmez, saklamaz.
- Kayıt, Keycloak'ın sayfasından yalnızca kullanıcı adı ve parolayla yapılır; kayıt olan müşteridir. Ad 3-30 karakterdir; `a-z`, `0-9`, `-`, `_` içerir, büyük harf küçüğe çevrilir. Parola 8-72 karakterdir.
- Token, Keycloak'ın token adresinden kullanıcı adı ve parolayla alınır, `Authorization: Bearer <token>` başlığıyla gönderilir ve 1 saat geçerlidir. Parolayla token alma yalnızca yerel geliştirme içindir, web arayüzü gelince kapatılır.
- Token ancak hepsi doğruysa geçerlidir: imza (`RS256`, Keycloak'ın açık anahtarıyla), bitiş zamanı, veren (bizim `vibe-shop` alanımız) ve hedef (bu API).
- Yönetici, token'ında `admin` rolü olandır. Rolü alınan ya da hesabı kapatılan kişi, token'ının süresi dolana kadar (en çok 1 saat) eski yetkisiyle devam eder.
- İlk yönetici, Keycloak ilk açılırken `ADMIN_USERNAME` ve `ADMIN_PASSWORD`'den oluşur, ayar yoksa `admin` / `admin1234`. Keycloak paneline de bununla girilir. Sonradan ayarı değiştirmek hesabı değiştirmez. Parolada `"`, `\` ve `$` kullanılmaz, Keycloak bunlarla açılmayabilir. Yeni yönetici panelden, `admin` rolü verilerek eklenir.
- API, Keycloak olmadan da açılır. Açık anahtarları ilk token'da indirir; tanımadığı bir anahtar görünce yeniden indirir, ama en çok 10 saniyede bir. Bir kez indirdiyse Keycloak kapansa da eldeki token'lar çalışır; hiç indiremediyse Keycloak gelince yeniden başlatmadan düzelir.
- Veritabanında kullanıcının yalnızca bizdeki numarası ve Keycloak'taki kimliği durur. Satır, kişinin giriş isteyen ilk isteğinde eklenir; aynı anda gelen iki ilk istek tek satır ekler.
- Parola ve token log'a yazılmaz.

### Ürün
`{"id": 1, "name": "Tişört", "price": 19999, "price_text": "199,99 TL", "in_stock": true}`

Yöneticiye stok adedi de döner: `"stock": 12`.

- Aynı adla birden fazla ürün olabilir.
- Stok 0-1.000.000 arası tam sayıdır, `0` tükendi demektir. `in_stock`, stok 0'dan büyükse `true`'dur. Adeti yalnızca yönetici görür; müşteriye ve token'sız isteğe hiçbir yerde, hata mesajında da söylenmez.
- Silinen ürün bütün sepetlerden de çıkar; ikisi tek işlemdir.
- Sunucu açılırken hiç ürün yoksa üç örnek eklenir: Tişört `19999`, Kupa `8990`, Defter `4500`, her biri 100 stokla. V9'dan önce eklenmiş ürünler de 100 stokla başlar.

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
- Sepete koymak stoku ayırmaz. Eklerken ve adeti değiştirirken yalnızca o anki stoka bakılır: sepetteki adet stoku geçemez, stoku 0 olan ürün eklenemez. Aynı anda gelen iki ekleme birlikte stoku geçemez. Sepetten çıkarmak stoka bakmaz.
- Yönetici stoku sepetlerdeki adetten aza indirebilir. Sepet değişmez; o sepetle sipariş `409` alır, müşteri adeti azaltır.

### Sipariş
Sepetle aynı alanlar, ek olarak numara ve UTC saat: `"id": 1, "created_at": "2026-12-16T10:30:00Z"`.

- Ürünün adı ve fiyatı sipariş anında kopyalanır. Ürün sonradan değişse ya da silinse de sipariş değişmez.
- Siparişi kaydetmek, sepeti boşaltmak ve stoku düşmek tek işlemdir. Aynı istek iki kez gelirse, aynı anda gelse bile, tek sipariş oluşur.
- Sipariş verilirken her ürünün stoku yeniden kontrol edilir. Biri bile yetmezse sipariş verilmez; sepet ve stok değişmez. Son adede aynı anda iki sipariş gelirse biri geçer. Stok hiçbir zaman 0'ın altına inmez.
- Boşalan sepet yeniden kullanılabilir. Verilen sipariş değiştirilemez.

## Teknoloji
- Go 1.27 (`net/http`), GORM, PostgreSQL 17, giriş için Keycloak 26.8.1, token doğrulamak için `golang-jwt`. Tabloları sunucu açılırken oluşturur. V8'den önceki veritabanıyla açılmaz, sıfırlamak gerekir.
- Keycloak'ın ayarları `keycloak/vibe-shop-realm.json`'dadır, yalnızca ilk açılışta yüklenir. Verisi kendi Docker volume'undadır; `docker compose down -v` mağaza verisiyle birlikte onu da siler.
- Çalıştırma adımları `README.md`'de. Yalnızca yerel geliştirme içindir: varsayılan veritabanı ve yönetici parolaları herkese açıktır, API HTTP kullanır, Docker portlarına yalnızca bu bilgisayardan erişilir.
- Veritabanı adresi `DATABASE_URL` ortam değişkenidir, boşsa `127.0.0.1:5432`. `KEYCLOAK_ISSUER`, token'da beklenen adrestir, boşsa `http://localhost:3000/auth/realms/vibe-shop`; `KEYCLOAK_KEYS_URL` anahtarların adresidir, boşsa ilkinden bulunur. Docker Compose port, veritabanı ve yönetici ayarlarını `.env`'den okur; `.env` yoksa varsayılanları kullanır. Açılışta veritabanına ulaşılamazsa sunucu hatayı yazıp çıkar.
- Testler geçici bir PostgreSQL açar, veritabanı için mock yok. Token'ları kendi anahtarlarıyla imzalar, Keycloak açmazlar; gerçek Keycloak elle denenir. Yukarıdaki tabloların `500` dışındaki her satırı test edilir; `500` ve açılış hatası elle denenir.

## Şimdilik yok
- Web arayüzü, ödeme, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Sepette stok ayırma, iptalde stokun geri gelmesi, az stok uyarısı, stok geçmişi, stoka göre listeleme.
- Ürün arama, kategori, sayfalama.
- Tarayıcıdan giriş akışı, e-posta, parola sıfırlama, Google ile giriş, token iptali, art arda yanlış giriş denemesini sınırlama.
- Siparişleri listeleme, iptal, sipariş durumu, müşteri bilgisi.
- Canlıya alma, zaman aşımı ayarları, CI.

**Canlıya almadan önce:** HTTPS, yanlış giriş denemelerini sınırlama, kendi yönetici parolan, Keycloak'ın canlı ortam ayarı, parolayla token almanın kapatılması.

## V10: Web arayüzü (yapılıyor)
Müşteri ürünlere bakar, giriş yapar, sepetini doldurur, sipariş verir ve eski siparişlerini görür. Bunların hepsini curl olmadan, tarayıcıdan yapar. Görünüm `frontend/design/` içindeki 1-4 numaralı tasarımlara uyar; 5 numara (ara giriş sayfası) kullanılmaz, 6 numara (yönetici paneli) bu sürümde yok.

### Sayfalar
| Adres | Kim | İçerik |
|---|---|---|
| `/` | herkes | Tanıtım alanı, ürün kartları: fotoğraf, ad, fiyat, `Stokta` / `Tükendi`, `Sepete ekle`. Tükenen üründe buton pasiftir, `Stokta yok` yazar |
| `/urunler/{id}` | herkes | Tek fotoğraf, ad, fiyat, stok durumu, 1-100 arası adet seçici, `Sepete ekle` |
| `/sepet` | giriş yapan | Kalemler, adet değiştirme, çıkarma, toplam, `Siparişi ver` |
| `/siparisler` | giriş yapan | Solda kendi siparişleri, sağda seçilenin kalemleri ve toplamı. Sipariş verince burası açılır, yeni sipariş seçilidir |

- Üst menüde Ürünler, Siparişlerim ve sepetteki toplam adet vardır. Giriş yapana kullanıcı adı ve `Çıkış yap`, yapmayana `Giriş yap` görünür.
- Yükleniyor, boş (`Sepetin boş`, `Henüz siparişin yok`), bulunamadı ve `Bir şeyler ters gitti, tekrar dene` durumları her sayfada gösterilir.
- Metinler Türkçedir. API'nin İngilizce hata metni gösterilmez, Türkçe karşılığı yazılır. `409`'da `Stok yetersiz: Kupa` çıkar, sepette o adı taşıyan satır da işaretlenir.
- Fiyatlar API'nin verdiği metinle gösterilir (`199,99 TL`), arayüz para hesabı yapmaz. Tasarımdaki `₺` bu yüzden `TL` olur.
- Örnek ürünlerin (1, 2, 3) fotoğrafı arayüzdedir ve ürün numarasıyla eşleşir. Diğer ürünlerde gri yer tutucu görünür.

### Giriş
- `Giriş yap`, Keycloak'ın giriş formunu sayfanın üstünde bir pencerede açar (authorization code + PKCE); kayıt da oradaki `Hesap oluştur`dadır. Kişi sayfadan ayrılmaz. Giriş isteyen sayfa pencereyi kendiliğinden açar, girişten sonra yerinde görünür. Formu Keycloak sunar, parola bizim API'ye ve koda gelmez.
- Keycloak sayfaları sitenin adresindedir: `http://localhost:3000/auth`. Yazı tipi, renkler, kutular ve Türkçe metinler siteyle aynıdır. Yönetici paneli sitede açılmaz, yalnızca `http://localhost:8081/auth/admin` adresindedir.
- Giriş yapmamış kişi `Sepete ekle`'ye basınca giriş penceresi açılır. Girişten sonra seçtiği ürün ve adet bir kez, kendiliğinden eklenir; sayfayı yenilemek yeniden eklemez.
- Token yalnızca bellekte durur. Sayfa yenilenince ya da süresi dolunca, Keycloak oturumu açıksa parola sorulmadan yenilenir; kapalıysa giriş istenir. `Çıkış yap`, Keycloak oturumunu da kapatır.
- Keycloak'a web için ayrı bir açık istemci eklenir: `vibe-shop-web`. Parolayla token alamaz, yalnızca bu sitenin adreslerine döner.
- `vibe-shop-cli` ile parolayla token alma, yerel geliştirme için yönetici paneli gelene kadar açık kalır.
- Keycloak ayar dosyası yalnızca ilk açılışta okunur. Eski Keycloak verisi olan, istemciyi panelden ekler ya da veriyi sıfırlar; ikisi de README'de anlatılır.

### API
Yeni tek route, yeni tablo yok:

| İstek | Kim | Yanıt |
|---|---|---|
| `GET /api/orders` | giriş yapan | `200`, yalnızca kendi siparişleri, en yenisi üstte, `GET /api/orders/{id}` ile aynı alanlarla; sipariş yoksa `[]`. Yönetici de yalnızca kendininkileri görür |

### Teknoloji ve klasörler
- `frontend/`: TypeScript, React, Vite, Tailwind CSS, shadcn/ui, React Router, giriş için `keycloak-js`. Testler için Vitest, Testing Library ve Playwright.
- Tasarım görselleri `frontend/design/` içindedir.
- `docker compose up --build` arayüzü de açar: `http://localhost:3000` (`WEB_PORT` ile değişir). nginx dosyaları sunar, `/api` isteklerini API'ye, `/auth` isteklerini Keycloak'a iletir. Geliştirirken aynı işi Vite yapar. CORS eklenmez.
- `CLAUDE.md`'deki "`backend/` dışına kod koyma" kuralı `frontend/`'i kapsayacak şekilde değişir.

### Testler ve bitti sayılması için
- [ ] `GET /api/orders` için Go testleri: sıralama, boş liste, başkasının siparişi görünmez, `401`, `503`.
- [ ] Vitest: her sayfanın dolu, boş, yükleniyor ve hata durumu; `409` mesajı; tükenen üründe pasif buton.
- [ ] Playwright, gerçek API ve Keycloak ile: kayıt ol, girişsizken ürün ekle, dönünce sepette bir kez görünsün, sipariş ver, siparişlerde görünsün, sayfayı yenile, oturum sürsün, çıkış yap.
- [ ] Token `localStorage`'a, `sessionStorage`'a ve log'a yazılmaz.
- [ ] Temiz bir kopyada README'deki adımlarla `http://localhost:3000` açılır.
- [ ] Önceki Go testleri ve `api.http` istekleri çalışmaya devam eder.

### V10'da yok
- Yönetici paneli, telefon ve tablet görünümü (sonra yapılacak), karanlık tema.
- Arama kutusu (arama sürümüyle gelecek), ürün başına birden fazla fotoğraf, fotoğraf yükleme.
- Tasarım 4'teki `Ödendi` ve `Teslim edildi`: API'de ödeme ve sipariş durumu yok.
- Giriş formunu kendimiz yazmak. Google ile giriş de yok; eklenirse pencerede açılamaz, yönlendirme ister.
