# Görevler

## V12 · Arama ve sayfalama
Kurallar `SPEC.md`'nin V12 bölümünde, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, gerçek deneme (API için curl, arayüz için tarayıcı), `test-log.md`, ayrı commit.

- [x] **Görev 44: sayfalı ürün listesi (API)**
  - `GET /api/products`: `items`, `total`, `page`, `page_count`; `page` ve `category_id`; en yeni başta. `GET /api/categories`'e `product_count`.
  - Site bozulmasın diye aynı görevde `items`'ı okur; sayfa düğmeleri Görev 46'da gelir, o zamana kadar yalnızca ilk 12 ürün görünür.
  - Dosyalar: `store/products.go`, `store/categories.go`, `handlers/products.go`, testleri, `src/lib/api.ts`, `src/pages/Products.tsx`, `src/test/helpers.tsx`, `api.http`
  - Dene: curl ile 25 ürün, üç sayfa; `page=99`, `page=0`, olmayan kategori.
- [x] **Görev 45: arama (API)** (44'ten sonra)
  - `q`: Türkçe harf ve büyük-küçük harf farkı yok sayılır, `%` ve `_` sıradan karakterdir; kategori ve sayfayla birlikte çalışır.
  - Dosyalar: `store/products.go`, `handlers/products.go`, `products_test.go`, `api.http`
  - Dene: `tisort`, `TİŞÖRT`, `şör`, `%`; V11 verisiyle açılan mağazada eski ürünler bulunur; 10.000 ürünle arama ve son sayfa ölçülür.

**Ara kontrol:** bütün Go testleri `-race` ile, `api.http`'deki her istek.

- [x] **Görev 46: sayfa düğmeleri ve sunucudan süzme (site)** (44'ten sonra)
  - Kategori düğmeleri `GET /api/categories`'ten; `kategori` ve `sayfa` adresten okunup API'ye gider. Yeni sonuç gelene kadar eski liste soluk kalır.
  - Dosyalar: `src/pages/Products.tsx`, `src/components/Pagination.tsx`, `src/lib/useLoad.ts`, `src/lib/api.ts`, testleri
  - Dene: 25 ürünle gez, yenile, geri git; `sayfa=99`, `sayfa=abc`; kategoriler hata verirken ürünler görünsün; Chromium ve Firefox.
- [x] **Görev 47: arama kutusu (site)** (45 ve 46'dan sonra)
  - 300 ms beklemeyle arama, `ara` adreste; geç gelen yanıt yok sayılır; sonuç yoksa mesaj ve `Aramayı temizle`.
  - Dosyalar: `src/pages/Products.tsx`, `src/components/SearchBox.tsx`, testleri
  - Dene: hızlı yaz (tek istek), kategori değiştir, geri git, kutu odağını kaybetmesin; Chromium ve Firefox.
- [x] **Görev 48: uçtan uca test ve belgeler** (47'den sonra)
  - `e2e/shop.spec.ts` ürünü arayarak bulur.
  - `SPEC.md`: V12 bölümü üstteki bölümlere işlenir; bitti listesi önce buraya taşınır. `README.md`, `plan.md` güncellenir.
  - Dene: `npm run e2e` art arda 3 kez; README adımları temiz kopyada.

**Son kontrol:**
- [ ] Go testleri: yukarıdaki her satır; 12, 13 ve 25 ürünle sayfalar; sayfalarda ürün tekrarlanmaz ya da kaybolmaz; arama, kategori ve sayfa birlikte; yönetici stoku görür, müşteri görmez.
- [ ] V11 veritabanı veri kaybetmeden açılır, eski ürünler de aranır.
- [ ] Vitest: arama, bekleme süresi, geç gelen yanıt, sayfa düğmeleri, adresten açılış, geçersiz sayfa, sonuçsuz arama.
- [ ] Uçtan uca test bir ürünü arayarak bulur. Önceki testler yeni yanıt biçimiyle, `api.http` istekleri çalışmaya devam eder.
- [ ] 10.000 ürünle arama ve son sayfa ölçülür, süreleri `test-log.md`'ye yazılır.

Sonra kullanıcı onayı, ardından `main` için PR.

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
