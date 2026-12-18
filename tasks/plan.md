# Plan: vibe-shop Backend — V5 (sipariş)

Source spec: SPEC.md · Görevler ve durumları: tasks/todo.md

Sıra: ortak kodu ayır → sipariş ver → siparişi gör → son kontrol. Her görev bir öncekine dayanır. V6 bu planda yok.

## Teknik kararlar
- `AutoMigrate`'e `orders` ve `order_items` eklenir; var olan ürünler ve sepetler silinmez.
- `orders`: numara ve saat. `order_items`: sipariş ve ürün numarası (ikisi birlikte anahtar), ürünün adı, fiyatı, adedi. Toplamlar saklanmaz, sepetteki gibi okurken hesaplanır.
- `order_items` `orders`'a foreign key ile bağlanır, `products`'a bağlanmaz. Yoksa V6'da sipariş verilmiş ürün silinemez.
- Sipariş verme tek transaction'dır:
  1. Sepet satırı `SELECT ... FOR UPDATE` ile kilitlenir; sepet yoksa `404`.
  2. Sepetin ürünleri `DELETE ... USING products ... RETURNING` ile çıkarılır; ad, fiyat ve adet aynı komuttan gelir. Satır gelmezse `400`, `cart is empty`.
  3. Sipariş ve ürünleri yazılır. Bir adım hata verirse hepsi geri alınır.
- Önce okuyup sonra silmek yerine silinen satırlar kullanılır: o sırada değişen bir adet kaybolmaz. Aynı anda gelen ikinci istek kilitte bekler, sonra sepeti boş bulur. İkisi de 2026-12-18'de geçici bir PostgreSQL 17'de denendi; sipariş sürerken eklenen ürün de kaybolmadı, boşalan sepete yazıldı.
- `POST` yanıtı transaction'daki satırlardan kurulur, yeniden okunmaz. Böylece kaydedilmiş sipariş için okuma hatası yüzünden `500` dönmez.
- Saat UTC'ye çevrilir ve saniyeye yuvarlanır (`2026-12-16T10:30:00Z`).
- Sipariş ürünleri için `CartItem` kullanılır, alanlar aynıdır. Ara toplam ve toplam hesabı `CartByID`'den ortak bir fonksiyona taşınır.
- `respondCart` her gövdeyi yazabilen `respond` olur, sipariş de onu kullanır. Yeni hatalar: `ErrCartEmpty` (`400`), `ErrOrderNotFound` (`404`).
- Kontrol sırası: gövde (`400`) → sepet var mı (`404`) → sepet boş mu (`400`).

## Riskler
| Risk | Önlem |
|---|---|
| Aynı sepetten iki sipariş çıkması | Görev 11'de aynı anda 20 istek gönderen test; `go test -race` |
| Sipariş yazılamayınca sepetin boşalması | Görev 11'de test veritabanına geçici bir kural eklenip yazma bozulur, sepetin yerinde kaldığı görülür |
| Ortak fonksiyonlara taşırken sepetin bozulması | Görev 10 yalnızca bunu yapar; var olan testler değişmeden geçer |
| `main.go` ile `newMux()` farklı kalması | Her görevde gerçek sunucu da curl ile denenir |
