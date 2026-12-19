# Teknik kararlar

Koda bakınca nedeni anlaşılmayan kararlar. Yeni sürümün planı da buraya yazılır. Ne yapıldığı `SPEC.md`'de.

## Ürün
- Ürün numarasını veren sayacı `store.Open` kendi SQL'iyle kurar, çünkü GORM sayacı var olan tabloya eklemez. Sayaç yalnızca ileri gider.
- Silme önce ürün satırını kilitler, sonra ürünü sepetlerden çıkarır. `ON DELETE CASCADE` kullanılmadı, çünkü GORM var olan foreign key'i değiştirmez.
- Ürün silinirken sepete eklenirse veritabanı foreign key hatası verir; `AddItem` bunu `404`'e çevirir.

## Sepet
- Ürün ekleme tek SQL komutudur: aynı anda gelen iki ekleme birbirini ezmez, adet 100'ü geçecekse hiçbir şey yazılmaz.
- Ad, fiyat ve toplam saklanmaz, okurken hesaplanır.

## Sipariş
- Sepet satırı kilitlenir, sipariş `DELETE ... RETURNING` ile sepetten çıkan satırlardan kurulur. Böylece aynı sepetten iki sipariş çıkmaz, o sırada değişen adet kaybolmaz.
- `order_items`, `products`'a foreign key ile bağlı değildir; yoksa sipariş verilmiş ürün silinemezdi.

## Testler
- Bütün testler aynı veritabanını paylaşır: her test kendi sepetini açar, eklediği ürünü siler, değiştirdiğini geri koyar.

## V7 · Giriş ve yetki
Kaynak: `SPEC.md`, "V7" bölümü. Sıra: hesap ve giriş → yönetici → sepet ve sipariş verme → sipariş görme → belgeler. Her görevden sonra proje çalışır durumda kalır.

**Veritabanı**
- Yeni `users` tablosu: `id`, `username` (benzersiz), `password_hash`, `is_admin`.
- `carts` tablosu kalkar, `cart_items` doğrudan `user_id`'ye bağlanır. Böylece kişi başına ikinci bir sepet oluşamaz ve sepet açma adımı gerekmez. Sipariş verirken sepet yerine kullanıcı satırı kilitlenir.
- `orders`'a `user_id` eklenir, yanıtta görünmez.
- Sunucu `cart_items`'ta eski `cart_id` sütununu bulursa açılmaz ve `docker compose down -v` gerektiğini yazar. Bu kontrol olmazsa GORM eski tabloya sütun ekler, sunucu açılır ama sepete ekleme `500` döner.
- Eski veritabanı artık açılmadığı için V6'daki `numberProducts` ve testi silinir; yeni tabloda sayacı GORM kurar.

**Giriş**
- Token `HS256` ile imzalanır; içinde kullanıcı numarası, adı ve bitiş zamanı vardır. Doğrularken yalnızca `HS256` kabul edilir ve bitiş zamanı zorunludur.
- Her istekte kullanıcı numara ve adla veritabanından okunur, yetkisi token'dan alınmaz. Böylece sıfırlanan veritabanında eski token, aynı numarayı alan başka birinin hesabını açmaz.
- Handler'lar `WithUser` ve `WithAdmin` fonksiyonlarıyla sarılır; sarılan handler kullanıcıyı parametre olarak alır, kontrolü unutan handler derlenmez.
- Aynı anda iki kayıt aynı adı isterse kararı veritabanındaki benzersizlik kuralı verir, hata `409`'a çevrilir.

**Riskler**

| Risk | Önlem |
|---|---|
| 600.000 tur testleri yavaşlatır | Testler kullanıcıyı çoğunlukla doğrudan veritabanına ekler; özet yalnızca kayıt, giriş ve yönetici testlerinde hesaplanır. Süre Görev 16'da ölçülür |
| Sepet testlerinin neredeyse hepsi değişir | Önce yardımcı fonksiyonlar kullanıcıya çevrilir; testlerin beklediği davranış silinmez, yalnızca adres ve kimlik değişir |
| Eski veritabanı açılmaz | Denemeler ayrı, geçici bir Compose projesinde yapılır. Kullanıcının veritabanı yalnızca onayıyla sıfırlanır |
