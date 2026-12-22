# Teknik kararlar

Koda bakınca nedeni anlaşılmayan kararlar. Yeni sürümün planı da buraya yazılır. Ne yapıldığı `SPEC.md`'de.

## Ürün
- Silme önce ürün satırını kilitler, sonra ürünü sepetlerden çıkarır. `ON DELETE CASCADE` kullanılmadı, çünkü GORM var olan foreign key'i değiştirmez.
- Ürün silinirken sepete eklenirse veritabanı foreign key hatası verir; `AddItem` bunu `404`'e çevirir.
- `stock` sütununun `default:100`'ü yalnızca V9'dan önceki satırlar içindir: GORM sütunu eklerken eski satırlara bunu yazar. Ürün ekleme düz SQL'dir, çünkü GORM sıfır stoku `INSERT`'e koymaz, `Select` ile bile, ve veritabanı 100 yazar.
- Stok, JSON'a hiç yazılmayan `Stock` alanındadır. Adet yalnızca yöneticiye, ayrı `StockForAdmin` alanıyla (`*int`, `omitempty`) gider; böylece yanlışlıkla müşteriye adet giden bir yol yoktur, yöneticiye `0` da görünür.
- Gövdedeki stok `*int` ile okunur: eksik alan `0` sayılsaydı `400` yerine tükenmiş ürün eklenirdi.
- Ürün okurken `Authorization` başlığı yoksa istek token'sızdır; varsa, boş bile olsa, doğrulanır.

## Kategori
- `name_key`, adın Türkçe kurala göre küçük harflisidir (Go'da `unicode.TurkishCase`) ve benzersizdir. PostgreSQL'in `lower()`'ı kullanılmaz: sonucu sunucunun dil ayarına bağlıdır, `İ` ve `I` için yanlış olabilir. Aynı anda gelen iki eklemeyi bu benzersizlik ayırır.
- Dolu kategoriyi silmeyi ve olmayan kategoriye ürün bağlamayı foreign key reddeder; store hatayı `409` ya da `404`'e çevirir. Önceden bakıp sonra yazmak, aynı anda gelen isteklerde ürünü sahipsiz bırakabilirdi.
- Gövdedeki `category_id` `json.RawMessage` ile okunur: alanın hiç yazılmaması ile `null` ancak böyle ayrılır.
- Örnek kategoriler önce adlarıyla aranır, yalnızca yoksa eklenir: bütün ürünleri silinmiş ama kategorileri duran bir mağaza yeniden açılabilsin.
- Arayüz düğmeleri yüklenen ürünlerden çıkarır, `GET /api/categories` istemez: boş kategori kendiliğinden görünmez, ikinci bir istek hata veremez. Düğmeler bağlantıdır; geri tuşu ve paylaşma ek kod istemez.

## Sepet
- Ürün ekleme tek SQL komutudur ve koşulunda hem 100 sınırı hem stok vardır: aynı anda gelen iki ekleme birbirini ezmez, birlikte stoku geçemez. Hiçbir şey yazılmazsa nedeni sonradan okunur (ürün yok, 100 sınırı, stok), API'nin hata sırasıyla.
- Ad, fiyat ve toplam saklanmaz, okurken hesaplanır.

## Sipariş
- Kullanıcı satırı kilitlenir, sipariş `DELETE ... RETURNING` ile sepetten çıkan satırlardan kurulur. Böylece aynı sepetten iki sipariş çıkmaz, o sırada değişen adet kaybolmaz.
- `order_items`, `products`'a foreign key ile bağlı değildir; yoksa sipariş verilmiş ürün silinemezdi.
- Sepetteki ürünler, sepet satırlarından önce ve numara sırasıyla kilitlenir. Ürün silme de önce ürünü sonra sepet satırlarını kilitler; sıra aynı olmazsa ikisi birbirini bekleyip kalırdı (deadlock). `FOR NO KEY UPDATE`, ürünü sepete eklemeyi bekletmez. Kilitten sonra sepete eklenen ürün sepetten çıkınca kilitlenir.
- Stok yetmezse hata işlemin içinden döner, geri alma sepeti de geri koyar.
- `GET /api/orders` iki sorgudur: kullanıcının siparişleri (`id DESC`), sonra hepsinin kalemleri tek seferde. Sipariş başına ayrı sorgu atılmaz. Boş liste `null` değil `[]` döner.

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
- Klasörler: `src/pages/` (sayfalar), `src/components/` (`ui/` shadcn'den gelir), `src/lib/` (`api.ts`, `auth.ts`), `src/assets/` (fotoğraflar), `e2e/`.
- API'ye yalnızca `api.ts` gider: token'ı ekler, hatayı durum koduyla taşır. Türkçe karşılıklar tek yerdedir. Stok hatasında ürünün adı `not enough stock: ` sonrasından alınır.
- Sunucudan gelen veri için ayrı bir kütüphane yok; menüdeki adet ve sepet sayfası aynı sepeti bir React context'inden okur. Sepeti değiştiren her istek yeni sepeti döndürdüğü için yeniden okumak gerekmez.
- Sepet istekleri sırayla gider (`cart.tsx`): yanıtlar karışıp eski sepet yenisinin yerine geçmesin.
- `Siparişi ver`'e basmak adet alanından da çıkarır, bu da sepeti değiştirir. Basıldığı andaki sepet değiştiyse sipariş gönderilmez: müşteri önce yeni toplamı ya da hatayı görür.
- Ürün fotoğrafları `design/1.jpeg`'den kırpılır.
- Kontrol komutları: `npm test`, `npm run build` (içinde `tsc`), `npm run e2e`. Sürümler `package-lock.json` ile sabitlenir.

## Arayüzde giriş
- `keycloak-js`, PKCE `S256`. Açılışta `check-sso`, gizli bir iframe'deki `silent-check-sso.html` ile yapılır: Keycloak oturumu açıksa sayfa yönlenmeden token gelir. Bu yüzden nginx kendi sayfamızı iframe'de açmayı yasaklamaz.
- Her istekten önce `updateToken` çağrılır; yenileme başarısızsa giriş istenir.
- Keycloak'a ulaşılamasa da ürünler görünür; yalnızca giriş hata verir.
- Girişten önce sepete eklenecek ürün bellekte bekler; sayfa değişmediği için `sessionStorage` gerekmez. Eklemeden önce silinir, böylece iki kez eklenmez. Pencere kapatılırsa vazgeçilmiş sayılır.
- Giriş penceresi, `loginUrl()` adresini açan bir iframe'dir (`LoginDialog.tsx`). Keycloak bitince iframe'i `silent-check-sso.html`'e yollar, o da sayfaya haber verir; sayfa kodu kullanmaz, `refresh()` ile açılmış oturumdan kendi token'ını alır. Yalnızca o iframe'den ve kendi adresimizden gelen haber kabul edilir. Keycloak `X-Frame-Options: SAMEORIGIN` verdiği için bu, yalnızca aynı adresten sunulunca çalışır.
- `keycloak-js`, kapalı bir Keycloak'ı 10 saniye bekler. Bu yüzden önce `/auth/realms/vibe-shop` istenir.
- Keycloak sayfalarının görünümü `keycloak/theme/` içindedir: hazır `keycloak.v2` temasının üstüne tek bir CSS dosyası, sitenin yazı tipi (Inter) ve Türkçe metinler (`messages_tr.properties`, yalnızca müşterinin gördükleri). HTML şablonu kopyalanmaz, sürüm yükseltmek kolay kalır. Sitenin renkleri ya da buton boyu değişirse bu CSS de değişir.

## Docker
- `web` servisi iki aşamalıdır: Node ile derleme, nginx ile sunma. Bilinmeyen adresler `index.html`'e düşer, `/api` `api:8080`'e gider.
- Keycloak sitenin adresinden, `/auth` altından sunulur (`KC_HTTP_RELATIVE_PATH`, `KC_HOSTNAME`). Böylece adres ayarı gerekmez, sessiz yenileme de üçüncü taraf çerez kısıtlarına takılmaz. Token'daki veren adresi `localhost:3000/auth/...` olur; API anahtarları doğrudan Keycloak'tan okur. nginx yalnızca `/auth/realms` ve `/auth/resources`'ı iletir, panel dışarıda kalır (`KC_HOSTNAME_ADMIN`).
- Vite da 3000 portunu kullanır. Böylece Keycloak'ta tek dönüş adresi yeter; `web` konteyneri ile aynı anda açılmaz.
- `vibe-shop-web` istemcisinin dönüş adresi `WEB_PORT` ile ayar dosyasına ilk açılışta yerleşir. Port sonradan değişirse adres panelden de değiştirilir.
- API hedefi (`vibe-shop-api`) yeni istemciye de eklenir; yoksa API token'ı reddeder.

## V12 planı: arama ve sayfalama
Kurallar `SPEC.md`'nin V12 bölümünde, görevler `todo.md`'de. Sürüm bitince kalıcı kararlar yukarıdaki başlıklara taşınır.

**Sıra:** sayfalı API → arama API'si → sitede sayfalar → sitede arama → uçtan uca test ve belgeler. Yeni tablo, sütun, route ve kütüphane gerekmez.

### API
- Arama, ad ile aranan yazıyı aynı SQL ifadesinden geçirir: önce `translate(...)` Türkçe ve şapkalı harfleri sade harfe çevirir (`İ`, `I` ve `ı` → `i`), sonra `lower()`. Türkçe harfler `lower()`'dan önce çevrildiği için sonuç veritabanının dil ayarına bağlı kalmaz. Ayrı bir arama sütunu tutulmaz: eski ürünler kendiliğinden aranır, ad değişince güncellenecek ikinci bir değer olmaz.
- Eşleşme `strpos(...) > 0` iledir, `LIKE` değil: `%` ve `_` için kaçış gerekmez.
- İndeks eklenmez. Bu ifade 10.000 adda yaklaşık 21 ms sürdü (hazır veriyle ön deneme); Görev 45'te gerçek tabloyla ölçülür. 200 ms'yi geçerse durup kullanıcıya sorulur.
- Sıra ve sayfa `id DESC`, `LIMIT 12 OFFSET`. `total` ayrı sorgudur: tek sorguda sayılsaydı son sayfadan sonrası hiç satır döndürmez, toplam bilinmezdi.
- `page` çok büyük bir sayı olabilir. `OFFSET` hesabı taşmasın diye sayfa `page_count`'tan büyükse ürün sorgusu hiç atılmaz.
- `product_count` yalnızca kategori listesindedir; ürünün içindeki `category` değişmez.
- Testlerin bütün ürünleri karşılaştırdığı yerler ilk sayfayı okur: örnek ürünler üç tanedir. Beklenen sıra tersine döner.

### Arayüz
- Tek doğru kaynak adrestir: `ara`, `kategori`, `sayfa`. Kutu yalnızca henüz aranmamış yazıyı tutar; adres geri tuşuyla değişince kutu da değişir.
- Yazarken adres `replace` ile, kategori ve sayfa seçiminde yeni kayıtla değişir.
- `useLoad`, yeni yanıt gelene kadar önceki veriyi de verir. Geç gelen eski yanıtı zaten yok sayar.
- Kategoriler ve ürünler aynı anda istenir. API kategori için `404` verirse site ürünleri kategorisiz yeniden ister; boş kategori, kategoriler gelince anlaşılır ve aynı şekilde `Tümü`'ne döner.
- `sayfa`, `page_count`'tan büyükse adres son sayfayla değiştirilir ve o sayfa istenir.
- Arama kutusu ve sayfa düğmelerinin tasarım görseli yoktur; sitenin var olan buton ve alan görünümü kullanılır.

### Riskler
| Risk | Önlem |
|---|---|
| Yanıtın biçimi değişince site bozulur | Site aynı görevde (44) yeni biçime geçer |
| Sayfalar arasında gezerken ürün eklenir, bir ürün iki sayfada görünür | Kabul edilir: mağaza küçük, yenileyince düzelir |
| Yazma, geri tuşu ve bekleme süresi birbirini ezer | Vitest'te sahte saatle, ayrıca gerçek tarayıcıda denenir |
