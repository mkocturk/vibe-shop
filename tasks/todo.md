# Görevler

## V8 · Keycloak ile giriş
Kurallar `SPEC.md`'de, teknik kararlar `plan.md`'de. Her görev `CLAUDE.md`'deki adımlarla biter: önce başarısız test, temiz kontroller, curl, `test-log.md`, ayrı commit.

- [x] **Görev 21: Keycloak Docker ile açılır**
  - `docker compose up --build` elle kurulum olmadan Keycloak'ı da açar: `vibe-shop` alanı, `admin` rolü, curl istemcisi, 1 saatlik token, yalnızca ad ve parola isteyen kayıt formu ve kuralları.
  - Mağaza yöneticisi `.env`'den, yoksa `admin` / `admin1234` ile oluşur. Yeniden başlatınca kullanıcılar durur.
  - Kod değişmediği için birim testi yoktur; API ve eski giriş aynen çalışır. API, Keycloak'ın açılmasını beklemez. `make run` Keycloak'ı da açar.
  - Dosyalar: `compose.yaml`, `keycloak/vibe-shop-realm.json` (yeni klasör), `.env.example`, `Makefile`
  - Dene: kayıt sayfasından müşteri aç, kısa parola ve kötü adın reddedildiğini gör; müşteri ve yönetici için curl ile token al, içindeki veren, hedef, kimlik, rol ve süreye bak; özel karakterli bir `ADMIN_PASSWORD` dene.

**Ara kontrol:** kullanıcı kayıt sayfasını ve paneli dener.

- [x] **Görev 22: token doğrulama** (21'den sonra)
  - İmza, bitiş zamanı, veren ve hedef kontrol edilir; spec'teki altı kötü token'ın her biri reddedilir.
  - Anahtar hiç indirilemediyse ayrı bir hata döner ve adres gelince kendiliğinden düzelir; anahtar değişince yeni token kabul edilir; sahte token'lar 10 saniyede birden çok indirme yaptırmaz.
  - İndirme hatasının nedeni log'a yazılır, token yazılmaz.
  - Henüz hiçbir adrese bağlanmaz, eski giriş çalışır.
  - Dosyalar: `handlers/keycloak.go`, testi
  - Dene: Görev 21'deki Keycloak'ın gerçek anahtar listesi ve token'ıyla bir kez doğrula.
- [x] **Görev 23: Keycloak eski girişin yerine geçer** (22'den sonra)
  - Ürün yazma `admin` rolü, sepet ve sipariş geçerli giriş ister; token'sız `401`, müşteri `403`, anahtar yoksa `503`. Ürün okuma ve `/health` açık kalır. `/api/register` ve `/api/login` `404` döner.
  - `users` yalnızca numara ve Keycloak kimliği tutar; aynı anda gelen iki ilk istek tek satır ekler. V8'den önceki veritabanıyla sunucu açılmaz.
  - Veritabanı hatasında asıl hata log'a yazılır, token yazılmaz; V7'nin log testi buna çevrilir.
  - Parola özeti, `EnsureAdmin` ve `JWT_SECRET` kodu silinir. `api.http`'de kayıt ve giriş istekleri yerine Keycloak'tan token alma gelir. V7'nin sepet ve sipariş testleri yeni token'la geçer.
  - Dosyalar: `store/users.go`, `store/products.go`, `handlers/auth.go`, `handlers/carts.go`, `main.go`, testler, `compose.yaml`, `.env.example`, `api.http`
  - Dene: gerçek token'la ürün ekle (`401`, `403`, `201`), iki müşteriyle sepet ve sipariş; Keycloak'ı kapatıp aç; V7 veritabanıyla sunucunun açılmadığını gör.
  - En büyük görev budur. Bölünmez: `users` tablosu değişince eski giriş aynı anda çalışmaz olur.

**Ara kontrol:** kullanıcı yeni girişle ürün ekler ve sipariş verir. Kendi veritabanını sıfırlaması gerekir, önce sorulur.

- [x] **Görev 24: belgeler** (23'ten sonra)
  - `README.md` eski girişi hiçbir yerde anlatmaz (`/api/login`, `JWT_SECRET`, 24 saat, "Giriş sayfası yoktur"). Yerine: kayıt sayfası, curl ve `api.http` ile token alma, panel ve yeni yönetici ekleme.
  - `README.md`, ayarlar ve çalıştırma: `KEYCLOAK_PORT`; parolada kullanılmayan üç karakter; `go run .` için Keycloak da açılır, port değiştiyse `KEYCLOAK_ISSUER` verilir; Keycloak'ın bellek ihtiyacı ve ilk açılış süresi.
  - `README.md`, sorun tablosu: 8081 dolu, `before V8`, `503`, Keycloak açılmıyor. 8080 doluysa önerilen port 8090 olur.
  - `SPEC.md`: V8 bölümü yukarıdaki bölümlere işlenir ve kalkar; iki giriş adresi, `409` ve parola özeti kuralları gider. Bugünkü her kural kalır.
  - `CLAUDE.md`: Compose'un Keycloak'ı da açtığı, testlerin kendi token'ını imzaladığı, `keycloak/` klasörü; "özeti" sözcüğü gider. `plan.md`: V7 ve V8 giriş kararları tek bölümde birleşir, eskiyenler ve riskler gider.
  - Dosyalar: `README.md`, `SPEC.md`, `CLAUDE.md`, `tasks/plan.md`
  - Dene: README adımları GitHub'dan alınmış temiz kopyada, `.env` olmadan; `api.http`'deki her istek başlığındaki kodu döner; `KEYCLOAK_PORT` ve `API_PORT` değiştirilmiş `.env` ile giriş yine çalışır.

**Son kontrol:** aşağıdaki maddeler tek tek, testler `-race` ile. Sonra kullanıcı onayı, ardından `main` için PR.
- [x] Testler: ürün yazma token'sız `401`, müşteriyle `403`, yöneticiyle `201`/`200`/`204`; ürün okuma token'sız `200`.
- [x] Testler: süresi dolmuş, yanlış anahtarla imzalı, başka yerden verilmiş, hedefi başka, bitiş zamanı olmayan ve `RS256` dışında imzalı token'ların her biri `401`.
- [x] Testler: anahtar hiç indirilemediyse `503`, adres düzelince aynı sunucu çalışır; anahtar değişince yeni token kabul edilir.
- [x] Testler: kişinin aynı anda gelen iki ilk isteği tek kullanıcı ekler; sepet ve siparişin V7 testleri Keycloak token'ıyla geçer.
- [x] Gerçek Keycloak ile, boş veritabanında ve `.env` olmadan: kayıt sayfasından müşteri açılır, curl ile token alınır, yönetici ürün ekler, müşteri `403` alır ve sipariş verir.
- [x] Keycloak kapatılıp açılır, yeniden başlatılır: kullanıcılar durur, eldeki token'lar çalışır.
- [x] `README.md`, `api.http`, `.env.example` ve `CLAUDE.md` yeni girişe göre güncellenir. Parola ve token log'a yazılmaz.

## Tamamlanan
- [x] Görev 1-2: iskelet ve `GET /health` (V1, V2)
- [x] Görev 3-4: ürünleri PostgreSQL'den okuma (V3)
- [x] Görev 5-9: sepet (V4)
- [x] Görev 10-12: sipariş (V5)
- [x] Görev 13-15: ürün ekleme, güncelleme, silme (V6)
- [x] Görev 16-20: giriş ve yetki, kişisel sepet (V7)
