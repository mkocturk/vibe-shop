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

## Giriş (V7)
- `carts` tablosu yoktur, `cart_items` doğrudan `user_id`'ye bağlıdır. Böylece kişi başına ikinci bir sepet oluşamaz.
- Token `HS256` ile imzalanır; içinde kullanıcı numarası, adı ve bitiş zamanı vardır. Doğrularken yalnızca `HS256` kabul edilir ve bitiş zamanı zorunludur.
- Her istekte kullanıcı numara ve adla veritabanından okunur, yetkisi token'dan alınmaz. Böylece sıfırlanan veritabanında eski token, aynı numarayı alan başka birinin hesabını açmaz.
- Aynı anda iki kayıt aynı adı isterse kararı veritabanındaki benzersizlik kuralı verir.
- GORM'un log'u kapalıdır: başarısız SQL'i değerleriyle, yani parola özetiyle yazar. `ParameterizedQueries` ayarı `Raw(...).Scan(...)` sorgularında işlemez.
- Sunucu `cart_items`'ta eski `cart_id` sütununu bulursa açılmaz. Kontrol olmazsa GORM eski tabloya sütun ekler, sunucu açılır ama sepete ekleme `500` döner.

## Keycloak (V8, plan)
Source spec: `SPEC.md`, "V8: Keycloak ile giriş". Sıra: önce Keycloak'ın kendisi (en belirsiz kısım), sonra token doğrulama, sonra eski girişin yerine geçmesi, en son belgeler. Eski giriş 23. göreve kadar çalışır.

```
21 Keycloak ayarı ─→ 22 token doğrulama ─→ 23 geçiş (users tablosu + route'lar + testler) ─→ 24 belgeler
   gerçek token         test anahtarıyla        sepet ve sipariş kodu aynı kalır
```
Her görev öncekinin çıktısını kullanır, aynı anda yapılabilecek görev yoktur.

### Kararlar
- Alanın ayarları yeni `keycloak/vibe-shop-realm.json` dosyasındadır ve `--import-realm` ile yüklenir. Keycloak alan zaten varsa yüklemeyi atlar; dosyadaki değişiklik ancak sıfırlayınca uygulanır.
- Keycloak geliştirme modunda (`start-dev`) ve kendi dosya veritabanıyla çalışır; bizim PostgreSQL'i paylaşmaz.
- Token'daki veren adresi `http://localhost:8081/realms/vibe-shop` olarak sabitlenir. API, Docker içinde Keycloak'a başka adresten (`http://keycloak:8080`) ulaşır, bu yüzden iki ayar vardır: `KEYCLOAK_ISSUER` (token'da beklenen adres) ve `KEYCLOAK_KEYS_URL` (anahtarların indirildiği adres; boşsa ilkinden bulunur). `go run .` ikisini de vermeden çalışır.
- Hedef kontrolü için istemci, token'a `vibe-shop-api` değerini ekler.
- Rol, token'daki `realm_access.roles` listesinden okunur. Keycloak panelinin yöneticisi ayrı bir alandadır (`master`), token'ı API'de geçmez.
- Anahtarlar açılışta değil, ilk token geldiğinde indirilir; arka planda çalışan iş yoktur. İndirme 5 saniyede zaman aşımına uğrar. 10 saniye sınırı başarısız denemeler için de geçerlidir: Keycloak geldikten sonra `503` en çok 10 saniye sürer.
- Yalnızca imza için olan RSA anahtarları alınır; Keycloak aynı listede şifreleme anahtarı da yayınlar.
- Elimizde anahtar varken tanınmayan anahtarla imzalı token `401` alır, o sırada Keycloak'a ulaşılamasa bile.
- Kullanıcı satırını Keycloak kimliğinin benzersizlik kuralı korur: önce okunur, yoksa `ON CONFLICT DO NOTHING` ile eklenip yeniden okunur.
- Sunucu `users.password_hash` ya da `cart_items.cart_id` sütununu bulursa açılmaz.

### Riskler
| Risk | Önlem |
|---|---|
| Yönetici parolasındaki `"`, `\` ve `$` Keycloak'ı açılmaz yapabilir: parola ayar dosyasına ham metin olarak yerleşir | Görev 21'de bulundu, `.env.example`'da yazıyor. Görev 24'te README'ye de yazılır |
| Sade kayıt formu, "hesap kurulumu eksik" hatasıyla curl girişini engelleyebilir | Görev 21'de kayıt sayfasından açılan hesapla token alınır |
| Ayar dosyası istemci kapsamlarını ezerse token'da kullanıcı kimliği (`sub`) çıkmaz | Dosyada kapsam tanımlanmaz; token'ın içi Görev 21'de okunur |
| Testler kendi token'ını imzaladığı için gerçek token'dan farklı olabilir | Test token'ı Görev 21'de alınan gerçek token'ın alanlarıyla kurulur; 23 ve son kontrol gerçek Keycloak ile yapılır |
| README, 8080 doluysa `API_PORT=8081` öneriyor; bu port artık Keycloak'ın | Görev 24'te öneri 8090 olur |
