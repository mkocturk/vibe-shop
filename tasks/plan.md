# Plan: vibe-shop Backend — V4 (sepet)

Source spec: SPEC.md · Görevler ve durumları: tasks/todo.md

Sıra: `/api` adresleri → sepet aç ve gör → ürün ekle → fiyatlar → adet değiştir ve çıkar. Her görev bir öncekine dayanır.

## Teknik kararlar
- Tabloları `store.Open` içindeki `AutoMigrate` açar ve günceller; var olan ürünler ve sepetler silinmez.
- `cart_items`'ın anahtarı sepet + ürün numarasıdır: bir ürün bir sepette tek satır olur. Olmayan sepete ya da ürüne satır yazılamaz.
- Ürün ekleme tek SQL komutudur, aynı anda gelen iki ekleme birbirini ezmez. Adet 100'ü geçecekse hiçbir şey yazmaz.
- Sepette yalnızca ürün numarası ve adet saklanır. Ad, fiyat ve toplamlar okurken hesaplanır.
- Fiyat metnini `formatTL` üretir. Eksi fiyatı veritabanı kuralı (`CHECK`) engeller.
- Store `ErrCartNotFound` gibi ayırt edilebilen hatalar döner; HTTP koduna `carts.go`'daki `respondCart` çevirir.
- Kontrol sırası: URL ve gövde (`400`) → sepet (`404`) → ürün (`404`).
- Testler aynı veritabanını paylaşır: her sepet testi kendi sepetini açar, fiyat değiştiren test eskisini geri koyar.

## Kalan risk
`main.go` ile testlerdeki `newMux()` farklı kalabilir. Önlem: her görevde gerçek sunucu da curl ile denenir.
