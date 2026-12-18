# vibe-shop

Go ile yazılmış küçük bir e-ticaret API'si: ürünler, sepet ve sipariş. Veriler PostgreSQL'de durur.

## Çalıştır

Tek gereken [Docker Desktop](https://www.docker.com/products/docker-desktop/) (Linux'ta Docker Engine ve Compose eklentisi). Go ya da PostgreSQL kurman gerekmez.

1. Docker'ı aç.
2. Depoyu indir, klasörüne gir ve şunu çalıştır:
   ```
   docker compose up --build
   ```
3. `listening on :8080` yazısını görünce tarayıcıda aç: <http://localhost:8080/api/products>

Üç ürün görüyorsan hazırsın. İlk açılış indirme yüzünden birkaç dakika sürebilir. Tablolar ve örnek ürünler kendiliğinden oluşur.

| Ne yapmak istiyorsun | Komut |
|---|---|
| Durdurmak | `Ctrl+C`, sonra `docker compose down` (veriler kalır) |
| Kodu değiştirdikten ya da `git pull`'dan sonra açmak | `docker compose up --build` |
| Her şeyi sıfırlamak | `docker compose down -v` (**bütün sepet ve siparişler silinir**) |

## İstekleri dene

`backend/api.http` dosyasında bütün istekler hazır. VS Code'da **REST Client** eklentisini kur, dosyayı aç ve isteğin üstündeki "Send Request"e bas. GoLand ve IntelliJ IDEA Ultimate'ta eklenti gerekmez.

Adreslerin ve hataların tam listesi: [SPEC.md](SPEC.md)

## Kod yaz

[Go 1.27](https://go.dev/dl/) kur. Veritabanını Docker'da, API'yi bilgisayarında çalıştırmak daha hızlıdır:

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

Testler kendi geçici veritabanını açar, senin verilerine dokunmaz; yalnızca Docker açık olmalı. `gofmt -l .` hiçbir şey yazdırmamalı. Kod kuralları [CLAUDE.md](CLAUDE.md)'de, sıradaki işler [tasks/todo.md](tasks/todo.md)'de.

## Çalışmadıysa

| Gördüğün | Çözüm |
|---|---|
| `Cannot connect to the Docker daemon` ya da `error during connect` | Docker açık değil. Docker Desktop'ı aç, hazır olmasını bekle, yeniden dene. |
| `permission denied` ve `docker.sock` (Linux) | `sudo usermod -aG docker $USER` çalıştır, oturumu kapatıp aç. |
| `unknown command: docker compose` ya da `unknown flag: --build` | Docker eski ya da Compose eklentisi yok. Docker'ı güncelle. |
| `no configuration file provided` | Yanlış klasördesin. `compose.yaml`'ın olduğu klasöre geç. |
| `port is already allocated` ya da `address already in use`, **8080** | `compose.yaml`'ın yanına `.env` adlı bir dosya aç, içine `API_PORT=8081` yaz. Adres `localhost:8081` olur; `api.http`'deki `@host`'u da değiştir. |
| Aynı hata, **5432** | Bilgisayarında başka bir PostgreSQL açık. Onu kapat ya da `.env`'e `DB_PORT=5433` yaz. `go run .` kullanacaksan `DATABASE_URL`'i de ver: `postgres://postgres@127.0.0.1:5433/vibeshop?sslmode=disable` |
| Başka bir şey | `docker compose logs` çıktısını ekiple paylaş. |

Bu kurulum yalnızca yerel geliştirme içindir: veritabanında parola, API'de giriş yok. İkisine de yalnızca kendi bilgisayarından erişilir; internete açma.
