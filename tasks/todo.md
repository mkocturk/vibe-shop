# Görevler

## V13 · Sipariş durumu ve teslimat
Kurallar `SPEC.md`'de, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, gerçek deneme (API için curl, arayüz için tarayıcı), `test-log.md`, ayrı commit.

- [x] **Görev 49: sepette teslimat formu (site)**
  - Beş alan, alanların altında Türkçe hatalar, ilk hatalı alana gitme. Form son siparişten dolar, müşterinin yazdığını silmez. Bilgiler `POST /api/orders` ile gönderilir.
  - Hata alınca ve sepet yeniden okununca yazılanlar kalır.
  - Dosyalar: `src/lib/delivery.ts`, `src/components/DeliveryForm.tsx`, `src/pages/CartPage.tsx`, `src/lib/api.ts`, `src/lib/cart.tsx`, testleri, `e2e/shop.spec.ts` (form doldurulur)
  - Dene: boş ve yanlış alanlar, stok hatası, adet değiştirip hemen `Siparişi ver`; `9.jpeg` ile karşılaştır; Chromium ve Firefox.
- [x] **Görev 50: teslimat bilgisi (API)** (49'dan sonra)
  - `POST /api/orders` `delivery` ister, saklar; bütün sipariş yanıtlarında döner. Eski siparişte `null`.
  - Hatalı istekte sepet ve stok değişmez; bilgiler başkasına görünmez, log'a düşmez.
  - Dosyalar: `store/orders.go`, `handlers/orders.go`, `handlers/helpers.go`, testleri, `api.http`
  - Dene: curl ile her alan eksik, sınırda, sınırı aşmış; sitede ikinci siparişte form dolu gelir.
- [x] **Görev 51: sipariş durumu (API)** (50'den sonra)
  - Bütün sipariş yanıtlarında `status`, `shipped_at`, `delivered_at`; `PUT /api/admin/orders/{id}/status`.
  - Üç durum arasındaki dokuz geçişin hepsinde tarihler doğru; V12 tabloları `received` ile açılır.
  - Dosyalar: `store/orders.go`, `handlers/orders.go`, `main.go`, `health_test.go`, `orders_test.go`, `api.http`
  - Dene: curl ile ileri, geri, atlayarak; müşteri olarak `403`.
- [x] **Görev 52: yönetici sipariş listesi (API)** (51'den sonra)
  - `GET /api/admin/orders`: `status`, `page`, sayfada 12, en yeni başta. Kullanıcı adı token'dan yazılır ve güncellenir. İki yönetici yanıtında `customer`, müşteri yanıtlarında yok.
  - Dosyalar: `store/orders.go`, `store/users.go`, `handlers/orders.go`, `handlers/auth.go`, `handlers/keycloak.go`, `main.go`, testleri, `api.http`
  - Dene: gerçek Keycloak ile `ayse`; 13 sipariş; 10.000 siparişte ilk ve son sayfanın süresi.

**Ara kontrol:** bütün Go testleri `-race` ile, `api.http`'deki her istek, V12 verisinin kopyasıyla açılış.

- [x] **Görev 53: Siparişlerim'de durum ve teslimat (site)** (51'den sonra)
  - Durum etiketi, tarihli üç adımlı çizgi (atlanan adım tarihsiz), toplamın altında teslimat bilgileri; ekran okuyucu durumu söyler.
  - Dosyalar: `src/components/StatusBadge.tsx`, `src/components/StatusSteps.tsx`, `src/components/DeliveryDetails.tsx`, `src/pages/Orders.tsx`, `src/lib/api.ts`, `Orders.test.tsx`
  - Dene: üç durum, atlanan adım, teslimatsız eski sipariş; `7.jpeg` ile karşılaştır; Chromium ve Firefox.
- [x] **Görev 54: yönetim sayfası, siparişleri görme (site)** (52 ve 53'ten sonra)
  - `Yönetim` bağlantısı yalnızca yöneticide; müşteriye bulunamadı sayfası, girişsize giriş penceresi. Tablo, durum süzgeci, sayfalar, adresten açılış, sağda ayrıntı.
  - Dosyalar: `src/lib/auth.ts`, `src/lib/api.ts`, `src/App.tsx`, `src/components/Header.tsx`, `src/components/AdminLayout.tsx`, `src/pages/AdminOrders.tsx`, `src/test/helpers.tsx`, testleri
  - Dene: 13 siparişle süz, gez, yenile, geri git; `sayfa=99`, `durum=abc`; `8.jpeg` ile karşılaştır; Chromium ve Firefox.
- [x] **Görev 55: yönetim sayfası, durum değiştirme (site)** (54'ten sonra)
  - Seçim, `Kaydet`, `İptal`. Kaydedince etiket, tarihler ve tablo yenilenir; süzgece uymayan sipariş tablodan çıkar, ayrıntısı kalır. Hata olursa seçim kaybolmaz.
  - Dosyalar: `src/pages/AdminOrders.tsx`, `src/components/StatusForm.tsx`, `src/lib/api.ts`, testleri
  - Dene: süzgeç açıkken kaydet, API kapalıyken kaydet, çift tıkla; müşteri sayfasında sonucu gör.
- [x] **Görev 56: uçtan uca test ve belgeler** (55'ten sonra)
  - `e2e/shop.spec.ts`: müşteri sipariş verir, yönetici adını ve adresini görüp kargoya verir, müşteri `Kargoya verildi` görür. Log'da ad, telefon, adres aranır.
  - `SPEC.md`: V13 bölümü üstteki bölümlere işlenir; bitti listesi önce buraya taşınır. `README.md`, `plan.md` güncellenir.
  - Dene: `npm run e2e` art arda 3 kez; README adımları temiz kopyada.

**Son kontrol:** aşağıdaki listenin her satırı. Sonra kullanıcı onayı, ardından `main` için PR.

- [x] Go testleri: `SPEC.md`'deki tabloların V13 ile gelen her satırı; üç durum arasındaki her geçişte zamanlar; aynı durumu yeniden yazmak; 12 ve 13 siparişle sayfalar, `status` ile süzme; müşteri yanıtlarında `customer` yok.
- [x] Go testleri: her teslimat alanı eksik, boş, sınırda ve sınırı aşmış; hatalı istekte sepet ve stok değişmez; kullanıcı adı yazılır ve güncellenir; başkası teslimat bilgisini göremez; bilgiler log'a düşmez.
- [x] V12 veritabanı veri kaybetmeden açılır, eski siparişler `received` ve teslimat bilgisiz görünür.
- [x] Vitest, sepet: boş ve dolu gelen form, alan hataları, stok hatasında yazılanların kalması; telefonun iki türlü gösterimi.
- [x] Vitest, müşteri: üç durumun etiketi ve çizgisi, tarihler, atlanan adım.
- [x] Vitest, yönetici: bağlantı yalnızca yöneticide; müşteri ve giriş yapmamış kişi; tablo, süzme, sayfalar, adresten açılış; kaydetme, vazgeçme, kaydedilemeyince; yükleniyor, boş ve hata.
- [x] Uçtan uca testte müşteri formu doldurup sipariş verir; yönetici siteye girip o siparişin kullanıcı adını ve adresini görür, kargoya verir; müşteri sayfayı yenileyince `Kargoya verildi` görür.
- [x] `api.http`'ye yeni istekler eklenir, önceki istekler ve testler çalışmaya devam eder.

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
