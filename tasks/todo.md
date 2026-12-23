# Görevler

## V14 · Ürün, stok ve kategori yönetimi
Kurallar `SPEC.md`'de, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, gerçek deneme (API için curl, arayüz için tarayıcı), `test-log.md`, ayrı commit.

- [x] **Görev 57: stok süzgeci ve sayılar (API)**
  - `GET /api/products?stock=in|out` yalnızca yöneticiye; yöneticinin yanıtında `stock_counts`. Arama, kategori ve sayfayla birlikte doğru çalışır.
  - Müşteri `403`, token'sız `401`, yanlış değer `400`. Müşterinin yanıtı hiç değişmez.
  - Dosyalar: `store/products.go`, `handlers/products.go`, `products_test.go`, `api.http`
  - Dene: curl ile üç kimlik; 10.000 ürünle süre.
- [x] **Görev 58: stok bu arada değiştiyse kaydetmeme (API)**
  - `PUT /api/products/{id}` isteğe bağlı `expected_stock` alır; tutmazsa `409`, hiçbir alan değişmez. Alan yoksa bugünkü gibi.
  - Aynı anda gelen siparişlerle stok hiç bozulmaz. Hata sırası: `400`, `404`, `409`.
  - Dosyalar: `store/products.go`, `handlers/products.go`, `handlers/helpers.go`, `products_test.go`, `api.http`
  - Dene: curl ile oku, sipariş ver, eski stokla kaydet.

**Ara kontrol:** bütün Go testleri `-race` ile, `api.http`'deki her istek.

- [x] **Görev 59: Kategoriler sayfası (site)**
  - Menüde üç sayfa. Tablo, ekleme, ad değiştirme, silme penceresi; dolu kategoride pencere nedenini söyler. Aynı ad hatası alanın altında.
  - Dosyalar: `src/pages/AdminCategories.tsx`, `src/components/Field.tsx`, `src/components/DeleteDialog.tsx`, `src/components/AdminLayout.tsx`, `src/components/DeliveryForm.tsx`, `src/lib/api.ts`, `src/App.tsx`, testleri
  - Dene: çift tık, `Esc`, klavye; açık penceredeyken başka yerden silme; sepetteki teslimat formu aynı kalır; `11.jpeg` ve `12.jpeg` ile karşılaştır; Chromium ve Firefox.
- [x] **Görev 60: Ürünler sayfası, görme (site)** (57 ve 59'dan sonra)
  - Üç kutu, arama, tablo, sayfalar; hepsi adresten açılır. Yükleniyor, üç boş durum ve hata.
  - Dosyalar: `src/pages/AdminProducts.tsx`, `src/components/StockBoxes.tsx`, `src/components/AdminLayout.tsx`, `src/lib/api.ts`, `src/App.tsx`, testleri
  - Dene: 14 ürünle süz, ara, gez, yenile, geri git; `sayfa=99`, `stok=abc`; `10.jpeg` ile karşılaştır; Chromium ve Firefox.
- [x] **Görev 61: ürün ekleme ve düzenleme (site)** (58 ve 60'tan sonra)
  - Form, alan hataları, Türkçe fiyat, kategori seçimi, `Kaydedildi`, `İptal`. Stok bu arada değiştiyse uyarı ve yeni stok; yazılanlar kalır.
  - Dosyalar: `src/components/ProductForm.tsx`, `src/lib/price.ts`, `src/pages/AdminProducts.tsx`, `src/lib/api.ts`, testleri
  - Dene: form açıkken müşteri olarak sipariş ver, sonra kaydet; çift tık; API kapalıyken; kategoriler yüklenemezken; müşteri sayfasında sonucu gör.
- [x] **Görev 62: ürün silme (site)** (59 ve 61'den sonra)
  - Onay penceresi, açık formun kapanması, artık olmayan ürün, sayfadaki son ürün.
  - Dosyalar: `src/pages/AdminProducts.tsx`, `src/components/DeleteDialog.tsx`, testleri
  - Dene: müşterinin sepetindeki ürünü sil, sepete ve eski siparişe bak; 13. ürünü ikinci sayfadan sil.
- [ ] **Görev 63: uçtan uca test ve belgeler** (62'den sonra)
  - `e2e/shop.spec.ts`: yönetici kategori ve ürün ekler, müşteri satın alır, yönetici stoku değiştirir ve ürünü siler.
  - `SPEC.md`: V14 bölümü üstteki bölümlere işlenir; "Ne zaman biter" listesi aşağıdadır. `README.md`, `plan.md`, gerekirse `CLAUDE.md` güncellenir.
  - Dene: `npm run e2e` art arda 3 kez; README adımları temiz kopyada.

**Son kontrol:** aşağıdaki listenin her satırı. Sonra kullanıcı onayı, ardından `main` için PR.

- [ ] Uçtan uca test kategori ve ürün eklemeyi, satın almayı, stok değiştirmeyi ve silmeyi baştan sona dener.
- [ ] Düzenleme açıkken sipariş verilince stok bozulmaz: API testinde aynı anda, tarayıcıda elle.
- [ ] Müşteri ve token'sız istek hiçbir yanıtta stok adedi ya da `stock_counts` görmez.
- [ ] V13 veritabanı sıfırlamadan açılır, veriler aynı kalır.
- [ ] `api.http`'deki eski istekler aynı yanıtı verir, yenileri eklenir.
- [ ] `SPEC.md`'deki V14 metinlerinin ve hata durumlarının her biri Vitest ile denenir.

## Tamamlanan
- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5-9: sepet (V4)
- [x] Görev 10-12: sipariş (V5)
- [x] Görev 13-15: ürün ekleme, güncelleme, silme (V6)
- [x] Görev 16-20: giriş ve yetki, kişisel sepet (V7)
- [x] Görev 21-24: Keycloak ile giriş (V8)
- [x] Görev 25-29: stok (V9)
- [x] Görev 30-38: web arayüzü (V10)
- [x] Görev 39-43: kategoriler (V11)
- [x] Görev 44-48: arama ve sayfalama (V12)
- [x] Görev 49-56: sipariş durumu ve teslimat (V13)
