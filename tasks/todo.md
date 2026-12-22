# Görevler

## V10 · Web arayüzü
Kurallar `SPEC.md`'nin V10 bölümünde, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, gerçek deneme (API için curl, arayüz için tarayıcı), `test-log.md`, ayrı commit.

- [x] **Görev 30: `GET /api/orders`**
  - Giriş yapanın kendi siparişleri, en yenisi üstte, kalemleri ve toplamlarıyla; yoksa `[]`. Yönetici de yalnızca kendininkileri görür.
  - Token yoksa `401`, anahtar yokken `503`.
  - Dosyalar: `store/orders.go`, `handlers/orders.go`, `main.go`, testleri, `api.http`
  - Dene: iki müşteriyle sipariş ver, her biri yalnızca kendininkini görsün.
- [x] **Görev 31: iskelet ve ürün listesi**
  - `frontend/`: Vite, TypeScript, Tailwind, shadcn/ui, Vitest. Üst menü ve tasarım 1'deki ana sayfa, gerçek API'den.
  - Stokta ve tükendi kartları, fotoğraf ya da yer tutucu, yükleniyor, boş ve hata durumu. Bilinmeyen adres bulunamadı sayfasını açar.
  - `CLAUDE.md`: `frontend/` izni, komutları ve izinli kütüphaneleri.
  - Dosyalar: `frontend/` iskeleti, `src/pages/Products.tsx`, `src/lib/api.ts`, testleri, `CLAUDE.md`, `.gitignore`
  - Dene: `npm run dev` ile aç, tasarımla yan yana karşılaştır; API'yi kapat, hata mesajı çıksın.
- [x] **Görev 32: Docker** (31'den sonra)
  - `docker compose up --build` siteyi `localhost:3000`'de açar; `/api` çalışır, alt adresi yenilemek `404` vermez. `WEB_PORT` ve `KEYCLOAK_PORT` değişince de çalışır.
  - Dosyalar: `frontend/Dockerfile`, `frontend/nginx.conf.template`, `compose.yaml`, `.env.example`, `frontend/public/config.json`
  - Dene: ayrı projeyle, varsayılan olmayan portlarla aç.
- [x] **Görev 33: giriş** (32'den sonra)
  - `vibe-shop-web` istemcisi; `/giris`, `Giriş yap`, `Hesap oluştur`, menüde kullanıcı adı, `Çıkış yap`.
  - Sayfa yenilenince oturum sürer. Token diske ve log'a yazılmaz. Keycloak kapalıyken ürünler görünür.
  - Giriş isteyen sayfa `/giris`'e yollar, girişten sonra geri döner.
  - Dosyalar: `keycloak/vibe-shop-realm.json`, `src/lib/auth.ts`, `src/pages/Login.tsx`, menü, testleri
  - Dene: gerçek Keycloak ile Chromium ve Firefox'ta kayıt, yenileme, çıkış; `vibe-shop-web` ile parolayla token alınamasın.

- [x] **Görev 33a: üç düzeltme** (33'ten sonra)
  - API veritabanına sınırlı sayıda bağlantı açar, fazla istek bekler. Sunucuda zaman aşımı süreleri. nginx'te gzip.
  - Dene: 300 eşzamanlı istekte hata olmasın; yarım bırakılan istek kapansın; JavaScript sıkıştırılmış gelsin.

- [x] **Görev 33b: girişi sadeleştirme** (kullanıcı isteği)
  - Keycloak `localhost:3000/auth` altında; `8081` müşteriye görünmez. `/giris` sayfası, `config.json` ve dönüş adresi kontrolü silinir. Giriş sayfası sitenin renklerinde.
  - Dene: Chromium ve Firefox'ta kayıt, yenileme, geri tuşu, çıkış; panel siteden açılmasın; Keycloak kapalıyken mesaj hemen çıksın.

- [x] **Görev 33c: giriş penceresi** (kullanıcı isteği)
  - Keycloak'ın formu sitenin üstünde bir pencerede açılır, sayfadan ayrılmadan giriş ve kayıt yapılır.
  - Dene: Chromium ve Firefox'ta kayıt, hatalı parola, `Esc`, giriş, çıkış; Keycloak kapalıyken mesaj.

- [x] **Görev 33d: giriş penceresi siteyle uyumlu** (kullanıcı isteği)
  - Yazı tipi, kutular, butonlar, boşluklar ve Türkçe metinler siteyle aynı.
  - Dene: giriş, kayıt ve hata ekranları sitenin yanında; Chromium ve Firefox'ta bütün akış.

**Ara kontrol:** kullanıcı siteyi açar, ürünleri görür, kayıt olup giriş yapar. Keycloak verisi için panel ya da sıfırlama kararını burada verir.

- [x] **Görev 34: ürün detayı ve sepete ekleme** (33'ten sonra)
  - Tasarım 2: adet seçici 1-100, `Sepete ekle`; listedeki buton da çalışır, menüdeki adet güncellenir. Stok yetmezse ve 100 sınırı aşılırsa Türkçe mesaj.
  - Girişsiz ekleme giriş penceresini açar, girişten sonra bir kez ekler.
  - Dosyalar: `src/pages/Product.tsx`, `src/lib/cart.tsx`, `src/lib/api.ts`, testleri
  - Dene: girişsiz 2 adet ekle, giriş yap, sepette 2 olsun; yenile, yine 2 olsun.
- [x] **Görev 35: sepet** (34'ten sonra)
  - Tasarım 3: adet değiştirme, çıkarma, toplam, `Siparişi ver`. Stok yetmezse uyarı ve işaretli satır, sepet değişmez.
  - Çift tıklama ikinci sipariş göndermez.
  - Dosyalar: `src/pages/Cart.tsx`, testleri
  - Dene: yönetici stoku sepetteki adetten aza indirir, sipariş uyarı verir; adet azaltılınca geçer.
- [x] **Görev 36: siparişlerim** (30 ve 35'ten sonra)
  - Tasarım 4: solda liste, sağda seçilen sipariş. Sipariş verince burası açılır ve yenisi seçilidir. Ödeme ve teslim durumu yok.
  - Dosyalar: `src/pages/Orders.tsx`, testleri
  - Dene: iki sipariş ver, aralarında geç; yeni hesapta boş mesajı çıksın.

- [x] **Görev 36a: toparlama** (36'dan sonra, 37'den önce; davranış değişmez)
  - `orders.user_id` ve `cart_items.product_id` için indeks.
  - Backend'de ortak yardımcılar (`respond`, `readJSON`, `readPathID`) `carts.go`'dan ayrı bir dosyaya taşınır.
  - Arayüzde tekrar eden parçalar birleştirilir, `ComingSoon.tsx` silinir.
  - Dene: bütün testler değiştirilmeden geçsin; indeksler var olan veritabanına da eklensin.

**Ara kontrol:** kullanıcı baştan sona alışveriş yapar, tasarımlarla karşılaştırır.

- [x] **Görev 37: uçtan uca test** (36'dan sonra)
  - Tek komut (`npm run e2e`) ayrı bir Compose projesi açar, SPEC'teki ana akışı Chromium'da dener, sonra yalnızca kendi açtığını siler.
  - `localStorage` ve `sessionStorage`'da token olmadığını da kontrol eder.
  - Dosyalar: `frontend/e2e/`, `frontend/playwright.config.ts`, `package.json`
  - Dene: art arda 3 kez geçsin; kullanıcının volume'ları değişmesin.
- [ ] **Görev 38: belgeler** (37'den sonra)
  - `README.md`: site adresi, geliştirme adımları, eski Keycloak verisine istemci ekleme, sorun tablosu. `Makefile`: arayüz kontrolleri.
  - `SPEC.md`: V10 bölümü üstteki bölümlere işlenir; bitti listesi önce aşağıya taşınır. `plan.md`: kararlar kalıcı başlıklara taşınır.
  - Dene: README adımları temiz kopyada; `api.http`'deki her istek.

**Son kontrol:** aşağıdaki liste tek tek, Go testleri `-race` ile. Sonra kullanıcı onayı, ardından `main` için PR.

- [ ] `GET /api/orders` için Go testleri: sıralama, boş liste, başkasının siparişi görünmez, `401`, `503`.
- [ ] Vitest: her sayfanın dolu, boş, yükleniyor ve hata durumu; `409` mesajı; tükenen üründe pasif buton.
- [ ] Playwright, gerçek API ve Keycloak ile: kayıt ol, girişsizken ürün ekle, dönünce sepette bir kez görünsün, sipariş ver, siparişlerde görünsün, sayfayı yenile, oturum sürsün, çıkış yap.
- [ ] Token `localStorage`'a, `sessionStorage`'a ve log'a yazılmaz.
- [ ] Temiz bir kopyada README'deki adımlarla `http://localhost:3000` açılır.
- [ ] Önceki Go testleri ve `api.http` istekleri çalışmaya devam eder.

## Tamamlanan
- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5-9: sepet (V4)
- [x] Görev 10-12: sipariş (V5)
- [x] Görev 13-15: ürün ekleme, güncelleme, silme (V6)
- [x] Görev 16-20: giriş ve yetki, kişisel sepet (V7)
- [x] Görev 21-24: Keycloak ile giriş (V8)
- [x] Görev 25-29: stok (V9)
