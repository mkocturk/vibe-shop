# Spec: vibe-shop

Go ile yazılmış bir e-ticaret JSON API'si ve React ile yazılmış web arayüzü.

Tamamlanan sürümler: V1 iskelet, V2 `/health`, V3 ürünler, V4 sepet, V5 sipariş, V6 ürün yönetimi, V7 giriş ve yetki, V8 Keycloak ile giriş, V9 stok, V10 web arayüzü, V11 kategoriler, V12 arama ve sayfalama, V13 sipariş durumu ve teslimat, V14 ürün, stok ve kategori ekranları, V15 fotoğraf yükleme.

## API
| İstek | Kim | Yanıt |
|---|---|---|
| `GET /health` | herkes | `200`, düz metin `ok`; veritabanına bakmaz |
| `GET /api/products` | herkes | `200`, ürünlerin bir sayfası; yöneticiye stok adetleri ve sayılarıyla. İsteğe bağlı: `q`, `category_id`, `page`; yönetici için `stock` |
| `GET /api/products/{id}` | herkes | `200`, ürün; yöneticiye stok adediyle |
| `POST /api/products`, gövde `{"name": "Kalem", "price": 1500, "stock": 40}` | yönetici | `201`, yeni ürün |
| `PUT /api/products/{id}`, gövde `{"name": "Kupa", "price": 9990, "stock": 100}` | yönetici | `200`, ürünün son hali; üç alan da zorunlu, `category_id` ve `expected_stock` isteğe bağlı |
| `DELETE /api/products/{id}` | yönetici | `204`, gövdesiz |
| `GET /api/products/{id}/photo` | herkes | `200`, fotoğrafın kendisi |
| `PUT /api/products/{id}/photo`, gövde dosyanın kendisi | yönetici | `200`, ürünün son hali; eski fotoğrafın yerine geçer |
| `DELETE /api/products/{id}/photo` | yönetici | `204`, gövdesiz |
| `GET /api/categories` | herkes | `200`, bütün kategoriler: `[{"id": 1, "name": "Giyim", "product_count": 3}]`; yoksa `[]` |
| `POST /api/categories`, gövde `{"name": "Giyim"}` | yönetici | `201`, yeni kategori |
| `PUT /api/categories/{id}`, gövde `{"name": "Giysi"}` | yönetici | `200`, kategorinin son hali |
| `DELETE /api/categories/{id}` | yönetici | `204`, gövdesiz |
| `GET /api/cart` | giriş yapan | `200`, kendi sepeti |
| `POST /api/cart/items`, gövde `{"product_id": 2, "quantity": 1}` | giriş yapan | `200`, sepetin son hali; ürün zaten sepetteyse adetler toplanır |
| `PUT /api/cart/items/{product_id}`, gövde `{"quantity": 3}` | giriş yapan | `200`, sepetin son hali; adet verilen sayı olur |
| `DELETE /api/cart/items/{product_id}` | giriş yapan | `200`, sepetin son hali |
| `POST /api/orders`, gövde `{"delivery": {...}}` | giriş yapan | `201`, kendi sepetinden yeni sipariş; sepet boşalır, stok düşer |
| `GET /api/orders` | giriş yapan | `200`, yalnızca kendi siparişleri, en yenisi üstte; yoksa `[]`. Yönetici de yalnızca kendininkileri görür |
| `GET /api/orders/{id}` | sahibi ya da yönetici | `200`, sipariş |
| `GET /api/admin/orders` | yönetici | `200`, bütün siparişlerin bir sayfası, en yenisi üstte. İsteğe bağlı: `status`, `page` |
| `PUT /api/admin/orders/{id}/status`, gövde `{"status": "shipped"}` | yönetici | `200`, siparişin son hali |

Hatalar düz metin döner. Hatalı istek hiçbir şeyi değiştirmez. Yanlış metot dışında, giriş ve yetki diğer hatalardan önce kontrol edilir; sonra `400`, `404`, en son `409`:

| Durum | Yanıt |
|---|---|
| URL'deki numara sayı değil, gövde geçerli JSON değil ya da 1 MB'tan büyük | `400` |
| `product_id` yok ya da 1'den küçük | `400` |
| Adet 1-100 dışında ya da ekleyince sepetteki adet 100'ü geçiyor | `400` |
| Ürün adı yok, baştaki ve sondaki boşluklar silinince 1-100 karakter değil ya da `\u0000` içeriyor | `400` |
| Ürün fiyatı yok, tam sayı değil ya da 1-100.000.000 kuruş (1 milyon TL) dışında | `400` |
| Ürün stoku yok, tam sayı değil ya da 0-1.000.000 dışında; `expected_stock` yazılmış ama bu kurala uymuyor | `400` |
| Yönetici ürün listesinde `stock` için `in` ve `out` dışında bir değer yazıyor | `400` |
| Fotoğraf boş, 1 MB'tan büyük ya da JPEG, PNG ve WebP dışında | `400` |
| Kategori adı yok, baştaki ve sondaki boşluklar silinince 1-50 karakter değil ya da `\u0000` içeriyor; `category_id` tam sayı ya da `null` değil | `400` |
| Aramada `q` 100 karakterden uzun ya da `\u0000` içeriyor; `page` ya da `category_id` tam sayı değil ya da 1'den küçük | `400` |
| Teslimat alanlarından biri yok ya da kurala uymuyor; sepete ve stoka bakılmaz | `400`; mesaj alanın adını söyler, yazılanı tekrarlamaz |
| Gövdede `status` yok ya da üç durumdan biri değil; sipariş listesinde `status` üç durumdan biri değil ya da `page` geçersiz | `400` |
| Boş sepetle sipariş veriliyor | `400`, `cart is empty` |
| Token yok, bozuk, süresi dolmuş, başka yerden verilmiş ya da başka bir uygulama için | `401`; ürün okurken token'sız istek serbest, ama gönderilen token doğru olmalı |
| Müşteri ürün, fotoğraf ya da kategori eklemeye, değiştirmeye ya da silmeye, ürünleri `stock` ile süzmeye, bütün siparişleri görmeye ya da sipariş durumunu değiştirmeye çalışıyor | `403` |
| Ürün ya da sipariş yok; değiştirilecek ya da çıkarılacak ürün sepette değil | `404` |
| Ürün var ama okunacak ya da silinecek fotoğrafı yok | `404`, `photo not found` |
| Kategori yok; ürüne yazılan ya da ürünleri istenen `category_id` yok | `404`, `category not found` |
| Başkasının siparişi | `404`, hiç yokmuş gibi |
| Yanlış metot | `405` |
| Sepete eklerken ya da adeti değiştirirken sepetteki adet stoku geçecek; sipariş verilirken bir ürünün stoku yetmiyor | `409`, `not enough stock: Kupa`; adet söylenmez |
| Ürün değiştirilirken stoku `expected_stock`'tan farklı | `409`, `stock has changed`; hiçbir alan değişmez |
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
- Token, Keycloak'ın token adresinden kullanıcı adı ve parolayla alınır, `Authorization: Bearer <token>` başlığıyla gönderilir ve 1 saat geçerlidir. Parolayla token alma yalnızca yerel geliştirme içindir; canlıya almaya kadar açık kalır.
- Token ancak hepsi doğruysa geçerlidir: imza (`RS256`, Keycloak'ın açık anahtarıyla), bitiş zamanı, veren (bizim `vibe-shop` alanımız) ve hedef (bu API).
- Yönetici, token'ında `admin` rolü olandır. Rolü alınan ya da hesabı kapatılan kişi, token'ının süresi dolana kadar (en çok 1 saat) eski yetkisiyle devam eder.
- İlk yönetici, Keycloak ilk açılırken `ADMIN_USERNAME` ve `ADMIN_PASSWORD`'den oluşur, ayar yoksa `admin` / `admin1234`. Keycloak paneline de bununla girilir. Sonradan ayarı değiştirmek hesabı değiştirmez. Parolada `"`, `\` ve `$` kullanılmaz, Keycloak bunlarla açılmayabilir. Yeni yönetici panelden, `admin` rolü verilerek eklenir.
- API, Keycloak olmadan da açılır. Açık anahtarları ilk token'da indirir; tanımadığı bir anahtar görünce yeniden indirir, ama en çok 10 saniyede bir. Bir kez indirdiyse Keycloak kapansa da eldeki token'lar çalışır; hiç indiremediyse Keycloak gelince yeniden başlatmadan düzelir.
- Veritabanında kullanıcının yalnızca bizdeki numarası, Keycloak'taki kimliği ve kullanıcı adı durur. Satır, kişinin giriş isteyen ilk isteğinde eklenir; aynı anda gelen iki ilk istek tek satır ekler.
- Kullanıcı adı token'dan okunur; token'daki ad değişmişse güncellenir. V13'ten önce gelmiş müşterinin adı, giriş yaptıktan sonraki ilk isteğinde dolar. O zamana kadar `username` `null`'dur, sitede `Müşteri 7` yazar.
- Parola, token ve teslimat bilgileri log'a yazılmaz.

### Ürün
`{"id": 1, "name": "Tişört", "price": 19999, "price_text": "199,99 TL", "in_stock": true, "category": {"id": 1, "name": "Giyim"}, "photo_url": "/api/products/1/photo?v=256706cac729"}`

Kategorisiz üründe `category`, fotoğrafsız üründe `photo_url` `null`'dur. Yöneticiye stok adedi de döner: `"stock": 12`.

- Aynı adla birden fazla ürün olabilir.
- Stok 0-1.000.000 arası tam sayıdır, `0` tükendi demektir. `in_stock`, stok 0'dan büyükse `true`'dur. Adeti yalnızca yönetici görür; müşteriye ve token'sız isteğe hiçbir yerde, hata mesajında da söylenmez.
- Değiştirirken `expected_stock` gönderilirse stok önce bununla karşılaştırılır. Kontrol ve kayıt tek işlemdir, aynı anda gelen sipariş araya giremez. Yazılmazsa stoka bakılmadan kaydedilir.
- Silinen ürün bütün sepetlerden çıkar, fotoğrafı da silinir; hepsi tek işlemdir.
- Sunucu açılırken hiç ürün yoksa üç örnek eklenir: Tişört `19999`, Kupa `8990`, Defter `4500`, her biri 100 stokla; Giyim, Mutfak ve Kırtasiye kategorilerinde, fotoğraflarıyla. V9'dan önce eklenmiş ürünler de 100 stokla başlar.

### Fotoğraf
- Bir ürünün en çok bir fotoğrafı olur: JPEG, PNG ya da WebP, en çok 1 MB. Tür, gönderilen başlıktan değil dosyanın içeriğinden anlaşılır.
- Fotoğraf değişince `photo_url`'deki `v` de değişir. Tarayıcı aynı adresi bir daha indirmez, yeni fotoğrafı da hemen görür.
- Fotoğraflar veritabanında, `product_photos` tablosundadır.
- V15'ten önceki mağaza ilk açıldığında 1, 2 ve 3 numaralı ürünler, duruyorlarsa, sitede eskiden görünen örnek fotoğraflarını alır. Bu bir kez yapılır: kaldırılan fotoğraf yeniden başlatınca geri gelmez.

### Ürün listesi
`{"items": [...], "total": 40, "page": 1, "page_count": 4}`

- Bir sayfada 12 ürün vardır. En yeni eklenen (numarası en büyük) ürün en baştadır. Tükenen ürünler de listede ve toplamdadır.
- `total` ve `page_count`, aramaya ve kategoriye uyan bütün ürünlere göredir. Hiç ürün yoksa `items` `[]`, ikisi de `0`'dır. Son sayfadan büyük `page` hata değildir: `items` `[]`, `total` ve `page_count` doğrudur.
- `q`, ürün adının herhangi bir yerinde aranır. Büyük-küçük harf ve Türkçe harf farkı yok sayılır: `tisort`, `TİŞÖRT` ve `şör`, Tişört'ü bulur. Yazı tek parça aranır; `%` ve `_` sıradan karakterdir. Baştaki ve sondaki boşluklar silinir, boşsa arama yapılmaz.
- `category_id` verilirse yalnızca o kategoride aranır.
- Yönetici `stock` ile süzebilir: `in` stokta olanlar, `out` tükenenler.
- Yöneticiye sayılar da döner: `"stock_counts": {"all": 40, "in": 38, "out": 2}`. Bunlar aramaya ve kategoriye uyar, `stock` süzgecinden etkilenmez. Müşterinin ve token'sız isteğin yanıtında bu alan yoktur.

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
      "subtotal": 17980, "subtotal_text": "179,80 TL",
      "photo_url": "/api/products/2/photo?v=bc04b7c25c7d"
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
Sepetle aynı alanlar, ek olarak:
```json
{
  "id": 1, "created_at": "2026-12-16T10:30:00Z",
  "status": "shipped", "shipped_at": "2026-12-24T09:00:00Z", "delivered_at": null,
  "delivery": {
    "name": "Ayşe Yılmaz", "phone": "05550000000",
    "city": "İstanbul", "district": "Kadıköy", "address": "Örnek Sokak No: 1 Daire: 2"
  }
}
```
Zamanlar UTC'dir. Sipariş verirken gövdede aynı `delivery` gönderilir.

- Ürünün adı ve fiyatı sipariş anında kopyalanır. Ürün sonradan değişse ya da silinse de sipariş değişmez. Yalnızca `photo_url` ürünün bugünkü fotoğrafıdır; ürün silindiyse `null`'dur.
- Siparişi kaydetmek, sepeti boşaltmak ve stoku düşmek tek işlemdir. Aynı istek iki kez gelirse, aynı anda gelse bile, tek sipariş oluşur.
- Sipariş verilirken her ürünün stoku yeniden kontrol edilir. Biri bile yetmezse sipariş verilmez; sepet ve stok değişmez. Son adede aynı anda iki sipariş gelirse biri geçer. Stok hiçbir zaman 0'ın altına inmez.
- Boşalan sepet yeniden kullanılabilir. Verilen siparişin yalnızca durumu değişir.
- Yöneticinin sipariş listesi ürün listesi biçimindedir (`items`, `total`, `page`, `page_count`), sayfada 12 sipariş vardır. Son sayfadan büyük `page` hata değildir.
- Yalnızca `/api/admin/orders` yanıtlarında siparişi veren de vardır: `"customer": {"id": 7, "username": "ayse"}`.

### Sipariş durumu
| `status` | Sitede |
|---|---|
| `received` | Sipariş alındı |
| `shipped` | Kargoya verildi |
| `delivered` | Teslim edildi |

- Yeni sipariş `received` ile başlar. V13'ten önceki siparişler de `received` olur; veritabanını sıfırlamak gerekmez.
- Durumu yalnızca yönetici değiştirir; ileri, geri ya da adım atlayarak. Siparişin kalemleri, fiyatları ve stok bundan etkilenmez.
- Kargo ve teslim zamanı, durum yazıldığı anda sunucu tarafından konur:
  - `shipped` yazılınca kargo zamanı konur, teslim zamanı silinir. Kargo zamanı zaten varsa korunur.
  - `delivered` yazılınca teslim zamanı konur, kargo zamanı değişmez. Kargo adımı atlandıysa kargo zamanı boş kalır.
  - `received` yazılınca ikisi de silinir.
- Aynı durumu yeniden yazmak hata değildir, zamanları değiştirmez.

### Teslimat bilgisi
| Alan | Anlamı | Kural |
|---|---|---|
| `name` | Teslim alacak kişinin adı soyadı | 1-100 karakter |
| `phone` | Telefon | Boşluklar silinince, başta isteğe bağlı `+` ve 10-15 rakam; boşluksuz saklanır |
| `city` | İl | 1-50 karakter |
| `district` | İlçe | 1-50 karakter |
| `address` | Açık adres | 1-300 karakter, birden fazla satır olabilir |

- Beş alan da zorunludur. Baştaki ve sondaki boşluklar silinir, `\u0000` kabul edilmez. İl ve ilçenin gerçekten var olduğuna bakılmaz.
- Bilgiler siparişle saklanır ve sonradan değiştirilemez. V13'ten önceki siparişlerde `delivery` `null`'dur.
- Teslimat bilgilerini yalnızca siparişin sahibi ve yönetici görür.
- Sitede 0 ile başlayan 11 haneli telefon aralıklı gösterilir (`0555 000 00 00`), diğerleri saklandığı gibi. Sepetteki formda da böyledir.

## Web arayüzü
Müşteri ürünlere bakar, giriş yapar, sepetini doldurur, teslimat bilgisiyle sipariş verir ve siparişinin nerede olduğunu görür. Yönetici siparişleri, ürünleri, stoku ve kategorileri yönetir: <http://localhost:3000>. Görünüm `frontend/design/` içindeki 1-4 ve 7-13 numaralı tasarımlara uyar; 5 (ara giriş sayfası) ve 6 (ilk yönetici paneli) kullanılmaz.

| Adres | Kim | İçerik |
|---|---|---|
| `/` | herkes | Tanıtım alanı, ürün kartları: fotoğraf, ad, fiyat, `Stokta` / `Tükendi`, `Sepete ekle`. Tükenen üründe buton pasiftir, `Stokta yok` yazar |
| `/?ara=tisort&kategori=1&sayfa=2` | herkes | Aramaya ve kategoriye uyan ürünler ve sayısı. Kategori yoksa ya da boşsa bütün ürünler; sayfa geçersizse ilk, son sayfadan büyükse son sayfa |
| `/urunler/{id}` | herkes | Tek fotoğraf, ad, fiyat, stok durumu, 1-100 arası adet seçici, `Sepete ekle` |
| `/sepet` | giriş yapan | Kalemler, adet değiştirme, çıkarma, toplam, teslimat formu, `Siparişi ver` |
| `/siparisler` | giriş yapan | Solda kendi siparişleri, sağda seçilenin durumu, kalemleri, toplamı ve teslimat bilgileri. Sipariş verince burası açılır, yeni sipariş seçilidir |
| `/yonetim/siparisler?durum=kargoda&sayfa=2` | yönetici | Bütün siparişler, süzme, seçilenin ayrıntısı ve durumunu değiştirme. `/yonetim` da buraya gider |
| `/yonetim/urunler?ara=kupa&stok=tukenen&sayfa=2` | yönetici | Ürünler ve stok: sayılar, arama, süzme, ekleme, değiştirme, silme |
| `/yonetim/kategoriler` | yönetici | Kategoriler: ekleme, ad değiştirme, silme |

- Üst menüde Ürünler, Siparişlerim ve sepetteki toplam adet vardır. Giriş yapana kullanıcı adı ve `Çıkış yap`, yapmayana `Giriş yap` görünür.
- Ana sayfada `Ürünler` başlığının altında `Tümü` ve içinde ürün olan kategoriler düğme olarak durur; arama bunları gizlemez. Böyle bir kategori yoksa ya da kategoriler yüklenemezse düğmeler çıkmaz, ürünler yine görünür.
- `Ürün ara` kutusu, yazmaya 300 ms ara verince arar. Geç gelen eski yanıt yenisinin yerine geçmez; yeni sonuç gelene kadar eski liste soluk görünür. Sonuç yoksa `"xyz" için ürün bulunamadı` ve `Aramayı temizle` çıkar.
- Birden fazla sayfa varsa listenin altında `Önceki`, sayfa numaraları ve `Sonraki` durur; çok sayfada araya `…` girer. Sayfa değişince listenin başına çıkılır.
- Arama, kategori ve sayfa adreste olduğu için yenilemede, geri tuşunda ve paylaşılan bağlantıda korunur. Arama ya da kategori değişince ilk sayfaya dönülür, diğeri korunur. Yazılan her harf geçmişe eklenmez.
- Yükleniyor, boş (`Sepetin boş`, `Henüz siparişin yok`), bulunamadı ve `Bir şeyler ters gitti, tekrar dene` durumları her sayfada gösterilir.
- Metinler Türkçedir. API'nin İngilizce hata metni gösterilmez, Türkçe karşılığı yazılır. `409`'da `Stok yetersiz: Kupa` çıkar, sepette o adı taşıyan satır da işaretlenir.
- Fiyatlar API'nin verdiği metinle gösterilir (`199,99 TL`), arayüz para hesabı yapmaz. Tasarımdaki `₺` bu yüzden `TL` olur.
- Ürün kartı, ürün sayfası, sepet ve siparişler ürünün fotoğrafını gösterir. Kutuya sığmayan kenarlar ortadan kırpılır. Fotoğraf yoksa ya da yüklenemezse gri kutu görünür. Ana sayfanın tanıtım alanındaki iki görsel süstür, ürünlerle değişmez.
- Sepette adet, ürün sayfasındaki seçiciyle değişir. Basıldığı sırada sepet değişirse `Siparişi ver` sipariş göndermez; müşteri önce yeni toplamı ya da hatayı görür.

### Sepette teslimat formu
Görünüm `frontend/design/9.jpeg`'e uyar.

- Ürün tablosunun altında `Teslimat bilgileri` formu durur: `Ad soyad`, `Telefon`, `İl`, `İlçe`, `Açık adres`. Sepet boşsa form yoktur.
- Form, müşterinin teslimat bilgisi olan son siparişiyle dolu gelir ve değiştirilebilir. İlk siparişte ya da eski siparişler yüklenemezse boştur. Müşteri yazmaya başladıysa gelen bilgi yazdığını silmez.
- `Siparişi ver`'e basınca eksik ya da yanlış alanın altında Türkçe hata yazar, ilk hatalı alana gidilir ve istek gönderilmez. Stok hatasında ya da başka bir hatada yazılanlar kaybolmaz.
- Yazılanlar tarayıcıda saklanmaz, sayfa yenilenince form yeniden son siparişten dolar.

### Siparişlerim
Görünüm `frontend/design/7.jpeg`'e uyar.

- Soldaki listede her siparişte, tutarın altında durum etiketi vardır: `Sipariş alındı` gri, `Kargoya verildi` mavi, `Teslim edildi` yeşil.
- Sağdaki ayrıntıda, başlığın yanında (sığmazsa altında) üç adımlı çizgi durur: `Sipariş alındı`, `Kargoya verildi`, `Teslim edildi`. Ulaşılan adımlar dolu, sonrakiler soluktur. Ekran okuyucu da hangi adımda olunduğunu söyler; durum yalnızca renkle anlatılmaz.
- Ulaşılan adımın altında tarihi yazar (`24 Aralık 2026`), ilk adımınki sipariş tarihidir. Atlanan adım dolu ama tarihsiz görünür.
- Toplamın altında `Teslimat bilgileri` durur: ad soyad, telefon, adres. Bilgisi olmayan eski siparişte bu bölüm yoktur.

### Yönetim
- Üst menüde `Yönetim` bağlantısı yalnızca yöneticiye görünür. Site yöneticiyi token'daki `admin` rolünden tanır; asıl kontrolü API yapar.
- Giriş yapmamış kişiye giriş penceresi açılır. Müşteri bu adreslerde bulunamadı sayfasını görür.
- Soldaki menüde `Siparişler`, `Ürünler`, `Kategoriler` ve `Mağazaya dön` vardır.
- Müşteri, yöneticinin değişikliğini sayfayı yeniden açınca ya da yenileyince görür.

### Yönetim: Siparişler
Görünüm `frontend/design/8.jpeg`'e uyar: ortada tablo, sağda seçilen sipariş.

- Tabloda sipariş numarası, tarih, müşterinin kullanıcı adı, ürün adedi, tutar ve durum etiketi vardır; en yenisi üsttedir.
- Tablonun üstünde `Tümü`, `Sipariş alındı`, `Kargoya verildi`, `Teslim edildi` düğmeleri süzer. Altında ana sayfadaki sayfa düğmeleri durur. Seçimler adrestedir: `?durum=kargoda&sayfa=2` (`alindi`, `kargoda`, `teslim`); geçersiz durum `Tümü`, geçersiz sayfa ilk, son sayfadan büyük sayfa son sayfa sayılır.
- Siparişe basınca sağda kullanıcı adı, dikey adım çizgisi, teslimat bilgileri, kalemler, toplam ve durum seçimi açılır. Bilgisi olmayan eski siparişte `Teslimat bilgisi yok` yazar. Sayfa açıldığında ilk sipariş seçilidir. Seçim ancak `Kaydet`'e basınca kaydedilir; durum değişmediyse `Kaydet` pasiftir, `İptal` seçimi geri alır.
- Kaydedince etiket, tarihler ve tablo yenilenir. Sipariş artık seçili süzgece uymuyorsa tablodan çıkar, sağdaki ayrıntı açık kalır. Kaydedilemezse hata görünür, seçim kaybolmaz.
- Yükleniyor, boş (`Henüz sipariş yok`, süzgeçte `Bu durumda sipariş yok`) ve hata durumları gösterilir.

### Yönetim: Ürünler
Görünüm `frontend/design/13.jpeg`'e uyar. Tek fark fotoğraf önizlemesinin oranıdır: tasarımdakinden yüksektir, mağazadaki ürün kartıyla aynıdır.

- Üstte `Toplam ürün`, `Stokta`, `Tükenen` kutuları sayıları gösterir; basınca tablo süzülür (`stokta`, `tukenen`), seçili kutu belli olur. Arama yapılırken sayılar aramaya göredir.
- Tabloda numara, küçük fotoğrafıyla ad, kategori, fiyat, stok, durum, `Düzenle` ve `Sil` vardır; en yenisi üsttedir. Arama ve sayfa düğmeleri ana sayfadakiler gibi, geçersiz adres değerleri Siparişler'deki gibi çalışır.
- `Düzenle` ve `Yeni ürün` sağdaki formu açar: `Fotoğraf`, `Ad`, `Kategori` (`Kategorisiz` de seçilir), `Fiyat (TL)`, `Stok`. İkisine de basılmadıysa `Düzenlemek için bir ürün seç` yazar.
- Fiyat Türkçe yazılır: `1999,90`, `1.999,90`, `1999`. `19.99` kabul edilmez: `Kuruşu virgülle yaz: 19,99`.
- `Kaydet`'e basınca eksik ya da yanlış alanın altında Türkçe hata yazar, ilk hatalı alana gidilir ve istek gönderilmez. Sınırlar API'ninkilerle aynıdır.
- Kaydedince tablo ve sayılar yenilenir, `Kaydedildi` yazar, form o üründe açık kalır. Kaydedilemezse hata görünür, yazılanlar kaybolmaz. Çift tıklama tek ürün ekler. `İptal` yazılanları geri alır, yeni üründe formu kapatır.
- Site düzenlerken hep `expected_stock` gönderir. Stok bu arada değiştiyse kayıt yapılmaz, stokun altında `Stok bu arada 35 oldu. Kontrol edip yeniden kaydet.` yazar. Yazılanlar kalır; stok alanına dokunulmadıysa yeni stok oraya yazılır. İkinci `Kaydet` yeni stoka göre kontrol edilir.
- Fotoğraf isteğe bağlıdır: önizlemenin altında `Fotoğraf seç` (varsa `Değiştir`) ve `Kaldır` durur. Seçim ve kaldırma ancak `Kaydet`'e basınca geçerli olur, `İptal` geri alır.
- Seçilen fotoğraf göndermeden önce tarayıcıda küçültülür: en uzun kenar en çok 1200 piksel, JPEG, saydam yerler beyaz. Küçük fotoğraf büyütülmez. Çekim yeri gibi bilgiler dosyayla gitmez. Açılamayan dosyada `Bu dosya açılamadı. JPEG, PNG ya da WebP seç.` yazar, eski fotoğraf kalır.
- `Kaydet` önce ürünü, sonra fotoğrafı kaydeder. Yalnızca fotoğraf kaydedilemezse `Ürün kaydedildi ama fotoğraf kaydedilemedi, tekrar dene` yazar ve seçim kalır; yeniden basmak ürünü ikinci kez eklemez. Stok uyarısı çıkarsa fotoğraf da gönderilmez.
- Kategoriler yüklenemezse `Kategoriler yüklenemedi, kategori değiştirilemez` yazar; öteki alanlar kaydedilir, kategori aynı kalır.
- Boş durumlar: `Henüz ürün yok`, `Stokta ürün yok`, `Tükenen ürün yok`, `"xyz" için ürün bulunamadı`.

### Yönetim: Kategoriler
Görünüm `frontend/design/11.jpeg`'e uyar. Tabloda ad, ürün sayısı, `Düzenle` ve `Sil`; sağda yalnızca `Ad` alanı olan form vardır. Boş kategoriler de görünür, arama ve sayfa yoktur. Form ürünlerdeki gibi çalışır; aynı ad varsa alanın altında `Bu adda bir kategori zaten var` yazar. Hiç kategori yoksa `Henüz kategori yok` yazar.

### Yönetim: silme
Görünüm `frontend/design/12.jpeg`'deki pencereye uyar.

- `Sil` bir onay penceresi açar: `Kupa silinsin mi?`, `Ürün sepetlerden de çıkar. Bu işlem geri alınamaz. Eski siparişler değişmez.`, `Vazgeç` ve `Sil`. Pencere açılınca `Vazgeç` seçilidir, `Esc` kapatır. Silinemezse hata pencerede yazar.
- İçinde ürün olan kategoride pencere silmeye izin vermez: `Giyim silinemez`, `İçinde 3 ürün var. Önce ürünlerin kategorisini değiştir.` Ürün pencere açıkken eklendiyse de aynısı yazar.
- Silinen kayıt formda açıksa form kapanır. Kayıt başka yerden silinmişse `Bu ürün artık yok` ya da `Bu kategori artık yok` yazar ve tablo yenilenir.
- Sayfadaki son ürün silinince son sayfaya gidilir.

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

## V16: sipariş iptali (yapılıyor)
Müşteri kargoya verilmemiş siparişini, yönetici her siparişi iptal eder. Yönetici, ürünlerin kaçının stoka döneceğini belirler. Yeni kütüphane ve yeni tablo yoktur, var olan tablolara sütun eklenir. Veritabanını sıfırlamak gerekmez.

### API
| İstek | Kim | Yanıt |
|---|---|---|
| `POST /api/orders/{id}/cancel`, gövde `{"reason": "other", "note": "Hediye olacaktı"}` | sahibi | `200`, siparişin son hali; iki alan da isteğe bağlı |
| `POST /api/admin/orders/{id}/cancel`, gövde aşağıda | yönetici | `200`, siparişin son hali |

Yöneticinin gövdesinde siparişteki her ürün bir kez bulunur. `restock`, stoka dönecek adettir:
```json
{"items": [
  {"product_id": 2, "restock": 1, "reason": "damaged"},
  {"product_id": 3, "restock": 1}
]}
```

| `reason`, müşteri | Sitede | `reason`, yönetici | Sitede |
|---|---|---|---|
| `changed_mind` | Vazgeçtim | `damaged` | Kırık ya da hasarlı |
| `wrong_product` | Yanlış ürün | `missing` | Eksik ya da kayıp |
| `wrong_address` | Yanlış adres | `used` | Kullanılmış |
| `other` | Diğer | `other` | Diğer |

- Yeni durum `cancelled`'dır (`İptal edildi`). Bütün sipariş yanıtlarına `cancelled_at` ve `cancelled_by` (`customer` ya da `admin`) eklenir; iptal edilmemiş siparişte ikisi de `null`'dur.
- Müşterinin nedeni ve notu (`cancel_reason`, `cancel_note`), ürünlerin dönen adedi, nedeni ve notu (kalemde `restocked`, `restock_reason`, `restock_note`) yalnızca `/api/admin/orders` yanıtlarındadır. Değer yoksa `null`'dur.
- `GET /api/admin/orders?status=cancelled` iptalleri süzer. `PUT .../status` ile `cancelled` yazılamaz.

| Hata | Yanıt |
|---|---|
| `reason` listede yok; `note` 200 karakterden uzun, `\u0000` içeriyor ya da `other` dışında bir nedenle gönderilmiş | `400` |
| Yönetici: bir ürün eksik, fazla ya da iki kez yazılmış; `restock` yok ya da 0 ile siparişteki adet arasında değil | `400` |
| Yönetici: `restock` adetten az ama `reason` yok; adete eşit ama `reason` var; `other` seçilmiş ama `note` boş | `400` |
| Sipariş yok; müşteri başkasının siparişini iptal ediyor | `404`, `order not found` |
| Müşteri kargoya verilmiş ya da teslim edilmiş siparişi iptal ediyor | `409`, `order has already been shipped` |
| Sipariş zaten iptal; iptal edilmiş siparişin durumu değiştiriliyor | `409`, `order is cancelled` |

### Kurallar
- İptal kesindir, geri alınamaz. Siparişin kalemleri, fiyatları, toplamı, teslimat bilgileri, kargo ve teslim tarihleri değişmez.
- Müşteri iptal edince bütün adetler stoka döner. Yönetici iptal edince yalnızca `restock` kadarı döner.
- İptal ve stok artışı tek işlemdir. Aynı istek iki kez gelirse stok bir kez artar. İptal ile kargoya verme aynı anda gelirse yalnızca önce gelen geçer.
- Ürün silinmişse stoku artmaz, iptal yine geçer: `restocked` `0` olur, o ürün için nedeni ve notu saklanmaz. Stok 1.000.000'u aşacaksa 1.000.000'da kalır.
- Yönetici kendi verdiği siparişi `Siparişlerim`'den iptal ederse müşteri sayılır.
- Notlar log'a yazılmaz.

### Siparişlerim
Pencere `frontend/design/14.jpeg`'e uyar. İptal edilen sipariş `7.jpeg`'in düzeninde kalır, kırmızı etiketi ve adımı `16.jpeg`'deki gibidir.

- `Sipariş alındı` durumundaki siparişin ayrıntısında `Siparişi iptal et` durur. Basınca onay penceresi açılır: `Sipariş #12 iptal edilsin mi?`, `Bu işlem geri alınamaz.`, isteğe bağlı neden listesi, `Vazgeç` ve `Siparişi iptal et`. `Diğer` seçilince isteğe bağlı kısa not kutusu çıkar.
- İptal edilen siparişte kırmızı `İptal edildi` etiketi vardır. Adım çizgisinde ulaşılan adımlar tarihleriyle kalır, sonuna `İptal edildi` ve tarihi gelir. Altında `Sen iptal ettin` ya da `Mağaza iptal etti` yazar.
- Sipariş bu arada kargoya verildiyse pencerede `Sipariş kargoya verildi, artık iptal edilemez` yazar ve sipariş yenilenir.

### Yönetim: Siparişler
Pencere `frontend/design/15.jpeg`'e, iptal edilen sipariş `16.jpeg`'e uyar.

- Süzgeçlere `İptal edildi` eklenir (`?durum=iptal`).
- Sipariş ayrıntısının altında kırmızı `Siparişi iptal et` durur; her durumda görünür, iptal edilmiş siparişte görünmez.
- Açılan pencerede her ürün için adı, adedi ve `Stoka uygun` adedi vardır. Kargoya verilmemiş siparişte bu alan dolu gelir (hepsi uygun), kargodaki ve teslim edilmiş siparişte boş gelir ve doldurmak zorunludur.
- Adet siparişten azsa `Neden uygun değil?` listesi çıkar, seçmek zorunludur. `Diğer` seçilince not da zorunludur. Eksik alanın altında Türkçe hata yazar ve istek gönderilmez.
- İptal edilen siparişte durum seçimi yoktur. Yerine kimin iptal ettiği, tarih, müşterinin nedeni ve notu, her ürünün stoka dönen adedi ve nedeni görünür. İptal sırasında silinmiş olan üründe `Ürün silinmiş, stoka dönmedi` yazar.
- Sipariş bu arada iptal edildiyse pencerede `Bu sipariş zaten iptal edilmiş` yazar ve sipariş yenilenir. Başka hatada yazılanlar kaybolmaz.

### Küçük düzeltme
Ana sayfadaki `Stok durumu anlık güncellenir` yazısı kaldırılır: sayfa kendiliğinden yenilenmez.

### Ne zaman biter
- Uçtan uca test: müşteri siparişini iptal eder, stok geri gelir; yönetici teslim edilmiş siparişi bir adedi kırık olarak iptal eder, yalnızca sağlam adetler stoka döner; müşteri `Mağaza iptal etti` yazısını görür, nedeni görmez.
- Aynı anda gelen iki iptal stoku bir kez artırır. Aynı anda gelen iptal ve kargoya vermeden yalnızca biri geçer.
- Müşteri yanıtlarının hiçbirinde stok nedeni ve not yoktur.
- V15 verisiyle sıfırlamadan açılır, eski siparişler değişmez.

### V16'da yok
Siparişin bir kısmını iptal etme, iptali geri alma, ayrı iade süreci, para iadesi, müşteriye bildirim, iptal nedenleri raporu, hangi yöneticinin iptal ettiği.

## Şimdilik yok
- Yönetimde birden fazla ürünü birlikte değiştirme, tabloyu sıralama ve kategoriye göre süzme, kaydedilmemiş form için uyarı, silineni geri getirme.
- Telefon ve tablet görünümü, karanlık tema.
- Ürün başına birden fazla fotoğraf, sitede elle kırpma ve döndürme, sürükleyip bırakma, sipariş anındaki fotoğrafı saklama.
- Ödeme ve `Ödendi` durumu, kargo ücreti ve takip numarası, müşteriye bildirim, sayfanın kendiliğinden yenilenmesi, indirim, başka para birimi, KDV'nin ayrı gösterilmesi.
- Sepette stok ayırma, az stok uyarısı, stok geçmişi.
- Müşteri için sıralama seçimi, fiyat ve stok filtresi, sayfa boyunu değiştirme, yazım hatasını düzeltme, arama önerisi, müşterinin siparişlerini süzmesi ya da sayfalaması, siparişlerde kullanıcı adıyla arama.
- Alt kategoriler, kategori fotoğrafı, elle sıralama, ürün sayfasında kategori adı.
- E-posta, parola sıfırlama, Google ile giriş (eklenirse pencerede açılamaz, yönlendirme ister), token iptali, art arda yanlış giriş denemesini sınırlama.
- Durumu kimin değiştirdiğinin ve eski tarihlerin saklanması.
- Kayıtlı adresler, adres doğrulama, il ve ilçe listesi, sipariş verildikten sonra adres değiştirme, ayrı fatura adresi.
- Canlıya alma, CI.

**Canlıya almadan önce:** HTTPS, yanlış giriş denemelerini sınırlama, kendi yönetici parolan, Keycloak'ın canlı ortam ayarı, parolayla token almanın kapatılması.
