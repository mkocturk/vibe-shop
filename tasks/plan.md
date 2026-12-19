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
