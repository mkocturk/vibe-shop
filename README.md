# vibe-shop

Go ile yazılmış küçük bir e-ticaret API'si: ürünler, sepet ve sipariş.

## Çalıştır

Gerekenler: [Git](https://git-scm.com/downloads) ve [Docker Desktop](https://www.docker.com/products/docker-desktop/) (Linux'ta Docker Engine ve Compose eklentisi). Go ya da PostgreSQL kurman gerekmez.

1. Docker'ı aç ve şunu çalıştır:
   ```
   git clone https://github.com/mkocturk/vibe-shop.git
   cd vibe-shop
   docker compose up --build
   ```
2. `listening on :8080` yazısını görünce tarayıcıda aç: <http://localhost:8080/api/products>

Üç ürün görüyorsan hazırsın. İlk açılış indirme yüzünden birkaç dakika sürebilir.

| Ne yapmak istiyorsun | Komut |
|---|---|
| Durdurmak | `Ctrl+C`, sonra `docker compose down` (veriler kalır) |
| Kodu değiştirdikten ya da `git pull`'dan sonra açmak | `docker compose up --build` |
| Her şeyi sıfırlamak | `docker compose down -v` (**bütün sepet ve siparişler silinir**) |

## Ayarlar

Varsayılan ayarlarla `.env` gerekmez. Port, veritabanı adı, kullanıcı ya da parolayı değiştirmek için kök klasörde `cp .env.example .env` çalıştır ve `.env`'i düzenle. `.env` git'e girmez.

Veritabanı adı, kullanıcı ve parola yalnızca veritabanı ilk kez oluşurken uygulanır. Sonradan değiştirirsen `docker compose down -v` ile sıfırla (**bütün veriler silinir**).

`go run .` `.env`'i okumaz. `.env`'de bir `DB_` ayarını değiştirdiysen adresi kendin ver (Linux ve macOS):

```
DATABASE_URL='postgres://KULLANICI:PAROLA@127.0.0.1:PORT/AD?sslmode=disable' go run .
```

## İstekleri dene

`backend/api.http` dosyasında bütün istekler hazır. VS Code'da **REST Client** eklentisini kur, dosyayı aç ve isteğin üstündeki "Send Request"e bas. GoLand ve IntelliJ IDEA Ultimate'ta eklenti gerekmez.

Adreslerin ve hataların tam listesi: [SPEC.md](SPEC.md)

## Kod yaz

[Go 1.27](https://go.dev/dl/) kur. Veritabanını Docker'da, API'yi bilgisayarında çalıştır:

```
docker compose up -d db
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
| `port is already allocated` ya da `address already in use`, **8080** | `.env.example`'ı `.env` adıyla kopyala, içinde `API_PORT=8081` yap. Adres `localhost:8081` olur; `api.http`'deki `@host`'u da değiştir. |
| Aynı hata, **5432** | Bilgisayarında başka bir PostgreSQL açık. Onu kapat ya da aynı şekilde `.env`'de `DB_PORT=5433` yap. `go run .` kullanacaksan "Ayarlar" bölümüne bak. |
| `password authentication failed` ya da `database "..." does not exist` | Veritabanı eski ayarlarla oluşmuş. `.env`'i eski haline getir ya da `docker compose down -v` ile sıfırla (**bütün veriler silinir**). |
| Başka bir şey | `docker compose logs` çıktısını ekiple paylaş. |

Yalnızca yerel geliştirme içindir: varsayılan parola herkese açık, API'de giriş yok. İnternete açma.
