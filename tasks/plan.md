# Teknik kararlar

Koda bakınca nedeni anlaşılmayan kararlar. Yeni sürümün planı da buraya yazılır. Ne yapıldığı `SPEC.md`'de.

## Ürün
- Silme önce ürün satırını kilitler, sonra ürünü sepetlerden çıkarır. `ON DELETE CASCADE` kullanılmadı, çünkü GORM var olan foreign key'i değiştirmez.
- Ürün silinirken sepete eklenirse veritabanı foreign key hatası verir; `AddItem` bunu `404`'e çevirir.
- `stock` sütununun `default:100`'ü yalnızca V9'dan önceki satırlar içindir: GORM sütunu eklerken eski satırlara bunu yazar. Ürün ekleme düz SQL'dir, çünkü GORM sıfır stoku `INSERT`'e koymaz, `Select` ile bile, ve veritabanı 100 yazar.
- Stok, JSON'a hiç yazılmayan `Stock` alanındadır. Adet yalnızca yöneticiye, ayrı `StockForAdmin` alanıyla (`*int`, `omitempty`) gider; böylece yanlışlıkla müşteriye adet giden bir yol yoktur, yöneticiye `0` da görünür.
- Gövdedeki stok `*int` ile okunur: eksik alan `0` sayılsaydı `400` yerine tükenmiş ürün eklenirdi.
- Ürün okurken `Authorization` başlığı yoksa istek token'sızdır; varsa, boş bile olsa, doğrulanır.

## Sepet
- Ürün ekleme tek SQL komutudur ve koşulunda hem 100 sınırı hem stok vardır: aynı anda gelen iki ekleme birbirini ezmez, birlikte stoku geçemez. Hiçbir şey yazılmazsa nedeni sonradan okunur (ürün yok, 100 sınırı, stok), API'nin hata sırasıyla.
- Ad, fiyat ve toplam saklanmaz, okurken hesaplanır.

## Sipariş
- Kullanıcı satırı kilitlenir, sipariş `DELETE ... RETURNING` ile sepetten çıkan satırlardan kurulur. Böylece aynı sepetten iki sipariş çıkmaz, o sırada değişen adet kaybolmaz.
- `order_items`, `products`'a foreign key ile bağlı değildir; yoksa sipariş verilmiş ürün silinemezdi.
- Sepetteki ürünler, sepet satırlarından önce ve numara sırasıyla kilitlenir. Ürün silme de önce ürünü sonra sepet satırlarını kilitler; sıra aynı olmazsa ikisi birbirini bekleyip kalırdı (deadlock). `FOR NO KEY UPDATE`, ürünü sepete eklemeyi bekletmez. Kilitten sonra sepete eklenen ürün sepetten çıkınca kilitlenir.
- Stok yetmezse hata işlemin içinden döner, geri alma sepeti de geri koyar.

## Testler
- Bütün testler aynı veritabanını paylaşır: her test kendi kullanıcısını ekler, eklediği ürünü siler, değiştirdiğini geri koyar. `newUser`, testin sonunda örnek ürünlerin stokunu 100'e geri çeker.
- Stok testleri kendi ürününü ekler; son adet için aynı anda 20 sipariş, aynı ürünler için ters sırayla 10 sipariş gönderilir.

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

