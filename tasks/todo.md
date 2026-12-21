# Görevler

## V9 · Stok
Kurallar `SPEC.md`'de, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, curl, `test-log.md`, ayrı commit. Her görev `api.http`'ye kendi isteklerini ekler.

- [x] **Görev 25: ürünün stoku**
  - `products.stock` eklenir; var olan ürünler 100 alır, boş veritabanındaki örnekler 100 ile gelir.
  - `POST` ve `PUT /api/products` gövdesinde `stock` zorunlu, 0-1.000.000; eksik, tam sayı değil ya da aralık dışı `400`.
  - Ürün listesi ve detayı herkese `in_stock` döner, adet dönmez. Ekleme ve değiştirme yanıtı (yalnız yönetici) adedi de döner.
  - Dosyalar: `store/products.go`, `handlers/products.go`, testleri, `api.http`
  - Dene: V8 veritabanıyla aç, eski ürünler 100; stoklu ürün ekle, `stock` olmadan `400`.
- [x] **Görev 26: yönetici adedi okurken görür** (25'ten sonra)
  - Ürün listesi ve detayı yönetici token'ıyla `stock` da döner; müşteri ve token'sız yalnızca `in_stock`.
  - Token gönderildiyse doğru olmalı: bozuk `401`, anahtar yokken `503`.
  - Dosyalar: `handlers/products.go`, `handlers/auth.go`, testleri, `api.http`
  - Dene: gerçek Keycloak ile müşteri ve yönetici token'ıyla listeyi al.

**Ara kontrol:** kullanıcı stok girer ve listede görür.

- [x] **Görev 27: sepete stoktan fazlası eklenmez** (25'ten sonra)
  - Ekleme ve adeti değiştirme, sepetteki adet stoku geçecekse `409`, `not enough stock: <ad>`; stoku 0 olan ürün eklenemez. Mesajda adet yok.
  - Hata sırası: `400` ve `404` önce, `409` en son. Aynı anda gelen iki ekleme birlikte stoku geçemez.
  - Dosyalar: `store/carts.go`, `handlers/carts.go`, testleri, `api.http`
  - Dene: stoku 2 olan ürünü 3 adet ekle.
- [x] **Görev 28: sipariş stoku düşer** (27'den sonra)
  - Sipariş verilirken stok yeniden kontrol edilir; yetmezse `409` ve sipariş, sepet, stok değişmez. Yetiyorsa stok düşer, hepsi tek işlem.
  - Son adede aynı anda gelen siparişlerden yalnızca biri geçer; stok 0'ın altına inmez. Yönetici stoku sepetteki adetten aza indirebilir, o sepetle sipariş `409`.
  - Dosyalar: `store/orders.go`, `handlers/orders.go`, testleri, `api.http`
  - Dene: iki müşteri aynı son ürünü sepete koyar, biri sipariş verir, diğeri `409` alır.

**Ara kontrol:** kullanıcı iki hesapla son ürünü almayı dener.

- [x] **Görev 29: belgeler** (28'den sonra)
  - `SPEC.md`: V9 bölümü yukarıdaki bölümlere işlenir ve kalkar; "Şimdilik yok"tan stok çıkar. "Bitti sayılması için" listesi önce aşağıdaki son kontrole taşınır.
  - `README.md`: ürün ekleme örneğinde `stock`, sorun tablosunda `409`. `plan.md`: V9 kararları kalıcı bölümlere taşınır.
  - Dosyalar: `SPEC.md`, `README.md`, `tasks/plan.md`
  - Dene: `api.http`'deki her istek başlığındaki kodu döner; README adımları temiz kopyada.

**Son kontrol:** aşağıdaki maddeler tek tek, testler `-race` ile. Sonra kullanıcı onayı, ardından `main` için PR.
- [x] Testler: `stock` olmadan, tam sayı olmadan, -1 ve 1.000.001 ile ürün ekleme ve değiştirme `400`; 0 ve 1.000.000 kabul.
- [x] Testler: ürün listesi ve detayı token'sız ve müşteriyle yalnızca `in_stock`, yöneticiyle `stock` da; bozuk token `401`, anahtar yokken `503`.
- [x] Testler: stoktan fazlasını sepete ekleme ya da adeti stokun üstüne çıkarma `409`; stoku 0 olan ürün eklenemez; mesajda adet yok.
- [x] Testler: stok yetmezken sipariş `409` ve hiçbir şey değişmez; yetince stok düşer; son adede aynı anda gelen siparişlerden yalnızca biri geçer.
- [x] Testler: V8 veritabanı açılınca eski ürünlerin stoku 100; boş veritabanında örnekler 100.
- [x] Gerçek API ile curl: yönetici stok girer, müşteri son adedi alır, sonraki müşteri `409` alır.
- [x] `README.md`, `api.http` ve `SPEC.md` stoka göre güncellenir.

## Tamamlanan
- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5-9: sepet (V4)
- [x] Görev 10-12: sipariş (V5)
- [x] Görev 13-15: ürün ekleme, güncelleme, silme (V6)
- [x] Görev 16-20: giriş ve yetki, kişisel sepet (V7)
- [x] Görev 21-24: Keycloak ile giriş (V8)
