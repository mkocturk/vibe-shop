# Görevler

## V15 · Fotoğraf yükleme
Kurallar `SPEC.md`'de, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, gerçek deneme (API için curl, arayüz için tarayıcı), `test-log.md`, ayrı commit.

- [x] **Görev 64: fotoğraf kaydetme, okuma, silme (API)**
  - `product_photos` tablosu ve üç route. Tür içerikten anlaşılır; boş, 1 MB'tan büyük ve başka türde dosya `400`. `401`, `403` ve iki ayrı `404` spec'teki gibi.
  - Ürün yanıtlarında `photo_url`; fotoğraf değişince `v` değişir. Doğru `v` uzun süre saklanır, eski ya da eksik `v` saklanmaz.
  - Ürün silinince fotoğrafı da silinir; aynı anda gelen yükleme ve silme sahipsiz fotoğraf ya da `500` bırakmaz.
  - Dosyalar: `store/photos.go`, `store/products.go`, `handlers/photos.go`, `handlers/helpers.go`, `photos_test.go`, `main.go`, `health_test.go`, `api.http`
  - Dene: curl ile üç tür, tam 1 MB ve bir bayt fazlası, adı `.jpg` olan metin; üç kimlik.
- [x] **Görev 65: sepet, sipariş ve örnek fotoğraflar (API)** (64'ten sonra)
  - Sepet ve sipariş kalemlerinde `photo_url`; sipariş verme, müşteri ve yönetici yanıtlarının hepsinde. Silinen üründe `null`.
  - Yeni mağaza üç örnek fotoğrafla açılır. V14 veritabanında 1, 2 ve 3 numaralı ürünler fotoğraflarını bir kez alır; kaldırılan geri gelmez.
  - Dosyalar: `store/photos/` (üç dosya), `store/photos.go`, `store/products.go`, `store/carts.go`, `store/orders.go`, testleri
  - Dene: V14 verisinin kopyasıyla aç, birini kaldır, yeniden başlat; 10.000 ürün ve fotoğrafla liste süresi, V14 ile yan yana.

**Ara kontrol:** bütün Go testleri `-race` ile, `api.http`'deki her istek. Site bu noktada V14'teki gibi çalışır.

- [x] **Görev 66: fotoğrafları gösterme (site)** (65'ten sonra)
  - Kart, ürün sayfası, sepet, siparişler ve yönetim tablosu (40 piksel) `photo_url`'i gösterir. Fotoğraf yoksa ya da yüklenemezse gri kutu. `defter.webp` siteden silinir; `tisort.webp` ve `kupa.webp` ana sayfanın üstündeki tanıtım alanı için kalır.
  - Dosyalar: `src/components/ProductPhoto.tsx` ve onu kullanan dört dosya, `src/pages/AdminProducts.tsx`, `src/lib/api.ts`, `src/test/helpers.tsx`, `src/assets/`, testleri
  - Dene: dik ve yatay fotoğraf, silinmiş ürünlü eski sipariş, ikinci açılışta yeniden indirilmediği; Chromium ve Firefox.
- [x] **Görev 67: seçme, değiştirme, kaldırma (site)** (66'dan sonra)
  - Formda önizleme ve düğmeler; yeni üründe de. `Kaydet` ile geçerli olur, `İptal` geri alır. Tarayıcı 1200 piksele küçültür, saydam yer beyaz olur.
  - Ürün kaydedilip fotoğraf kaydedilemezse mesaj çıkar, seçim kalır, yeniden basmak ikinci ürün eklemez. Stok uyarısında fotoğraf gönderilmez.
  - Dosyalar: `src/lib/photo.ts`, `src/components/PhotoField.tsx`, `src/components/ProductForm.tsx`, `src/pages/AdminProducts.tsx`, `src/lib/api.ts`, testleri
  - Dene: 4000 piksellik ve yan çekilmiş telefon fotoğrafı, saydam PNG, bozuk dosya, aynı dosyayı iki kez seçme, çift tık, klavye, fotoğraf isteği başarısızken; `13.jpeg` ile karşılaştır; Chromium ve Firefox.

**Ara kontrol:** bütün Vitest testleri, lint, build. Yönetici yükler, müşteri görür.

- [x] **Görev 68: uçtan uca test ve belgeler** (67'den sonra)
  - `e2e/shop.spec.ts`: yönetici fotoğraflı ürün ekler, müşteri kartta, sepette ve siparişte görür; yönetici değiştirir, sonra kaldırır.
  - `SPEC.md`: V15 bölümü üstteki bölümlere işlenir; "Ne zaman biter" listesi aşağıdadır. `README.md`, `plan.md`, gerekirse `CLAUDE.md` güncellenir.
  - Dene: `npm run e2e` art arda 3 kez; README adımları temiz kopyada.

**Son kontrol:** aşağıdaki listenin her satırı. Sonra kullanıcı onayı, ardından `main` için PR.

- [x] Uçtan uca test fotoğraf eklemeyi, görmeyi, değiştirmeyi ve kaldırmayı baştan sona dener.
- [x] En az 4000 piksellik fotoğraf ve saydam PNG, Chromium ve Firefox'ta yüklenir.
- [x] Adı `.jpg` olan ama fotoğraf olmayan dosyayı API de reddeder.
- [x] V14 verisi sıfırlamadan açılır, üç örnek fotoğraf yerinde kalır; kaldırılan geri gelmez.
- [x] 10.000 ürün ve fotoğrafla ürün listesi V14'teki hızında kalır.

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
