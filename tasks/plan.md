# Teknik kararlar

Koda bakınca nedeni anlaşılmayan kararlar. Yeni sürümün planı da buraya yazılır. Ne yapıldığı `SPEC.md`'de.

## Ürün
- Silme önce ürün satırını kilitler, sonra ürünü sepetlerden çıkarır. `ON DELETE CASCADE` kullanılmadı, çünkü GORM var olan foreign key'i değiştirmez.
- Ürün silinirken sepete eklenirse veritabanı foreign key hatası verir; `AddItem` bunu `404`'e çevirir.

## Sepet
- Ürün ekleme tek SQL komutudur: aynı anda gelen iki ekleme birbirini ezmez, adet 100'ü geçecekse hiçbir şey yazılmaz.
- Ad, fiyat ve toplam saklanmaz, okurken hesaplanır.

## Sipariş
- Kullanıcı satırı kilitlenir, sipariş `DELETE ... RETURNING` ile sepetten çıkan satırlardan kurulur. Böylece aynı sepetten iki sipariş çıkmaz, o sırada değişen adet kaybolmaz.
- `order_items`, `products`'a foreign key ile bağlı değildir; yoksa sipariş verilmiş ürün silinemezdi.

## Testler
- Bütün testler aynı veritabanını paylaşır: her test kendi kullanıcısını ekler, eklediği ürünü siler, değiştirdiğini geri koyar.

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

## V9 planı: stok
Kurallar `SPEC.md`'nin "V9: Stok" bölümünde. Yeni route, tablo ve dış kütüphane yok. Belgeler görevinde bu bölüm yukarıdaki bölümlere işlenir.

- **Sütun:** `products.stock`, `not null`, `default:100`, `check: stock BETWEEN 0 AND 1000000`. GORM var olan tabloya sütunu varsayılanla ekler, eski satırlar 100 alır; V8 veritabanı açılır. Yeni ürünlerin stoku her zaman açıkça yazılır, varsayılan yalnızca eski satırlar içindir.
- **Gövdede eksik stok:** `Stock *int` ile okunur. `int` olsaydı eksik alan `0` olur, `400` yerine tükenmiş ürün eklenirdi. `1.5` ya da `"5"` zaten JSON okunurken `400` alır.
- **JSON:** `store.Product`'ta `Stock` JSON'a yazılmaz, `InStock` her zaman yazılır. Adet, yalnızca yönetici yanıtında doldurulan ayrı bir alanla (`*int`, `omitempty`) yazılır. Böylece müşteriye adet giden bir yol kalmaz ve yöneticiye `0` adet de görünür.
- **Ürün okurken token:** `Authorization` başlığı yoksa istek token'sızdır. Başlık varsa, ne yazarsa yazsın, `readUser`'dan geçer: bozuksa `401`, anahtar yoksa `503`. Ürün okuma `WithUser` ile kaydedilmez, handler'ın içinde çağrılır.
- **Sepet:** Ekleme yine tek SQL komutudur; koşula ürünün stoku da girer (`<= stock` ve `<= 100`). Hiçbir satır yazılmazsa nedeni ürün yeniden okunarak bulunur: ürün yok `404`, 100 sınırı `400`, stok `409`. Adeti değiştirme de stoku aynı komutta kontrol eder.
- **Sipariş:** Kullanıcı kilidinden sonra, sepetteki ürünlerin satırları numara sırasıyla `FOR UPDATE` kilitlenir. Sıra sabit olduğu için aynı ürünleri alan iki müşteri birbirini kilitlemez (deadlock). Sonra stok kontrol edilir; yetmeyen varsa ilk yetmeyenin adıyla `409`, işlem geri alınır. Yetiyorsa stok düşülür, sipariş eskisi gibi kaydedilir. Hepsi tek işlemdir.
- **Hata tipi:** `store.OutOfStockError{Name}`; handler `errors.As` ile `409`'a çevirir. Mesajda yalnızca ad vardır.
- **Testler:** Stoğu değiştiren test, ürünü kendisi ekler ve siler; paylaşılan örnek ürünlerin stoku değişmez. Son adet için aynı anda 20 sipariş gönderilir: tam biri `201`, stok `0`.
