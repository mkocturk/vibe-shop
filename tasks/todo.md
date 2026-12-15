# Görevler: vibe-shop Backend — V4 (sepet)

Source spec: SPEC.md · Plan: tasks/plan.md · Test sonuçları: tasks/test-log.md

- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5: ürün adresleri `/api` altında
- [x] Görev 6: sepet aç ve gör
- [x] Görev 7: sepete ürün ekle
- [x] Görev 8: fiyat metni, ara toplam, eksi fiyat kuralı
- [x] Görev 9: adet değiştir ve ürün çıkar
- [ ] Son kontrol: V4 tamam

## Görev 9: adet değiştir ve ürün çıkar

**Kabul:**
- [x] `PUT /api/carts/N/items/2` → `200`, adet verilen sayı olur, ara toplam ve toplam doğru
- [x] `DELETE /api/carts/N/items/2` → `200`, ürün sepette yok, diğer ürünler duruyor
- [x] Geçersiz numara, gövde ya da adet → `400`; olmayan sepet, sepette olmayan ürün → `404`; hatalarda sepet değişmez
- [x] `CLAUDE.md`'deki görev adımlarının hepsi yapıldı, commit atıldı

**Store'a eklenecekler:** `SetQuantity(cartID, productID, quantity int) error`, `RemoveItem(cartID, productID int) error`

**Dosyalar:** `store/carts.go`, `handlers/carts.go`, `handlers/carts_test.go`, `handlers/health_test.go`, `main.go`

## Son kontrol
- [ ] SPEC.md'deki "V4 ne zaman biter" listesinin hepsi işaretlendi
