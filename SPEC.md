# Spec: vibe-shop

Go ile yazılmış bir e-ticaret JSON API'si ve React ile yazılmış web arayüzü.

Tamamlanan sürümler: V1 iskelet, V2 `/health`, V3 ürünler, V4 sepet, V5 sipariş, V6 ürün yönetimi, V7 giriş ve yetki, V8 Keycloak ile giriş, V9 stok, V10 web arayüzü, V11 kategoriler.

## API
| İstek | Kim | Yanıt |
|---|---|---|
| `GET /health` | herkes | `200`, düz metin `ok`; veritabanına bakmaz |
| `GET /api/products` | herkes | `200`, tüm ürünler; yöneticiye stok adetleriyle |
| `GET /api/products/{id}` | herkes | `200`, ürün; yöneticiye stok adediyle |
| `POST /api/products`, gövde `{"name": "Kalem", "price": 1500, "stock": 40}` | yönetici | `201`, yeni ürün |
| `PUT /api/products/{id}`, gövde `{"name": "Kupa", "price": 9990, "stock": 100}` | yönetici | `200`, ürünün son hali; üç alan da zorunlu, `category_id` isteğe bağlı |
| `DELETE /api/products/{id}` | yönetici | `204`, gövdesiz |
| `GET /api/categories` | herkes | `200`, bütün kategoriler: `[{"id": 1, "name": "Giyim"}]`; yoksa `[]` |
| `POST /api/categories`, gövde `{"name": "Giyim"}` | yönetici | `201`, yeni kategori |
| `PUT /api/categories/{id}`, gövde `{"name": "Giysi"}` | yönetici | `200`, kategorinin son hali |
| `DELETE /api/categories/{id}` | yönetici | `204`, gövdesiz |
| `GET /api/cart` | giriş yapan | `200`, kendi sepeti |
| `POST /api/cart/items`, gövde `{"product_id": 2, "quantity": 1}` | giriş yapan | `200`, sepetin son hali; ürün zaten sepetteyse adetler toplanır |
| `PUT /api/cart/items/{product_id}`, gövde `{"quantity": 3}` | giriş yapan | `200`, sepetin son hali; adet verilen sayı olur |
| `DELETE /api/cart/items/{product_id}` | giriş yapan | `200`, sepetin son hali |
| `POST /api/orders`, gövdesiz | giriş yapan | `201`, kendi sepetinden yeni sipariş; sepet boşalır, stok düşer |
| `GET /api/orders` | giriş yapan | `200`, yalnızca kendi siparişleri, en yenisi üstte; yoksa `[]`. Yönetici de yalnızca kendininkileri görür |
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
| Kategori adı yok, baştaki ve sondaki boşluklar silinince 1-50 karakter değil ya da `\u0000` içeriyor; `category_id` tam sayı ya da `null` değil | `400` |
| Boş sepetle sipariş veriliyor | `400`, `cart is empty` |
| Token yok, bozuk, süresi dolmuş, başka yerden verilmiş ya da başka bir uygulama için | `401`; ürün okurken token'sız istek serbest, ama gönderilen token doğru olmalı |
| Müşteri ürün ya da kategori eklemeye, değiştirmeye ya da silmeye çalışıyor | `403` |
| Ürün ya da sipariş yok; değiştirilecek ya da çıkarılacak ürün sepette değil | `404` |
| Kategori yok; ürüne yazılan `category_id` yok | `404`, `category not found` |
| Başkasının siparişi | `404`, hiç yokmuş gibi |
| Yanlış metot | `405` |
| Sepete eklerken ya da adeti değiştirirken sepetteki adet stoku geçecek; sipariş verilirken bir ürünün stoku yetmiyor | `409`, `not enough stock: Kupa`; adet söylenmez |
| Aynı adda kategori var | `409`, `a category with this name already exists` |
| Silinecek kategoride ürün var | `409`, `category still has products` |
| Veritabanına ulaşılamıyor (`/health` hariç) | `500`, `internal server error`; asıl hata yalnızca log'a yazılır |
| Token gönderildi ama API, Keycloak'ın anahtarlarını henüz hiç indiremedi | `503`; asıl hata log'a yazılır |

## Kurallar
- Para TL'dir, KDV dahildir. Her tutar iki alanla döner: hesap için kuruş (`price`), göstermek için metin (`price_text`, `1.999,90 TL`). Veritabanında yalnızca kuruş saklanır.
- Numaraları sunucu verir, silinen ürünün numarası yeniden kullanılmaz. Ürünler ve kalemler ürün numarasına göre sıralıdır.

### Giriş ve yetki
- Kayıt, giriş ve parolalar Keycloak'tadır (`vibe-shop` alanı). API yalnızca Keycloak'ın verdiği token'ı doğrular; parola görmez, saklamaz.
- Kayıt, Keycloak'ın formundan yalnızca kullanıcı adı ve parolayla yapılır; kayıt olan müşteridir. Ad 3-30 karakterdir; `a-z`, `0-9`, `-`, `_` içerir, büyük harf küçüğe çevrilir. Parola 8-72 karakterdir.
- Token, Keycloak'ın token adresinden kullanıcı adı ve parolayla alınır, `Authorization: Bearer <token>` başlığıyla gönderilir ve 1 saat geçerlidir. Parolayla token alma yalnızca yerel geliştirme içindir, yönetici paneli gelene kadar açık kalır.
- Token ancak hepsi doğruysa geçerlidir: imza (`RS256`, Keycloak'ın açık anahtarıyla), bitiş zamanı, veren (bizim `vibe-shop` alanımız) ve hedef (bu API).
- Yönetici, token'ında `admin` rolü olandır. Rolü alınan ya da hesabı kapatılan kişi, token'ının süresi dolana kadar (en çok 1 saat) eski yetkisiyle devam eder.
- İlk yönetici, Keycloak ilk açılırken `ADMIN_USERNAME` ve `ADMIN_PASSWORD`'den oluşur, ayar yoksa `admin` / `admin1234`. Keycloak paneline de bununla girilir. Sonradan ayarı değiştirmek hesabı değiştirmez. Parolada `"`, `\` ve `$` kullanılmaz, Keycloak bunlarla açılmayabilir. Yeni yönetici panelden, `admin` rolü verilerek eklenir.
- API, Keycloak olmadan da açılır. Açık anahtarları ilk token'da indirir; tanımadığı bir anahtar görünce yeniden indirir, ama en çok 10 saniyede bir. Bir kez indirdiyse Keycloak kapansa da eldeki token'lar çalışır; hiç indiremediyse Keycloak gelince yeniden başlatmadan düzelir.
- Veritabanında kullanıcının yalnızca bizdeki numarası ve Keycloak'taki kimliği durur. Satır, kişinin giriş isteyen ilk isteğinde eklenir; aynı anda gelen iki ilk istek tek satır ekler.
- Parola ve token log'a yazılmaz.

### Ürün
`{"id": 1, "name": "Tişört", "price": 19999, "price_text": "199,99 TL", "in_stock": true, "category": {"id": 1, "name": "Giyim"}}`

Kategorisiz üründe `category` `null`'dur. Yöneticiye stok adedi de döner: `"stock": 12`.

- Aynı adla birden fazla ürün olabilir.
- Stok 0-1.000.000 arası tam sayıdır, `0` tükendi demektir. `in_stock`, stok 0'dan büyükse `true`'dur. Adeti yalnızca yönetici görür; müşteriye ve token'sız isteğe hiçbir yerde, hata mesajında da söylenmez.
- Silinen ürün bütün sepetlerden de çıkar; ikisi tek işlemdir.
- Sunucu açılırken hiç ürün yoksa üç örnek eklenir: Tişört `19999`, Kupa `8990`, Defter `4500`, her biri 100 stokla; Giyim, Mutfak ve Kırtasiye kategorilerinde. V9'dan önce eklenmiş ürünler de 100 stokla başlar.

### Kategori
- Bir ürünün en çok bir kategorisi olur. Kategori isteğe bağlıdır; kategorisiz ürün sitede yalnızca `Tümü`'nde görünür.
- Kategoriyi yönetici ekler, adını değiştirir ve siler. İçinde ürün olan kategori silinmez.
- Ad, baştaki ve sondaki boşluklar silinince 1-50 karakterdir. Aynı ad ikinci kez kullanılamaz; büyük-küçük harf farkı Türkçe kurala göre aynı sayılır (`KIRTASİYE` = `Kırtasiye`).
- Numaraları sunucu verir, liste numara sırasındadır ve boş kategoriler de içindedir.
- Ürün eklerken ve değiştirirken `category_id` gönderilebilir. Eklerken yazılmazsa ürün kategorisiz olur. Değiştirirken yazılmazsa kategori aynı kalır, `null` yazılırsa ürün kategoriden çıkar.
- Sepette ve siparişte kategori görünmez. V11'den önceki mağazada ürünler kategorisiz kalır; veritabanını sıfırlamak gerekmez.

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

## Web arayüzü
Müşteri ürünlere bakar, giriş yapar, sepetini doldurur, sipariş verir ve eski siparişlerini görür: <http://localhost:3000>. Görünüm `frontend/design/` içindeki 1-4 numaralı tasarımlara uyar; 5 (ara giriş sayfası) kullanılmaz, 6 (yönetici paneli) henüz yapılmadı.

| Adres | Kim | İçerik |
|---|---|---|
| `/` | herkes | Tanıtım alanı, ürün kartları: fotoğraf, ad, fiyat, `Stokta` / `Tükendi`, `Sepete ekle`. Tükenen üründe buton pasiftir, `Stokta yok` yazar |
| `/?kategori=1` | herkes | Yalnızca o kategorinin ürünleri ve sayısı. Kategori yoksa ya da boşsa bütün ürünler |
| `/urunler/{id}` | herkes | Tek fotoğraf, ad, fiyat, stok durumu, 1-100 arası adet seçici, `Sepete ekle` |
| `/sepet` | giriş yapan | Kalemler, adet değiştirme, çıkarma, toplam, `Siparişi ver` |
| `/siparisler` | giriş yapan | Solda kendi siparişleri, sağda seçilenin kalemleri ve toplamı. Sipariş verince burası açılır, yeni sipariş seçilidir |

- Üst menüde Ürünler, Siparişlerim ve sepetteki toplam adet vardır. Giriş yapana kullanıcı adı ve `Çıkış yap`, yapmayana `Giriş yap` görünür.
- Ana sayfada `Ürünler` başlığının altında `Tümü` ve içinde ürün olan kategoriler düğme olarak durur. Hiçbir ürünün kategorisi yoksa düğmeler görünmez. Seçim adreste olduğu için yenilemede, geri tuşunda ve paylaşılan bağlantıda korunur. Süzme tarayıcıda yapılır, API'de süzme parametresi yoktur.
- Yükleniyor, boş (`Sepetin boş`, `Henüz siparişin yok`), bulunamadı ve `Bir şeyler ters gitti, tekrar dene` durumları her sayfada gösterilir.
- Metinler Türkçedir. API'nin İngilizce hata metni gösterilmez, Türkçe karşılığı yazılır. `409`'da `Stok yetersiz: Kupa` çıkar, sepette o adı taşıyan satır da işaretlenir.
- Fiyatlar API'nin verdiği metinle gösterilir (`199,99 TL`), arayüz para hesabı yapmaz. Tasarımdaki `₺` bu yüzden `TL` olur.
- Örnek ürünlerin (1, 2, 3) fotoğrafı arayüzdedir ve ürün numarasıyla eşleşir. Diğer ürünlerde gri yer tutucu görünür.
- Sepette adet, ürün sayfasındaki seçiciyle değişir. Basıldığı sırada sepet değişirse `Siparişi ver` sipariş göndermez; müşteri önce yeni toplamı ya da hatayı görür.

### Girişin görünümü
- `Giriş yap`, Keycloak'ın giriş formunu sayfanın üstünde bir pencerede açar (authorization code + PKCE); kayıt da oradaki `Hesap oluştur`dadır. Kişi sayfadan ayrılmaz. Giriş isteyen sayfa pencereyi kendiliğinden açar, girişten sonra yerinde görünür. Formu Keycloak sunar, parola bizim API'ye ve koda gelmez.
- Keycloak sayfaları sitenin adresindedir: `http://localhost:3000/auth`. Yazı tipi, renkler, kutular ve Türkçe metinler siteyle aynıdır. Yönetici paneli sitede açılmaz, yalnızca `http://localhost:8081/auth/admin` adresindedir.
- Giriş yapmamış kişi `Sepete ekle`'ye basınca giriş penceresi açılır. Girişten sonra seçtiği ürün ve adet bir kez, kendiliğinden eklenir; sayfayı yenilemek yeniden eklemez.
- Token yalnızca bellekte durur. Sayfa yenilenince ya da süresi dolunca, Keycloak oturumu açıksa parola sorulmadan yenilenir; kapalıysa giriş istenir. `Çıkış yap`, Keycloak oturumunu da kapatır.
- Web için ayrı bir açık istemci vardır: `vibe-shop-web`. Parolayla token alamaz, yalnızca bu sitenin adreslerine döner.

## Teknoloji
- Go 1.27 (`net/http`), GORM, PostgreSQL 17, giriş için Keycloak 26.8.1, token doğrulamak için `golang-jwt`. Tabloları sunucu açılırken oluşturur. V8'den önceki veritabanıyla açılmaz, sıfırlamak gerekir.
- Keycloak'ın ayarları `keycloak/vibe-shop-realm.json`'dadır, yalnızca ilk açılışta yüklenir. Eski Keycloak verisine web istemcisini eklemek README'dedir. Verisi kendi Docker volume'undadır; `docker compose down -v` mağaza verisiyle birlikte onu da siler.
- `frontend/`: TypeScript, React, Vite, Tailwind CSS, shadcn/ui, React Router, giriş için `keycloak-js`. Docker'da nginx dosyaları sunar, `/api` isteklerini API'ye, `/auth` isteklerini Keycloak'a iletir; geliştirirken aynı işi Vite yapar. CORS yoktur.
- Çalıştırma adımları `README.md`'de. Yalnızca yerel geliştirme içindir: varsayılan veritabanı ve yönetici parolaları herkese açıktır, API HTTP kullanır, Docker portlarına yalnızca bu bilgisayardan erişilir.
- Veritabanı adresi `DATABASE_URL` ortam değişkenidir, boşsa `127.0.0.1:5432`. `KEYCLOAK_ISSUER`, token'da beklenen adrestir, boşsa `http://localhost:3000/auth/realms/vibe-shop`; `KEYCLOAK_KEYS_URL` anahtarların adresidir, boşsa ilkinden bulunur. Docker Compose port (site için `WEB_PORT`), veritabanı ve yönetici ayarlarını `.env`'den okur; `.env` yoksa varsayılanları kullanır. Açılışta veritabanına ulaşılamazsa sunucu hatayı yazıp çıkar.
- API testleri geçici bir PostgreSQL açar, veritabanı için mock yok. Token'ları kendi anahtarlarıyla imzalar, Keycloak açmazlar; gerçek Keycloak'ı uçtan uca test dener. Yukarıdaki tabloların `500` dışındaki her satırı test edilir; `500` ve açılış hatası elle denenir.
- Arayüz: Vitest her sayfanın dolu, boş, yükleniyor ve hata durumunu sahte API yanıtlarıyla dener. Playwright bütün alışverişi gerçek API ve Keycloak ile, kendi açıp sildiği ayrı bir Compose projesinde dener; token'ın tarayıcıda saklanmadığına ve log'a yazılmadığına da bakar.

## Şimdilik yok
- Yönetici paneli, telefon ve tablet görünümü, karanlık tema, ürün başına birden fazla fotoğraf, fotoğraf yükleme.
- Ödeme, kargo, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Sepette stok ayırma, iptalde stokun geri gelmesi, az stok uyarısı, stok geçmişi, stoka göre listeleme.
- Ürün arama, sayfalama.
- Alt kategoriler, kategori fotoğrafı, elle sıralama, ürün sayfasında kategori adı. Kategoriler için yönetici ekranı: panel gelene kadar `api.http` kullanılır.
- E-posta, parola sıfırlama, Google ile giriş (eklenirse pencerede açılamaz, yönlendirme ister), token iptali, art arda yanlış giriş denemesini sınırlama.
- Sipariş iptali, sipariş durumu (`Ödendi`, `Teslim edildi`), müşteri bilgisi.
- Canlıya alma, CI.

**Canlıya almadan önce:** HTTPS, yanlış giriş denemelerini sınırlama, kendi yönetici parolan, Keycloak'ın canlı ortam ayarı, parolayla token almanın kapatılması.

## V12: Arama ve sayfalama (yapılıyor)
Müşteri ürünleri adıyla arar, uzun listeyi sayfa sayfa gezer.

### Kurallar
- Bir sayfada 12 ürün vardır. En yeni eklenen (numarası en büyük) ürün en baştadır.
- Arama ürün adının herhangi bir yerinde olur. Büyük-küçük harf ve Türkçe harf farkı yok sayılır: `tisort`, `TİŞÖRT` ve `şör`, Tişört'ü bulur. Yazı tek parça aranır; `%` ve `_` sıradan karakterdir.
- Arama ve kategori birlikte çalışır: seçili kategorinin içinde aranır.
- Tükenen ürünler de listede ve toplamdadır.

### API
Yeni route yoktur. **`GET /api/products` yanıtının biçimi değişir**, düz liste artık dönmez:

`{"items": [...], "total": 40, "page": 1, "page_count": 4}`

| Parametre | Anlamı |
|---|---|
| `q` | Aranan yazı, en çok 100 karakter. Baştaki ve sondaki boşluklar silinir; boşsa arama yapılmaz |
| `category_id` | Yalnızca bu kategorinin ürünleri |
| `page` | Sayfa numarası, yazılmazsa `1` |

- `total` ve `page_count`, aramaya ve kategoriye uyan bütün ürünlere göredir. Hiç ürün yoksa `items` `[]`, ikisi de `0`'dır.
- Yönetici stok adetlerini yine görür.
- `GET /api/categories` her kategoriye `product_count` ekler: `{"id": 1, "name": "Giyim", "product_count": 3}`. Site boş kategorileri bununla gizler. Diğer kategori ve ürün yanıtları değişmez.

| Durum | Yanıt |
|---|---|
| `q` 100 karakterden uzun ya da `\u0000` içeriyor | `400` |
| `page` ya da `category_id` tam sayı değil ya da 1'den küçük | `400` |
| Kategori yok | `404`, `category not found` |
| `page` son sayfadan büyük | `200`, `items` `[]`, `total` ve `page_count` doğru |

### Ana sayfa
- `Ürünler` başlığının yanında `Ürün ara` kutusu durur. Yazmaya 300 ms ara verince arar, Enter beklemeden arar. Geç gelen eski yanıt yenisinin yerine geçmez.
- Yeni sonuç gelene kadar eski liste soluk görünür; kutu odağını ve yazılanı kaybetmez.
- Seçimler adrestedir: `/?ara=tisort&kategori=1&sayfa=2`. Yenilemede, geri tuşunda ve paylaşılan bağlantıda korunur.
- Arama ya da kategori değişince ilk sayfaya dönülür. Kategori değişince arama, arama değişince kategori korunur.
- Kategori ve sayfa seçimi geri tuşuyla geri alınır. Yazarken her harf için geçmişe kayıt eklenmez.
- Listenin altında `Önceki`, sayfa numaraları ve `Sonraki` durur. Çok sayfada ilk, son ve bulunulan sayfanın komşuları görünür, arası `…` olur. Tek sayfaysa hiçbiri görünmez. Sayfa değişince listenin başına çıkılır.
- Ürün sayısı `total`'dır. Kategori düğmeleri aramadan etkilenmez, içinde ürün olan her kategori görünür.
- Sonuç yoksa `"xyz" için ürün bulunamadı` ve `Aramayı temizle` çıkar.
- Adresteki sayfa geçersizse ilk, son sayfadan büyükse son sayfa gösterilir. Kategori yoksa ya da boşsa V11'deki gibi `Tümü` gösterilir.
- Kategoriler yüklenemezse ürünler yine görünür, yalnızca düğmeler çıkmaz.

### Bitti sayılması için
- [ ] Go testleri: yukarıdaki her satır; 12, 13 ve 25 ürünle sayfalar; sayfalarda ürün tekrarlanmaz ya da kaybolmaz; arama, kategori ve sayfa birlikte; yönetici stoku görür, müşteri görmez.
- [ ] V11 veritabanı veri kaybetmeden açılır, eski ürünler de aranır.
- [ ] Vitest: arama, bekleme süresi, geç gelen yanıt, sayfa düğmeleri, adresten açılış, geçersiz sayfa, sonuçsuz arama.
- [ ] Uçtan uca test bir ürünü arayarak bulur. Önceki testler yeni yanıt biçimiyle, `api.http` istekleri çalışmaya devam eder.
- [ ] 10.000 ürünle arama ve son sayfa ölçülür, süreleri `test-log.md`'ye yazılır.

### V12'de yok
- Sıralama seçimi, fiyat ve stok filtresi, sayfa boyunu değiştirme.
- Yazım hatasını düzeltme, arama önerisi, kategori adında arama.
- Sipariş listesinde sayfalama.
