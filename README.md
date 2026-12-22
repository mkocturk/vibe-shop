# vibe-shop

Go ile yazılmış küçük bir e-ticaret API'si: ürünler, kullanıcılar, sepet ve sipariş.

## Çalıştır

Gerekenler: [Git](https://git-scm.com/downloads) ve [Docker Desktop](https://www.docker.com/products/docker-desktop/) (Linux'ta Docker Engine ve Compose eklentisi). Go ya da PostgreSQL kurman gerekmez.

1. Docker'ı aç ve şunu çalıştır:
   ```
   git clone https://github.com/mkocturk/vibe-shop.git
   cd vibe-shop
   docker compose up --build
   ```
2. `listening on :8080` yazısını görünce tarayıcıda aç: <http://localhost:8080/api/products>

Üç ürün görüyorsan hazırsın. İlk açılış indirme yüzünden birkaç dakika sürebilir. Girişi yapan Keycloak, API'den yarım dakika kadar sonra hazır olur ve yaklaşık 600 MB bellek kullanır.

| Ne yapmak istiyorsun | Komut |
|---|---|
| Durdurmak | `Ctrl+C`, sonra `docker compose down` (veriler kalır) |
| Kodu değiştirdikten ya da `git pull`'dan sonra açmak | `docker compose up --build` |
| Her şeyi sıfırlamak | `docker compose down -v` (**hesaplar dahil bütün veriler silinir**) |

**V8'den önce de kullandıysan:** eski veritabanı yeni sürümle açılmaz. `git pull`'dan sonra bir kez `docker compose down -v` çalıştır (**bütün veriler silinir**), sonra `docker compose up --build`.

## Giriş yap

Ürünleri herkes görür. Sepet ve sipariş için giriş yapmak, ürünleri değiştirmek için yönetici olmak gerekir. Hesapları ve parolaları [Keycloak](https://www.keycloak.org) tutar: ondan bir token alır, isteklere onu eklersin. Token 1 saat geçerlidir.

- **Müşteri hesabı:** <http://localhost:3000> adresini aç, `Giriş yap`'a, sonra `Hesap oluştur`'a bas. Ad 3-30 karakterdir (`a-z`, `0-9`, `-`, `_`), parola en az 8.
- **Yönetici hesabı** hazır gelir: `admin` / `admin1234`.

En kolayı `backend/api.http` dosyasıdır, bütün istekler hazır. VS Code'da **REST Client** eklentisini kur, dosyayı aç ve isteğin üstündeki "Send Request"e bas. GoLand ve IntelliJ IDEA Ultimate'ta eklenti gerekmez.

1. **Müşteri:** "Giriş yap" isteğine kendi adını ve parolanı yaz, gönder. Yanıttaki `access_token` değerini dosyanın başındaki `@user =` satırına yapıştır.
2. **Yönetici:** "Yönetici girişi"ni gönder, `access_token` değerini `@admin =` satırına yapıştır.

Terminalden (Linux ve macOS) yönetici olarak ürün eklemek:

```
curl localhost:8081/auth/realms/vibe-shop/protocol/openid-connect/token -d grant_type=password -d client_id=vibe-shop-cli -d username=admin -d password=admin1234
TOKEN='yanıttaki access_token'
curl localhost:8080/api/products -H "Authorization: Bearer $TOKEN" -d '{"name": "Kalem", "price": 1500, "stock": 40}'
```

Fiyat kuruştur: `1500`, 15,00 TL demektir. Stok zorunludur, 0-1.000.000. Stok adedini yalnızca yönetici görür, ürün listesini kendi token'ıyla isteyince; diğerleri yalnızca `in_stock` (var mı) görür. Sipariş verilince stok düşer. Adreslerin ve hataların tam listesi: [SPEC.md](SPEC.md)

**Başka birini yönetici yapmak:** <http://localhost:8081/auth/admin> adresine (site de açık olmalı, parola sayfası oradan gelir) `admin` / `admin1234` ile gir. "Manage realms"ten `vibe-shop`'u, "Users"tan kişiyi aç. "Role mapping" → "Assign role" → "Realm roles" ile `admin`'i işaretle, "Assign"a bas. Kişi yeni bir token alınca yönetici olur. Panelin üstündeki sarı "temporary admin" uyarısı yerel geliştirmede sorun değildir.

## Ayarlar

Varsayılan ayarlarla `.env` gerekmez. Port, veritabanı ya da yönetici ayarını değiştirmek için kök klasörde `cp .env.example .env` çalıştır ve `.env`'i düzenle. `.env` git'e girmez.

Veritabanı adı, kullanıcı ve parola yalnızca veritabanı ilk kez oluşurken uygulanır. Sonradan değiştirirsen `docker compose down -v` ile sıfırla (**bütün veriler silinir**).

`ADMIN_USERNAME` ve `ADMIN_PASSWORD` hem mağaza yöneticisi hem Keycloak paneli içindir. Yalnızca ilk açılışta uygulanır; sonradan değiştirmek var olan hesabı değiştirmez. Parolada `"`, `\` ve `$` kullanma, Keycloak bunlarla açılmayabilir.

`go run .` `.env`'i okumaz. `.env`'de bir `DB_` ayarını değiştirdiysen adresi kendin ver (Linux ve macOS):

```
DATABASE_URL='postgres://KULLANICI:PAROLA@127.0.0.1:PORT/AD?sslmode=disable' go run .
```

`WEB_PORT` ya da `KEYCLOAK_PORT`'u değiştirdiysen aynı şekilde ikisini de ver:

```
KEYCLOAK_ISSUER='http://localhost:WEB_PORT/auth/realms/vibe-shop' \
KEYCLOAK_KEYS_URL='http://localhost:KEYCLOAK_PORT/auth/realms/vibe-shop/protocol/openid-connect/certs' go run .
```

## Kod yaz

[Go 1.27](https://go.dev/dl/) kur. Veritabanını ve Keycloak'ı Docker'da, API'yi bilgisayarında çalıştır:

```
docker compose up -d db keycloak
cd backend
go run .
```

API zaten Docker'da açıksa önce `docker compose stop api` çalıştır, ikisi aynı portu kullanır.

Göndermeden önce `backend/` içinde:

```
go test ./...
go vet ./...
gofmt -l .
```

`make` kuruluysa aynı işlerin kısa yolları var: `make up`, `make down`, `make run`, `make check`. Tam liste için `make` yaz. Kurulu değilse (Windows'ta genelde yoktur) yukarıdaki komutlar yeter.

Testler için Docker açık olmalı; senin verilerine dokunmazlar. `gofmt -l .` hiçbir şey yazdırmamalı. Kod kuralları [CLAUDE.md](CLAUDE.md)'de.

## Çalışmadıysa

| Gördüğün | Çözüm |
|---|---|
| `Cannot connect to the Docker daemon` ya da `error during connect` | Docker açık değil. Docker Desktop'ı aç, hazır olmasını bekle, yeniden dene. |
| `permission denied` ve `docker.sock` (Linux) | `sudo usermod -aG docker $USER` çalıştır, oturumu kapatıp aç. |
| `unknown command: docker compose` ya da `unknown flag: --build` | Docker eski ya da Compose eklentisi yok. Docker'ı güncelle. |
| `no configuration file provided` | Yanlış klasördesin. `compose.yaml`'ın olduğu klasöre geç. |
| `port is already allocated` ya da `address already in use`, **8080** | `.env.example`'ı `.env` adıyla kopyala, içinde `API_PORT=8090` yap. Adres `localhost:8090` olur; `api.http`'deki `@host`'u da değiştir. |
| Aynı hata, **8081** | Aynı şekilde `.env`'de `KEYCLOAK_PORT=8091` yap. Bu belgedeki 8081'lerin ve `api.http`'deki `@login`'in yerine 8091 yaz. |
| Aynı hata, **5432** | Bilgisayarında başka bir PostgreSQL açık. Onu kapat ya da aynı şekilde `.env`'de `DB_PORT=5433` yap. `go run .` kullanacaksan "Ayarlar" bölümüne bak. |
| `password authentication failed` ya da `database "..." does not exist` | Veritabanı eski ayarlarla oluşmuş. `.env`'i eski haline getir ya da `docker compose down -v` ile sıfırla (**bütün veriler silinir**). |
| `this database is from before V8` | Veritabanı eski sürümden kalma. `docker compose down -v` ile sıfırla (**bütün veriler silinir**), sonra `docker compose up --build`. |
| `log in first` (`401`) | Token yok, yanlış ya da süresi dolmuş. Yeniden giriş yap, yeni `access_token`'ı yapıştır. `go run .` kullanıyor ve `WEB_PORT`'u ya da `KEYCLOAK_PORT`'u değiştirdiysen "Ayarlar" bölümüne bak. |
| `logins cannot be checked right now` (`503`) | Keycloak henüz açılmadı ya da kapalı. Yarım dakika bekleyip yeniden dene. Sürüyorsa `docker compose logs keycloak` çıktısına bak. |
| `localhost:8081` açılmıyor, Keycloak kapanıyor | `.env`'deki `ADMIN_PASSWORD`'de `"`, `\` ya da `$` varsa çıkar, `docker compose up --build` çalıştır. |
| `not enough stock` (`409`) | Sepetteki adet stoku geçiyor. Adeti azalt ya da yönetici stoku artırsın. |
| `stock must be between 0 and 1000000` (`400`) | Ürün eklerken ya da değiştirirken `"stock"` göndermedin. |
| `only an admin can do this` (`403`) | Müşteri token'ı kullanıyorsun. Yönetici olarak giriş yap. Yöneticilik yeni verildiyse yeni token al. |
| Başka bir şey | `docker compose logs` çıktısını ekiple paylaş. |

Yalnızca yerel geliştirme içindir: varsayılan parolalar herkese açık, bağlantı şifreli değil. İnternete açma.
