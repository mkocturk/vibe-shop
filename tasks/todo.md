# Görevler

## V7 · Giriş ve yetki
Kurallar `SPEC.md`'de, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, curl, `test-log.md`, ayrı commit. `api.http` her görevde güncellenir.

- [x] **Görev 16: kayıt ve giriş**
  - `POST /api/register` ve `POST /api/login` spec'teki yanıtları ve `400`, `401`, `409` hatalarını döner; aynı anda gelen iki aynı kayıttan biri `409` alır.
  - Veritabanında parola yoktur, aynı parolanın iki özeti farklıdır. `JWT_SECRET` yoksa rastgele üretilir, 32 karakterden kısaysa sunucu açılmaz.
  - Dosyalar: `store/users.go`, `handlers/auth.go`, testleri, `main.go`, `go.mod`, `compose.yaml`, `.env.example`
  - Dene: kayıt ol, giriş yap, yanlış parolayla `401` al; `psql` ile `users`'ta parolanın görünmediğine bak; kısa `JWT_SECRET` ile sunucunun açılmadığını gör.
- [x] **Görev 17: yönetici ve ürün yetkisi** (16'dan sonra)
  - Sunucu yönetici yoksa `ADMIN_USERNAME` ve `ADMIN_PASSWORD` ile ekler, varsa dokunmaz; geçersiz ya da müşteriye ait adda açılmaz.
  - Ürün ekleme, değiştirme ve silme: tokensız `401`, müşteriyle `403`, yöneticiyle çalışır. Bozuk, süresi dolmuş, başka algoritmayla imzalanmış ve kullanıcısı olmayan token `401`. Ürünleri görmek girişsiz kalır.
  - Dosyalar: `store/users.go`, `handlers/auth.go`, `main.go`, ürün testleri, `compose.yaml`, `.env.example`
  - Dene: aynı ürünü tokensız, müşteri ve yönetici olarak eklemeyi dene (`401`, `403`, `201`); sunucuyu yeniden başlat, ikinci yönetici oluşmadığına bak.

**Ara kontrol:** kullanıcı giriş ve ürün yönetimini dener.

- [x] **Görev 18: kişisel sepet ve sipariş verme** (17'den sonra)
  - `/api/cart` adresleri ve gövdesiz `POST /api/orders` giriş ister, yalnızca giriş yapanın sepetinde çalışır; `/api/carts` adresleri `404` döner.
  - V4-V6'nın sepet ve sipariş kuralları (toplama, 100 sınırı, aynı anda istekler, tek sipariş) yeni adreslerde de test edilir.
  - Eski veritabanında sunucu açılmaz ve ne yapılacağını yazar.
  - Dosyalar: `store/carts.go`, `store/orders.go`, `store/products.go`, handler'ları, testleri, `main.go`
  - Dene: iki müşteriyle ayrı sepet doldur, birinin siparişi ötekinin sepetini değiştirmesin; V6 ile oluşmuş geçici bir veritabanında sunucunun açılmadığını gör.
  - En büyük görev budur. Bölünmez: sepet tablosu değişince sipariş verme de aynı anda değişmek zorunda, yoksa arada proje çalışmaz.
- [x] **Görev 19: siparişi yalnızca sahibi ve yönetici görür** (18'den sonra)
  - `GET /api/orders/{id}`: sahibi ve yönetici `200`, başka müşteri `404`, tokensız `401`. Başkasının siparişiyle olmayan siparişin yanıtı aynıdır.
  - Dosyalar: `store/orders.go`, `handlers/orders.go`, testi, `main.go`
  - Dene: aynı siparişi sahibi, başka müşteri, yönetici olarak ve tokensız aç.
- [x] **Görev 20: belgeler** (19'dan sonra)
  - `README.md`: terminalden ve `api.http` ile yönetici ve müşteri girişi; V7 öncesi veritabanını sıfırlama ve `before V7` hatası; `.env`'deki `ADMIN_` ve `JWT_SECRET` ayarları. "API'de giriş yok" cümlesi gider.
  - `SPEC.md`: V7 bölümü ilgili bölümlere işlenir ve kalkar; eski `/api/carts` adresleri ve "Giriş yok" kuralı gider. Bugünkü her kural kalır.
  - `CLAUDE.md`: izinli kütüphanelere `golang-jwt` eklenir; giriş isteyen route'un `WithUser` ya da `WithAdmin` ile kaydedildiği yazılır.
  - `plan.md`: V7'nin kalıcı kararları kalır, biten işin riskleri gider.
  - Dene: README adımları GitHub'dan alınmış temiz bir kopyada, `.env` olmadan; `api.http`'deki her istek başlığında yazan kodu döner; V6 veritabanıyla README'nin söylediği hata ve çözüm görülür.
  - Dosyalar: `README.md`, `SPEC.md`, `CLAUDE.md`, `tasks/plan.md`

**Son kontrol:** aşağıdaki maddeler tek tek; testler `-race` ile; derlenmiş sunucu ve veritabanı kapatılıp açılarak. Sonra kullanıcı onayı, ardından `main` için PR.
- [x] `SPEC.md`'deki iki tablonun her satırı test edilir; token süresi ve başka algoritmayla imzalanmış token dahil.
- [x] Bir müşteri, başka müşterinin sepetini ve siparişini hiçbir adresle göremez ve değiştiremez.
- [x] Veritabanında parolanın kendisi yoktur ve aynı parolayı seçen iki kullanıcının özeti farklıdır; ikisi de test edilir.
- [x] `.env` olmadan `docker compose up --build` açılır; yönetici girişiyle ürün eklenebilir.
- [x] `README.md`, `.env.example` ve `api.http` yeni akışı anlatır.

## Tamamlanan
- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5-9: sepet (V4)
- [x] Görev 10-12: sipariş (V5)
- [x] Görev 13-15: ürün ekleme, güncelleme, silme (V6)
