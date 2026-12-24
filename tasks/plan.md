# Teknik kararlar

Koda bakınca nedeni anlaşılmayan kararlar. Yeni sürümün planı da buraya yazılır. Ne yapıldığı `SPEC.md`'de.

## Ürün
- Silme önce ürün satırını kilitler, sonra ürünü sepetlerden çıkarır. `ON DELETE CASCADE` kullanılmadı, çünkü GORM var olan foreign key'i değiştirmez.
- Ürün silinirken sepete eklenirse veritabanı foreign key hatası verir; `AddItem` bunu `404`'e çevirir.
- `stock` sütununun `default:100`'ü yalnızca V9'dan önceki satırlar içindir: GORM sütunu eklerken eski satırlara bunu yazar. Ürün ekleme düz SQL'dir, çünkü GORM sıfır stoku `INSERT`'e koymaz, `Select` ile bile, ve veritabanı 100 yazar.
- Stok, JSON'a hiç yazılmayan `Stock` alanındadır. Adet yalnızca yöneticiye, ayrı `StockForAdmin` alanıyla (`*int`, `omitempty`) gider; böylece yanlışlıkla müşteriye adet giden bir yol yoktur, yöneticiye `0` da görünür.
- Gövdedeki stok `*int` ile okunur: eksik alan `0` sayılsaydı `400` yerine tükenmiş ürün eklenirdi.
- `expected_stock`, `UPDATE ... WHERE id = ? AND stock = ?` ile kontrol edilir. Sipariş aynı anda satırı kilitlemişse `UPDATE` bekler ve koşula yeni stokla yeniden bakar; ayrı kilit gerekmez. Hiçbir satır değişmediyse nedeni sonradan okunur, API'nin hata sırasıyla.
- `409` yeni stoku söylemez. Site ürünü yeniden okur: stok o arada bir daha değişmiş olabilir ve form ürünün son halini ister.
- Ürün okurken `Authorization` başlığı yoksa istek token'sızdır; varsa, boş bile olsa, doğrulanır.

## Fotoğraf
- `product_photos` ayrı tablodur: ürün sorguları dosyayı yanlışlıkla okuyamaz. 10.000 fotoğrafla ürün listesi V14'teki hızındadır (`test-log.md`, Görev 65).
- Ürün silinince fotoğrafı `ON DELETE CASCADE` siler. Sepetteki engel burada yoktur: tablo yeni olduğu için GORM kuralı baştan ekledi.
- `v`, içeriğin SHA-256 özetinin başıdır. Adresler, ürünler ya da kalemler okunduktan sonra tek ek sorguyla bulunur; üçü de aynı fonksiyonu kullanır. Sipariş verirken bu sorgu işlemin içindedir: sipariş kaydolup yanıtı hata olmasın.
- `immutable` yalnızca adresteki `v` bugünküyse verilir. Yoksa, tam değişirken gelen istek yeni fotoğrafı eski adresle bir yıl saklatırdı.
- Tür `http.DetectContentType` ile bulunur, dosyanın tamamı çözülmez: Go'nun standart kütüphanesinde WebP yoktur. Başı doğru, gerisi bozuk dosya kabul edilir, sitede gri kutu görünür.
- Tablo ve var olan mağazanın üç fotoğrafı aynı işlemde yazılır: yarıda kesilirse tablo da oluşmaz, sonraki açılış yeniden dener. "Bir kez" kuralı tablonun yokluğuna bakar. Fotoğraflar `go:embed` ile programın içindedir.
- nginx'in gövde sınırı da 1 MB'tır: site adresinden gönderilen daha büyük dosya API'ye ulaşmadan `413` alır. Site bu boyu göndermez.

## Arama ve sayfalama
- Ad ile aranan yazı aynı SQL ifadesinden geçer: `translate(...)` Türkçe ve şapkalı harfleri sade harfe çevirir (`İ`, `I` ve `ı` → `i`), sonra `lower()`. Türkçe harfler `lower()`'dan önce çevrildiği için sonuç veritabanının dil ayarına bağlı kalmaz. Ayrı arama sütunu yoktur: eski ürünler kendiliğinden aranır, güncellenecek ikinci bir değer olmaz.
- Eşleşme `strpos(...) > 0` iledir, `LIKE` değil: `%` ve `_` için kaçış gerekmez.
- İndeks yoktur: 10.000 üründe en yavaş arama 35 ms sürdü (`test-log.md`, Görev 45).
- `total` ayrı sorgudur: tek sorguda sayılsaydı son sayfadan sonrası satır döndürmez, toplam bilinmezdi. `page` sayfa sayısından büyükse ürün sorgusu atılmaz; çok büyük bir sayı `OFFSET`'i de taşırmaz.
- Yöneticinin sayıları tek sorgudadır: `COUNT(*) FILTER (WHERE stock > 0)`. `total` de seçili süzgeçten bu sayılarla bulunur. Müşterinin sorgusu değişmez; `stock_counts` yalnızca yönetici isteğinde dolan ayrı bir alandır.
- `stock` süzgecinin yetkisi değerinden önce kontrol edilir: token'sız `401`, müşteri `403`, sonra yanlış değer `400`.
- Gezerken yeni ürün eklenirse bir ürün iki sayfada görünebilir; yenileyince düzelir.
- Arayüzde tek doğru kaynak adrestir. Kutu (`SearchBox.tsx`) yalnızca henüz aranmamış yazıyı tutar; adres geri tuşuyla ya da bağlantıyla değişince kutu da değişir.
- Kategoriler ve ürünler aynı anda istenir. Adresteki kategori yoksa ya da boşsa ürünler kategorisiz yeniden istenir.

## Kategori
- `name_key`, adın Türkçe kurala göre küçük harflisidir (Go'da `unicode.TurkishCase`) ve benzersizdir. PostgreSQL'in `lower()`'ı kullanılmaz: sonucu sunucunun dil ayarına bağlıdır, `İ` ve `I` için yanlış olabilir. Aynı anda gelen iki eklemeyi bu benzersizlik ayırır.
- Dolu kategoriyi silmeyi ve olmayan kategoriye ürün bağlamayı foreign key reddeder; store hatayı `409` ya da `404`'e çevirir. Önceden bakıp sonra yazmak, aynı anda gelen isteklerde ürünü sahipsiz bırakabilirdi.
- Gövdedeki `category_id` `json.RawMessage` ile okunur: alanın hiç yazılmaması ile `null` ancak böyle ayrılır.
- Örnek kategoriler önce adlarıyla aranır, yalnızca yoksa eklenir: bütün ürünleri silinmiş ama kategorileri duran bir mağaza yeniden açılabilsin.
- Site boş kategorileri `product_count` ile gizler; bu alan yalnızca kategori listesindedir. Düğmeler bağlantıdır: geri tuşu ve paylaşma ek kod istemez.

## Sepet
- Ürün ekleme tek SQL komutudur ve koşulunda hem 100 sınırı hem stok vardır: aynı anda gelen iki ekleme birbirini ezmez, birlikte stoku geçemez. Hiçbir şey yazılmazsa nedeni sonradan okunur (ürün yok, 100 sınırı, stok), API'nin hata sırasıyla.
- Ad, fiyat ve toplam saklanmaz, okurken hesaplanır.

## Sipariş
- Kullanıcı satırı kilitlenir, sipariş `DELETE ... RETURNING` ile sepetten çıkan satırlardan kurulur. Böylece aynı sepetten iki sipariş çıkmaz, o sırada değişen adet kaybolmaz.
- `order_items`, `products`'a foreign key ile bağlı değildir; yoksa sipariş verilmiş ürün silinemezdi.
- Sepetteki ürünler, sepet satırlarından önce ve numara sırasıyla kilitlenir. Ürün silme de önce ürünü sonra sepet satırlarını kilitler; sıra aynı olmazsa ikisi birbirini bekleyip kalırdı (deadlock). `FOR NO KEY UPDATE`, ürünü sepete eklemeyi bekletmez. Kilitten sonra sepete eklenen ürün sepetten çıkınca kilitlenir.
- Stok yetmezse hata işlemin içinden döner, geri alma sepeti de geri koyar.
- `GET /api/orders` iki sorgudur: kullanıcının siparişleri (`id DESC`), sonra hepsinin kalemleri tek seferde. Sipariş başına ayrı sorgu atılmaz. Boş liste `null` değil `[]` döner.
- Durum ve iki tarih tek `UPDATE` ile yazılır, var olan tarih `COALESCE` ile korunur: aynı anda gelen iki değişiklikte tarihler durumla çelişmez, aynı durumu yeniden yazmak kendiliğinden etkisizdir.
- `status` sütunu `NOT NULL DEFAULT 'received'`'dır; GORM sütunu eklerken eski siparişlere bunu yazar.
- Teslimat, `orders`'ta boş olabilen beş sütundur ve kodda tek bir `*Delivery` alanıdır. GORM beşi de boşken alanı `nil` bırakır, yanıtta `null` olur.
- Teslimat, sepet kilitlenmeden önce handler'da denetlenir: hatalı istek hiçbir şeyi kilitlemez.
- Yönetici yanıtı ayrı bir türdür (`AdminOrder`: sipariş ve `customer`). Müşteri yanıtına yanlışlıkla müşteri bilgisi düşmez, ürün stokundaki gibi.

## Sipariş iptali
- İptal `orders`'a dört (`cancelled_at`, `cancelled_by`, `cancel_reason`, `cancel_note`), `order_items`'a üç sütun ekler (`restocked`, `restock_reason`, `restock_note`). Hepsi boş olabilir; eski siparişlerde boş kalır.
- Neden, not ve dönen adet `Order`'da JSON'a hiç yazılmaz, yalnızca `AdminOrder` taşır. Müşteri bilgisindeki gibi: yanlışlıkla müşteriye giden bir yol yoktur.
- İki iptal aynı store fonksiyonunu kullanır: önce sipariş satırı kilitlenir, sonra durumu denetlenir, sonra ürünler numara sırasıyla kilitlenip stok artırılır. İkinci iptal kilidi bekler ve `cancelled` durumunu görür. Sipariş verme var olan sipariş satırını, ürün silme sipariş satırını kilitlemez; bu yüzden birbirini bekleyip kalma olmaz.
- `SetOrderStatus`'un `UPDATE`'ine `status <> 'cancelled'` koşulu eklenir. Hiçbir satır değişmediyse nedeni sonradan okunur (`404` ya da `409`).
- Durum listesi ikiye ayrılır: siparişin sırayla geçtiği üç durum (`PUT` ve sitedeki seçim) ve süzgecin kabul ettiği dört durum.
- Yöneticinin gövdesi iki yerde denetlenir. Siparişi okumadan bilinenler (neden adı, not) handler'da; ürünlerin siparişle eşleşmesi ve adet sınırı işlemin içinde. Bu yüzden olmayan siparişte `404`, iptal edilmişte `409`, adet hatasından önce gelir.
- `restock` `*int` ile okunur: eksik alan `0` sayılsaydı stok sessizce dönmezdi.
- `restocked` `0` ve nedeni boşsa ürün iptal sırasında silinmiş demektir; başka hiçbir geçerli istek bu ikisini birlikte bırakmaz.

## Veritabanı
- Veritabanına en çok 25 bağlantı açılır (`maxConnections`), PostgreSQL'in sınırı 100'dür. Fazla istek boş bağlantı bekler. İşlem (transaction) içinde yalnızca `tx` kullanılır: `db` ikinci bir bağlantı ister ve hepsi doluyken istekler birbirini bekleyip kalır.
- `orders.user_id`, `cart_items.product_id` ve `products.category_id` indekslidir: birincisi sipariş listesi, diğerleri ürün ve kategori silme içindir. GORM indeksleri ve yeni foreign key'i var olan tabloya da ekler.

## Testler
- Bütün testler aynı veritabanını paylaşır: her test kendi kullanıcısını ekler, eklediği ürünü siler, değiştirdiğini geri koyar. `newUser`, testin sonunda örnek ürünlerin stokunu 100'e geri çeker.
- Stok testleri kendi ürününü ekler; son adet için aynı anda 20 sipariş, aynı ürünler için ters sırayla 10 sipariş gönderilir.
- Uçtan uca test (`e2e/`) kendi Compose projesini (`vibe-shop-e2e`) kendi portlarıyla açar, sonunda yalnızca onu siler. `.env` yerine `.env.example` okur, böylece kişisel ayarlar sonucu değiştirmez.

## Kullanıcılar
- `carts` tablosu yoktur, `cart_items` doğrudan `user_id`'ye bağlıdır. Böylece kişi başına ikinci bir sepet oluşamaz.
- Kullanıcı önce Keycloak kimliğiyle okunur, yoksa `ON CONFLICT DO NOTHING` ile eklenip yeniden okunur. Aynı anda gelen iki ilk isteği veritabanındaki benzersizlik kuralı ayırır.
- GORM'un log'u kapalıdır: başarısız SQL'i değerleriyle yazar. `ParameterizedQueries` ayarı `Raw(...).Scan(...)` sorgularında işlemez.
- Sunucu eski bir sütun (`cart_items.cart_id`, `users.password_hash`) bulursa açılmaz. Kontrol olmazsa GORM eski tabloya sütun ekler, sunucu açılır ama kullanıcı eklenemez.
- Kullanıcı adı yalnızca token'daki değer farklıysa yazılır; her istekte `UPDATE` atılmaz. Token'da ad yoksa eskisi kalır. Sütun benzersiz değildir: Keycloak sıfırlanınca aynı ad başka bir kimlikle gelebilir.

## Keycloak
- Ayar dosyası `--import-realm` ile yüklenir. Keycloak alan zaten varsa yüklemeyi atlar; dosyadaki değişiklik ancak sıfırlayınca uygulanır.
- Yönetici adı ve parolası dosyaya ham metin olarak yerleşir, bu yüzden `"` ve `\` dosyayı bozar. `$` ise Keycloak'ın kendi ayar değişkenleriyle karışır.
- Dosyada istemci kapsamı (client scope) tanımlanmaz: tanımlanırsa hazır kapsamlar gelmez ve token'da kullanıcı kimliği (`sub`) çıkmayabilir.
- Keycloak geliştirme modunda (`start-dev`) ve kendi dosya veritabanıyla çalışır; bizim PostgreSQL'i paylaşmaz.
- Token'daki veren adresi `KC_HOSTNAME` ile sabitlenir. API, Docker içinde Keycloak'a başka adresten ulaşır; `KEYCLOAK_ISSUER` ve `KEYCLOAK_KEYS_URL` bu yüzden ayrıdır.
- Hedef kontrolü için istemci, token'a `vibe-shop-api` değerini ekler.
- Rol `realm_access.roles` listesinden okunur. Keycloak panelinin yöneticisi ayrı bir alandadır (`master`), token'ı API'de geçmez.
- Anahtarlar ilk token geldiğinde indirilir, arka planda çalışan iş yoktur. İndirme 5 saniyede zaman aşımına uğrar, 10 saniye sınırı başarısız denemeler için de geçerlidir. Bilinen anahtarla gelen istek indirmeyi beklemez.
- Yalnızca imza için olan RSA anahtarları alınır; Keycloak aynı listede şifreleme anahtarı da yayınlar.
- Elimizde anahtar varken tanınmayan anahtarla imzalı token `401` alır, o sırada Keycloak'a ulaşılamasa bile.

## Arayüz
- Klasörler: `src/pages/` (sayfalar), `src/components/` (`ui/` shadcn'den gelir), `src/lib/` (`api.ts`, `auth.ts`), `src/assets/` (tanıtım alanının görselleri), `e2e/`.
- API'ye yalnızca `api.ts` gider: token'ı ekler, hatayı durum koduyla taşır. Türkçe karşılıklar tek yerdedir. Stok hatasında ürünün adı `not enough stock: ` sonrasından alınır.
- Sunucudan gelen veri için ayrı bir kütüphane yok; menüdeki adet ve sepet sayfası aynı sepeti bir React context'inden okur. Sepeti değiştiren her istek yeni sepeti döndürdüğü için yeniden okumak gerekmez.
- Sepet istekleri sırayla gider (`cart.tsx`): yanıtlar karışıp eski sepet yenisinin yerine geçmesin.
- `Siparişi ver`'e basmak adet alanından da çıkarır, bu da sepeti değiştirir. Basıldığı andaki sepet değiştiyse sipariş gönderilmez: müşteri önce yeni toplamı ya da hatayı görür.
- Tanıtım alanının ve örnek ürünlerin görselleri `design/1.jpeg`'den kırpılmıştır.
- Ürün fotoğrafı sıradan bir `<img>`'dir, `api.ts`'ten geçmez: herkese açıktır, token istemez, tarayıcı kendisi saklar.
- Fotoğrafı `src/lib/photo.ts` küçültür: `createImageBitmap` (telefonun yan çevirme bilgisini uygular), beyaz zeminli `canvas`, JPEG. Sonuç 1 MB'ı geçerse kalite düşürülür. Vitest'in ortamında `canvas` yoktur, orada taklit edilir; gerçeğini uçtan uca test dener.
- Fotoğraf açılırken `Kaydet` beklenir, yoksa seçim sessizce dışarıda kalırdı. Ürün kaydedilince form hemen onun numarasını alır, fotoğraf sonra gider: yeniden `Kaydet` ekleme değil güncelleme olur.
- Kaldırırken gelen `photo not found` başarı sayılır: istenen zaten olmuştur.
- Kontrol komutları: `npm test`, `npm run build` (içinde `tsc`), `npm run e2e`. Sürümler `package-lock.json` ile sabitlenir.
- Formun içeriği `CartPage`'in kendisinde durur, sepet içeriğinde değil: sepet yeniden okunurken o parça sayfadan kalkabilir ve yazılanlar silinirdi.
- Alan kuralları ve telefonun gösterimi tek yerdedir (`src/lib/delivery.ts`). Asıl kontrolü API yapar.
- Durumun adı, rengi ve adım çizgisi ortak bileşenlerdir; müşteri sayfasında yatay (dört adım varsa dikey), yönetici sayfasında dikey çizilir.
- Liste siparişlerin tamamını getirir, ayrıntı için ikinci istek yoktur. Süzgeç ya da sayfa değişince yeni listenin ilk siparişi seçilir; kaydedince seçim yerinde kalır, ayrıntı `PUT` yanıtından, tablo listeyi yeniden okuyarak yenilenir.
- Yönetim sayfalarının tablosu, formu, alanları ve silme penceresi ortaktır (`AdminTable`, `EditPanel`, `Field`, `DeleteDialog`).
- Yönetim formu, yeni ürün numara alınca da aynı `key` ile kalır; böylece `Kaydedildi` yazısı ve odak kaybolmaz. Kaydederken başka ürün açıldıysa gelen yanıt onun yerine geçmez.
- Yeni ürün en başa eklendiği için bulunulan sayfada görünmeyebilir; form açık kaldığından eklendiği yine bellidir.
- Fiyat metin olarak işlenir (`src/lib/price.ts`): yazım kontrol edilir, noktalar ve virgül atılıp kuruş tam sayı okunur, ondalıklı sayı hiç oluşmaz. Şüpheli yazım reddedilir. Kutunun ilk değeri `price_text`'ten gelir.
- Form alanları ve seçim düğmeleri tarayıcının kendi öğeleridir; yeni kütüphane gerekmez.

- İki iptal penceresi aynı kabuğu kullanır (`CancelDialog.tsx`): gönderme, hata ve "artık iptal edilemez" durumu oradadır, içini müşteri (`CancelOwnDialog`) ve yönetici (`CancelAnyDialog`) doldurur. Kayan bölüm `fieldset`'in dışındaki `div`'dir: Chromium'da `fieldset`'in kendisi kaymıyor.
- Sipariş bu arada değiştiyse son hali `GET /api/orders/{id}` ile okunur. Yönetici de bunu kullanır: sipariş süzgeçten çıkmış olabilir, listede bulunmaz. Bu yanıtta neden yoktur; sipariş listedeyse listeden gelir.

## Arayüzde giriş
- `keycloak-js`, PKCE `S256`. Açılışta `check-sso`, gizli bir iframe'deki `silent-check-sso.html` ile yapılır: Keycloak oturumu açıksa sayfa yönlenmeden token gelir. Bu yüzden nginx kendi sayfamızı iframe'de açmayı yasaklamaz.
- Her istekten önce `updateToken` çağrılır; yenileme başarısızsa giriş istenir.
- Keycloak'a ulaşılamasa da ürünler görünür; yalnızca giriş hata verir.
- Girişten önce sepete eklenecek ürün bellekte bekler; sayfa değişmediği için `sessionStorage` gerekmez. Eklemeden önce silinir, böylece iki kez eklenmez. Pencere kapatılırsa vazgeçilmiş sayılır.
- Giriş penceresi, `loginUrl()` adresini açan bir iframe'dir (`LoginDialog.tsx`). Keycloak bitince iframe'i `silent-check-sso.html`'e yollar, o da sayfaya haber verir; sayfa kodu kullanmaz, `refresh()` ile açılmış oturumdan kendi token'ını alır. Yalnızca o iframe'den ve kendi adresimizden gelen haber kabul edilir. Keycloak `X-Frame-Options: SAMEORIGIN` verdiği için bu, yalnızca aynı adresten sunulunca çalışır.
- `keycloak-js`, kapalı bir Keycloak'ı 10 saniye bekler. Bu yüzden önce `/auth/realms/vibe-shop` istenir.
- Keycloak sayfalarının görünümü `keycloak/theme/` içindedir: hazır `keycloak.v2` temasının üstüne tek bir CSS dosyası, sitenin yazı tipi (Inter) ve Türkçe metinler (`messages_tr.properties`, yalnızca müşterinin gördükleri). HTML şablonu kopyalanmaz, sürüm yükseltmek kolay kalır. Sitenin renkleri ya da buton boyu değişirse bu CSS de değişir.
- Rol, `auth.ts`'te `realm_access.roles`'tan okunur, `isAdmin` olarak verilir. Yönetim sayfası, mağazanın üst menüsü olmayan ayrı bir düzendir.

## Docker
- `web` servisi iki aşamalıdır: Node ile derleme, nginx ile sunma. Bilinmeyen adresler `index.html`'e düşer, `/api` `api:8080`'e gider.
- Keycloak sitenin adresinden, `/auth` altından sunulur (`KC_HTTP_RELATIVE_PATH`, `KC_HOSTNAME`). Böylece adres ayarı gerekmez, sessiz yenileme de üçüncü taraf çerez kısıtlarına takılmaz. Token'daki veren adresi `localhost:3000/auth/...` olur; API anahtarları doğrudan Keycloak'tan okur. nginx yalnızca `/auth/realms` ve `/auth/resources`'ı iletir, panel dışarıda kalır (`KC_HOSTNAME_ADMIN`).
- Vite da 3000 portunu kullanır. Böylece Keycloak'ta tek dönüş adresi yeter; `web` konteyneri ile aynı anda açılmaz.
- `vibe-shop-web` istemcisinin dönüş adresi `WEB_PORT` ile ayar dosyasına ilk açılışta yerleşir. Port sonradan değişirse adres panelden de değiştirilir.
- API hedefi (`vibe-shop-api`) yeni istemciye de eklenir; yoksa API token'ı reddeder.
