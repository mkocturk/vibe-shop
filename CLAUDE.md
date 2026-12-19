# CLAUDE.md

Go ile yazılmış bir e-ticaret JSON API'si. **Önce `SPEC.md`'yi oku.** Teknik kararlar `tasks/plan.md`'de, görevler `tasks/todo.md`'de, test sonuçları `tasks/test-log.md`'de.

## Komutlar
`backend/` içinden:
```
go test ./...                                 # tüm testler, Docker çalışıyor olmalı
go test ./internal/handlers -run TestHealth   # tek test ya da bir grup
gofmt -l .                                    # hiçbir şey yazdırmamalı
go vet ./...
go build -o /dev/null .                       # `go build ./...` kullanma, klasöre binary bırakır
go run .                                      # sunucu, :8080; veritabanı açık olmalı, giriş için Keycloak da
```

Kök klasörde `docker compose up --build` API'yi, veritabanını ve Keycloak'ı birlikte açar (`README.md`).

## Kod kuralları
- HTTP için yalnızca standart kütüphane. İzinli dış kütüphaneler: GORM, PostgreSQL sürücüsü, `golang-jwt`, testlerde `testcontainers-go`.
- Handler'lar ve store düz fonksiyonlardır; interface ve dependency injection yok.
- Route'lar `main.go`'da metotla kaydedilir (`"GET /health"`). 405'i Go döner, handler metodu kontrol etmez.
- Testler handler'ı doğrudan çağırmaz, `health_test.go`'daki `newMux()` üzerinden gider. Yeni route'u hem `main.go`'ya hem oraya ekle.
- Giriş isteyen route `WithUser`, yönetici isteyen `WithAdmin` ile kaydedilir; handler kullanıcıyı parametre olarak alır.
- Hesaplar ve parolalar yalnızca Keycloak'tadır, ayarı `keycloak/vibe-shop-realm.json`. Testler token'ı `auth_test.go`'daki `tokenFor` ile kendisi imzalar, Keycloak açmaz.
- Hatalar `http.Error` ile düz metin döner. Veritabanı hatası yalnızca log'a yazılır. Parola ve token log'a yazılmaz.
- Para kuruş cinsinden tam sayıdır, asla float değil.
- `backend/` dışına (`keycloak/` yalnızca ayar içindir) kod, hiçbir yere gerçek parola ya da anahtar koyma.

## Çalışma kuralları
- Sürüm sırası: spec → plan → görevler → son kontrol → kullanıcı onayı. Onay gelmeden sonraki sürüme geçme.
- Her görev: önce başarısız test → kod → testler, `gofmt`, `go vet`, build temiz → curl → sonuçları `tasks/test-log.md`'ye yaz → ayrı commit.
- `vibe-shop-db`'yi kullanıcı deneyip onay vermeden kapatma.
- Yeni özellikleri `SPEC.md`'ye ekle, ayrı `SPEC-<özellik>.md` açma.
- Tasarım sorularını tek tek ve çoktan seçmeli sor, cevabı bekle. Boşlukları kendin doldurma.
- Önce sor: yeni dış kütüphane, yeni tablo, yeni route, klasör yapısında değişiklik.
