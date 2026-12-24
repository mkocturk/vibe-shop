# Görevler

## V16 · Sipariş iptali
Kurallar `SPEC.md`'de, teknik kararlar `plan.md`'de ("Sipariş iptali"). Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, gerçek deneme (API için curl, arayüz için tarayıcı), `test-log.md`, ayrı commit.

- [ ] **Görev 69: müşteri iptali (API)**
  - `POST /api/orders/{id}/cancel`: yalnızca sahibi ve yalnızca `received` iken; bütün adetler stoka döner. Neden ve not isteğe bağlı. `400`, `401`, `404` ve iki ayrı `409` spec'teki gibi.
  - Bütün sipariş yanıtlarında `cancelled_at` ve `cancelled_by`; müşteri yanıtında neden ve not yok. `?status=cancelled` süzer, `PUT .../status` `cancelled` kabul etmez ve iptal edilmiş siparişi değiştirmez.
  - Aynı anda 20 iptal stoku bir kez artırır; aynı anda iptal ve kargoya vermeden yalnızca biri geçer. Silinmiş ürün, 1.000.000 sınırı ve log testleri.
  - Dosyalar: `store/orders.go`, `handlers/orders.go`, `handlers/helpers.go`, `orders_test.go`, `admin_orders_test.go`, `main.go`, `health_test.go`, `api.http`
  - Dene: V15 verisinin kopyasıyla sıfırlamadan aç, eski siparişler aynı kalsın; curl ile sahibi, başka müşteri ve yönetici.
- [ ] **Görev 70: yönetici iptali (API)** (69'dan sonra)
  - `POST /api/admin/orders/{id}/cancel`: her durumda; yalnızca `restock` kadarı stoka döner. Neden, not ve dönen adet yalnızca yönetici yanıtlarında.
  - Spec'teki her `400` satırı ayrı test edilir ve hiçbir şeyi değiştirmez. Müşteri `403` alır.
  - Dosyalar: `store/orders.go`, `handlers/orders.go`, `handlers/helpers.go`, `admin_orders_test.go`, `main.go`, `health_test.go`, `api.http`
  - Dene: curl ile teslim edilmiş siparişi bir adedi kırık olarak iptal et; aynı siparişi müşteri olarak oku.

**Ara kontrol:** bütün Go testleri `-race` ile, `api.http`'deki her istek. Site bu noktada V15'teki gibi çalışır.

- [ ] **Görev 71: müşteri iptali (site)** (69'dan sonra)
  - `Siparişi iptal et` ve onay penceresi (`14.jpeg`). İptal edilen siparişte kırmızı etiket, son adım, kimin iptal ettiği; ikisi de yönetim sayfasında da görünür.
  - Sipariş bu arada kargoya verildiyse ya da iptal edildiyse pencere bunu yazar, sipariş yenilenir. Başka hatada seçim ve not kalır.
  - `Stok durumu anlık güncellenir` yazısı kaldırılır.
  - Dosyalar: `src/components/CancelDialog.tsx` (yeni), `src/pages/Orders.tsx`, `src/components/StatusBadge.tsx`, `src/components/StatusSteps.tsx`, `src/components/StatusForm.tsx`, `src/lib/status.ts`, `src/lib/api.ts`, `src/pages/AdminOrders.tsx` (yalnızca `iptal` adresi), `src/pages/Products.tsx`, testleri
  - Dene: çift tık, klavye, pencere açıkken kargoya verme, atlanmış adımlı sipariş; Chromium ve Firefox.
- [ ] **Görev 72: yönetici iptali (site)** (70 ve 71'den sonra)
  - `İptal edildi` süzgeci, kırmızı düğme ve ürün ürün `Stoka uygun` penceresi (`15.jpeg`). Kargoya verilmemişte dolu, sonrasında boş ve zorunlu; eksik alanın altında hata yazar, istek gitmez.
  - İptal edilen siparişte durum seçimi yerine müşterinin nedeni ve notu, ürünlerin altında dönen adet ve neden (`16.jpeg`); silinmiş üründe `Ürün silinmiş, stoka dönmedi`.
  - Dosyalar: `src/components/AdminCancelDialog.tsx` (yeni), `src/pages/AdminOrders.tsx`, `src/lib/status.ts`, `src/lib/api.ts`, `src/test/helpers.tsx`, testleri
  - Dene: çok ürünlü siparişte pencere kaydırma, adedi azaltıp geri artırma, başka sekmede iptal edilmiş sipariş; `15.jpeg` ve `16.jpeg` ile karşılaştır; Chromium ve Firefox.

**Ara kontrol:** bütün Vitest testleri, lint, build. Müşteri ve yönetici iptali sitede baştan sona denenir.

- [ ] **Görev 73: uçtan uca test ve belgeler** (72'den sonra)
  - `e2e/shop.spec.ts`: müşteri iptal eder, stok geri gelir; yönetici teslim edilmiş siparişi bir adedi kırık olarak iptal eder; müşteri `Mağaza iptal etti` yazısını görür, nedeni görmez.
  - `SPEC.md`: V16 bölümü üstteki bölümlere işlenir. `README.md`, `plan.md`, gerekirse `CLAUDE.md` güncellenir.
  - Dene: `npm run e2e` art arda 3 kez; README adımları temiz kopyada.

**Son kontrol:** aşağıdaki listenin her satırı. Sonra kullanıcı onayı, ardından `main` için PR.

- [ ] Uçtan uca test iki iptali de baştan sona dener.
- [ ] Aynı anda gelen iki iptal stoku bir kez artırır; aynı anda gelen iptal ve kargoya vermeden yalnızca biri geçer.
- [ ] Müşteri yanıtlarının hiçbirinde stok nedeni ve not yoktur; notlar log'da yoktur.
- [ ] V15 verisi sıfırlamadan açılır, eski siparişler değişmez.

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
- [x] Görev 57-63: ürün, stok ve kategori yönetimi (V14)
- [x] Görev 64-68: fotoğraf yükleme (V15)
