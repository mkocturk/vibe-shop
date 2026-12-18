# Plan: vibe-shop Backend — V6 (ürün yönetimi)

Source spec: SPEC.md · Görevler ve durumları: tasks/todo.md

Sıra: ürün ekle → ürün güncelle → ürün sil → son kontrol. Her görev bir öncekine dayanır.

## Teknik kararlar
- Yeni tablo yok. Ürün numarasını `products_id_seq` sayacı verir. Sayacı GORM var olan tabloya eklemiyor, o yüzden `store.Open` kendi SQL'iyle kurar:
  - Sayaç yoksa açılır ve `products.id`'nin varsayılanı olur.
  - Sayaç yalnızca en büyük ürün numarasının gerisindeyse ileri alınır, asla geri alınmaz. Böylece silinen numara yeniden verilmez.
- Örnek ürünler yalnızca `products` boşsa ve numara yazılmadan eklenir. Yeni kurulumda 1, 2, 3 olurlar; bütün ürünler silindiği için geri gelirlerse yeni numara alırlar.
- `POST` ve `PUT` gövdeyi aynı fonksiyonla okur ve denetler: ad kırpılır, karakter sayılır (bayt değil). `\u0000` PostgreSQL'e yazılamadığı için `400` olur.
- `PUT` tek `UPDATE` komutudur; satır değişmezse `404`.
- `DELETE` tek transaction'dır: ürün satırı `FOR UPDATE` ile kilitlenir (yoksa `404`), sepetlerden çıkarılır, sonra silinir. Var olan foreign key'i `ON DELETE CASCADE`'e çevirmek yerine bu yol seçildi, çünkü GORM var olan kuralı değiştirmez.
- Ürün tam silinirken sepete eklenirse veritabanı foreign key hatası verir. `AddItem` bunu `ErrProductNotFound`'a (`404`) çevirir; yoksa `500` dönerdi.
- Kontrol sırası: URL ve gövde (`400`) → ürün (`404`).
- Testler aynı veritabanını paylaşır ve ürün listesini birebir karşılaştırır: ürün ekleyen test onu sonunda siler, ürün değiştiren eskisini geri koyar.

2026-12-18'de proje dışında bir kopyada, geçici PostgreSQL 17 ile denendi:
- V5 şemasında sayaç kurulmadan ekleme hata verdi; kurulunca numara 4'ten başladı, silinen 4 yeniden verilmedi. Boş tabloda 1'den başladı.
- Silme, sepete ekleme ve sipariş aynı anda 60 tur çalıştı: kilitlenme (deadlock) olmadı, bütün ürünler silindi. 40 ekleme foreign key hatası aldı, yukarıdaki `404` kararı bu yüzden.

## Riskler
| Risk | Önlem |
|---|---|
| Var olan veritabanında numara çakışması | Görev 13'te V5 şemasından geçiş testi; `vibe-shop-db` ile curl |
| Silerken sepet ya da siparişin bozulması | Görev 15'te sepet, sipariş ve aynı anda ekleme testleri |
| `POST /api/products` için eski `405` testi | Görev 13'te kaldırılır, davranış bilerek değişiyor |
| `main.go` ile `newMux()` farklı kalması | Her görevde gerçek sunucu da curl ile denenir |
