# Görevler

## V11 · Kategoriler
Kurallar `SPEC.md`'nin V11 bölümünde, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, gerçek deneme (API için curl, arayüz için tarayıcı), `test-log.md`, ayrı commit.

- [x] **Görev 39: kategori listesi ve yönetimi (API)**
  - `categories` tablosu; `GET`, `POST`, `PUT`, `DELETE /api/categories`. Listeyi herkes, değişikliği yönetici.
  - Ad kuralları ve Türkçe büyük-küçük harf eşliği; aynı ad `409`, aynı anda gelse bile. Bir kategorinin kendi adının yazımı değiştirilebilir (`giyim` → `Giyim`).
  - Dosyalar: `store/categories.go`, `handlers/categories.go`, `helpers.go`, `main.go`, `health_test.go`, testleri, `api.http`
  - Dene: curl ile ekle, `KIRTASİYE` / `Kırtasiye` çakışsın, adını değiştir, sil; müşteri `403` alsın.
- [x] **Görev 40: ürünün kategorisi (API)** (39'dan sonra)
  - Ürün yanıtlarında `category`; ekleme ve değiştirmede `category_id` (yok, `null`, numara). Olmayan kategori `404`, dolu kategoriyi silmek `409`.
  - Aynı anda: silinen kategoriye ürün eklenirse ya ekleme ya silme başarısız olur, sahipsiz ürün kalmaz.
  - Dosyalar: `store/products.go`, `store/categories.go`, `handlers/products.go`, testleri, `api.http`
  - Dene: curl ile kategori ver, `category_id` yazmadan fiyat değiştir (kategori kalsın), `null` yaz (çıksın).
- [x] **Görev 41: örnek kategoriler ve eski veri** (40'tan sonra)
  - Hiç ürün yokken Giyim, Mutfak ve Kırtasiye örneklerle gelir. V10 verisi değişmeden açılır.
  - Dosyalar: `store/products.go`, `products_test.go`
  - Dene: V10 sürümünü ayrı bir projede aç, sipariş ver, yeni sürüme geç: ürünler, sepet ve sipariş aynı kalsın.

**Ara kontrol:** bütün Go testleri `-race` ile, `api.http`'deki her istek.

- [x] **Görev 42: ana sayfada kategori düğmeleri** (40'tan sonra)
  - `Tümü` ve dolu kategoriler; seçim `/?kategori=1` adresinde; ürün sayısı seçime göre.
  - Dosyalar: `src/pages/Products.tsx`, `src/lib/api.ts`, `src/test/helpers.tsx`, testleri
  - Dene: seç, yenile, geri git, olmayan numara yaz; Chromium ve Firefox.
- [x] **Görev 43: uçtan uca test ve belgeler** (41 ve 42'den sonra)
  - `e2e/shop.spec.ts` alışverişe bir kategori seçerek başlar.
  - `SPEC.md`: V11 bölümü üstteki bölümlere işlenir; bitti listesi önce buraya taşınır. `README.md`: kategori ekleme örneği. `plan.md`: kararlar kalıcı başlıklara taşınır.
  - Dene: `npm run e2e` art arda 3 kez; README adımları temiz kopyada.

**Son kontrol:**
- [ ] Go testleri: yukarıdaki her satır; aynı adı aynı anda ekleyen iki istekten biri geçer; ürün eklenirken silinen kategori ürünü sahipsiz bırakmaz.
- [ ] V10 veritabanı veri kaybetmeden açılır, ürünler kategorisizdir.
- [ ] Vitest: düğmeler, seçim, adresten açılış, olmayan kategori, kategorisiz ürün.
- [ ] Uçtan uca test bir kategori seçer. Önceki bütün testler ve `api.http` istekleri çalışmaya devam eder.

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
