# Plan: vibe-shop Backend — V4 (sepet)

Source spec: SPEC.md · Görevler: tasks/todo.md

## Özet
Önce ürün adresleri `/api` altına taşınır, sonra sepet açılır ve ürün eklenir. Ardından fiyatlar spec'in yeni "Fiyat"
bölümüne uydurulur, en son adet değiştirme ve çıkarma gelir. Beş görev var; her biri curl ile denenebilen bir parça bırakır ve ayrı commit olur.

V1, V2 ve V3 tamam; V3'ün planı git geçmişinde (`2e0d97c`).

## Bağımlılıklar
```
Görev 5: /api adresleri
   └── Görev 6: sepet aç ve gör      (carts tablosu)
          └── Görev 7: ürün ekle     (cart_items tablosu, toplam)
                 └── Görev 8: fiyatlar (metin, ara toplam)
                        └── Görev 9: adet değiştir, çıkar
```

## Teknik kararlar
- Yeni kütüphane yok.
- Tablolar `store.Open` içindeki `AutoMigrate` ile açılır. `vibe-shop-db` silinmez, içindeki ürünler kalır.
- `cart_items`'ın anahtarı sepet ve ürün numarasıdır, böylece bir ürün bir sepette tek satır olur. Sepete ve ürüne
  yabancı anahtarla bağlıdır: olmayan sepete ya da ürüne satır yazılamaz.
- Ekleme tek SQL komutudur: satır yoksa ekler, varsa adedi artırır, 100'ü geçecekse hiçbir şey yapmaz
  (`ON CONFLICT DO UPDATE ... WHERE`). Aynı anda gelen iki ekleme birbirini ezmez.
- Store ayırt edilebilen hatalar döner (`ErrCartNotFound` gibi). Hatayı `400`, `404` ya da `500`'e çeviren kod
  `carts.go`'da tek yerdedir.
- Kontrol sırası: önce URL ve gövde (`400`), sonra sepet (`404`), sonra ürün (`404`).
- Sepetteki ad, fiyat ve toplam saklanmaz, her seferinde ürünler tablosundan okunup hesaplanır.
- Fiyat metnini tek bir küçük fonksiyon üretir (kuruş → `1.999,90 TL`), ondalık sayı kullanmadan. Ürün ve sepet
  aynı fonksiyonu kullanır; metin alanları veritabanına yazılmaz.
- Eksi fiyatı veritabanı kuralı (`CHECK`) engeller; kural var olan `products` tablosuna da eklenir.
- Fiyat görevi Görev 9'dan önce gelir, çünkü Görev 9'un istekleri de aynı sepet yanıtını döner.
- Testler aynı geçici veritabanını paylaşır; her sepet testi kendi sepetini açar, numaranın 1 olmasına güvenmez.
- `newMux()` genişletilir, ikinci bir yardımcı mux yazılmaz.

## Görevler
- [x] Görev 5: Ürün adreslerini `/api` altına taşı
- [x] Görev 6: Sepet aç ve gör
- [x] Görev 7: Sepete ürün ekle
- [x] Görev 8: Fiyatları spec'e uydur
- [ ] Görev 9: Adet değiştir ve ürün çıkar
- [ ] Kontrol: V4 tamam

## Riskler
| Risk | Etki | Önlem |
|---|---|---|
| Eski `/products` adresi `404` döner | Düşük | Spec'te onaylandı; Görev 5'te test edilir |
| GORM, yalnızca numarası olan boş sepeti ya da koşullu adet toplamayı beklendiği gibi yazmayabilir | Orta | Görev 6 ve 7'nin testleri gerçek PostgreSQL'de yakalar; gerekirse o komut düz SQL olur |
| Aynı anda gelen iki ekleme adedi yanlış bırakabilir | Orta | Tek SQL komutu; Görev 7'de eşzamanlı ekleme testi |
| `AutoMigrate`, eksi fiyat kuralını var olan tabloya eklemeyebilir | Orta | Görev 8'de `vibe-shop-db`'de de bakılır; eklenmezse o komut düz SQL olur |
| Fiyat değiştiren test, aynı veritabanını paylaşan diğer testleri bozabilir | Orta | Test bitince eski fiyatı geri koyar |
| `main.go` ile testlerdeki `newMux()` farklı kalabilir | Düşük | Her görevde curl ile gerçek sunucu da denenir |

## Açık sorular
Yok.
