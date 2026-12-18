# Görevler: vibe-shop Backend — V6 (ürün yönetimi)

Source spec: SPEC.md · Plan: tasks/plan.md · Test sonuçları: tasks/test-log.md

- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5-9: sepet (V4)
- [x] Görev 10-12: sipariş (V5)
- [ ] Görev 13: ürün ekle
- [ ] Görev 14: ürün güncelle
- [ ] Ara kontrol: kullanıcı ekleme ve güncellemeyi görür
- [ ] Görev 15: ürün sil
- [ ] Son kontrol: V6 tamam

## Görev 13: ürün ekle

**Kabul:**
- [ ] `POST /api/products`, `{"name": "  Kalem ", "price": 1500}` → `201`, ad `Kalem`, `15,00 TL`, yeni numara; `GET` ile aynı ürün görünür, sepete eklenebilir
- [ ] Sınırlar: ad 1 ve 100 karakter (Türkçe harflerle), fiyat 1 ve 100.000.000 → `201`; aynı ad ikinci kez → `201`
- [ ] Ad ya da fiyat yok, ad boş, yalnızca boşluk, 101 karakter ya da `\u0000` içeriyor, fiyat 0, eksi, 100.000.001, 1.5 ya da metin, bozuk ya da 1 MB'tan büyük gövde → `400`, ürün listesi değişmez
- [ ] V5 şemasındaki veritabanı açılınca ürünler durur, yeni ürün 4 olur. En büyük numaralı ürün silinip sunucu yeniden açılınca numarası yeniden verilmez
- [ ] Bir örnek ürün silinip yeniden açılınca geri gelmez; hiç ürün yokken üçü de eklenir
- [ ] `CLAUDE.md`'deki görev adımlarının hepsi yapıldı, commit atıldı

**Store'a eklenecekler:** `CreateProduct(name string, price int) (Product, error)`

**Dosyalar:** `store/products.go`, `store/products_test.go`, `handlers/products.go`, `handlers/products_test.go`; birer satır `handlers/health_test.go`, `main.go`

## Görev 14: ürün güncelle

Görev 13'e dayanır.

**Kabul:**
- [ ] `PUT /api/products/{id}` → `200`, ürünün son hali; diğer ürünler değişmez
- [ ] Sepet yeni adı ve fiyatı, eski sipariş eskisini gösterir
- [ ] Görev 13'teki geçersiz gövdeler ve sayı olmayan numara → `400`; olmayan ürün → `404`; hatada ürün değişmez
- [ ] `CLAUDE.md`'deki görev adımlarının hepsi yapıldı, commit atıldı

**Store'a eklenecekler:** `UpdateProduct(id int, name string, price int) (Product, error)`

**Dosyalar:** `store/products.go`, `handlers/products.go`, `handlers/products_test.go`; birer satır `handlers/health_test.go`, `main.go`

## Ara kontrol
- [ ] Bütün testler `-race` ile geçer, build temiz
- [ ] Kullanıcıya curl sonucu gösterilir, devam onayı alınır

## Görev 15: ürün sil

Görev 14'e dayanır.

**Kabul:**
- [ ] `DELETE /api/products/{id}` → `204`, gövde boş; ürün `404` olur, listede görünmez, yeniden silmek `404`
- [ ] Ürün bütün sepetlerden çıkar ve toplamlar düşer, sepetlerdeki diğer ürünler durur; ürünün olduğu eski sipariş aynı kalır
- [ ] Ürün silinirken aynı anda sepete eklenirse yalnızca `200` ya da `404` döner, `500` dönmez; sonunda ürün hiçbir sepette yoktur
- [ ] Sayı olmayan numara → `400`; `PATCH` → `405`
- [ ] `CLAUDE.md`'deki görev adımlarının hepsi yapıldı, commit atıldı

**Store'a eklenecekler:** `DeleteProduct(id int) error`

**Dosyalar:** `store/products.go`, `store/carts.go` (foreign key hatası), `handlers/products.go`, `handlers/products_test.go`; birer satır `handlers/health_test.go`, `main.go`

## Son kontrol
- [ ] curl ile baştan sona: SPEC.md'deki "V6 ne zaman biter" listesi
- [ ] Kullanıcıya sorulduktan sonra `vibe-shop-db` durdurulur: yeni istekler `500`, `/health` `200`; açılınca düzelir
- [ ] Kullanıcı kendisi denedi ve onayladı
- [ ] SPEC.md'deki V6 bölümü ana bölümlere işlendi, V6 tamam olarak işaretlendi
