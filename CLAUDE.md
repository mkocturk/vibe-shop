# CLAUDE.md

Go ile yazılmış bir e-ticaret JSON API'si ve React ile yazılmış web arayüzü. **Önce `SPEC.md`'yi oku.** Teknik kararlar `tasks/plan.md`'de, görevler `tasks/todo.md`'de, test sonuçları `tasks/test-log.md`'de.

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

`frontend/` içinden (Node 24.15 ya da üstü, önce `npm ci`):
```
npm run dev                          # http://localhost:3000, /api isteklerini :8080'e iletir
npm test                             # Vitest
npx vitest run src/pages/Products    # tek dosya
npm run lint                         # hiçbir şey yazdırmamalı
npm run build                        # tür kontrolü (tsc) ve derleme
npm run e2e                          # gerçek API ve Keycloak ile bütün alışveriş, Docker açık olmalı
```

Kök klasörde `docker compose up --build` siteyi, API'yi, veritabanını ve Keycloak'ı birlikte açar (`README.md`).

## Kod kuralları (`backend/`)
- HTTP için yalnızca standart kütüphane. İzinli dış kütüphaneler: GORM, PostgreSQL sürücüsü, `golang-jwt`, testlerde `testcontainers-go`.
- Handler'lar ve store düz fonksiyonlardır; interface ve dependency injection yok.
- Route'lar `main.go`'da metotla kaydedilir (`"GET /health"`). 405'i Go döner, handler metodu kontrol etmez.
- Testler handler'ı doğrudan çağırmaz, `health_test.go`'daki `newMux()` üzerinden gider. Yeni route'u hem `main.go`'ya hem oraya ekle.
- Giriş isteyen route `WithUser`, yönetici isteyen `WithAdmin` ile kaydedilir; handler kullanıcıyı parametre olarak alır.
- Hesaplar ve parolalar yalnızca Keycloak'tadır, ayarı `keycloak/vibe-shop-realm.json`. Testler token'ı `auth_test.go`'daki `tokenFor` ile kendisi imzalar, Keycloak açmaz.
- Hatalar `http.Error` ile düz metin döner. Veritabanı hatası yalnızca log'a yazılır. Parola ve token log'a yazılmaz.
- Para kuruş cinsinden tam sayıdır, asla float değil.
- `backend/` ve `frontend/` dışına (`keycloak/` yalnızca ayar ve giriş formunun görünümü içindir) kod, hiçbir yere gerçek parola ya da anahtar koyma.

## Kod kuralları (`frontend/`)
- İzinli kütüphaneler: React, React Router, Tailwind CSS, shadcn/ui ve onun getirdikleri, `keycloak-js`; testlerde Vitest, Testing Library, Playwright.
- API'ye yalnızca `src/lib/api.ts` istek atar. API'nin İngilizce hata metni sayfada gösterilmez.
- Para hesaplanmaz, API'nin `*_text` alanları gösterilir.
- Keycloak ile yalnızca `src/lib/auth.ts` konuşur. Giriş isteyen sayfa `App.tsx`'te `RequireLogin` içine konur.
- Token yalnızca bellekte durur; `localStorage`'a, `sessionStorage`'a ya da log'a yazılmaz.
- `src/components/ui/` shadcn'den gelir: `npx shadcn add <ad>`.
- Testler sayfayı `src/test/helpers.tsx`'teki `open()` ile açar, API yanıtlarını `fakeApi()`, giriş durumunu `fakeAuth()` ile verir. `keycloak-js` yalnızca `auth.test.ts`'te taklit edilir.

## Çalışma kuralları
- Sürüm sırası: spec → plan → görevler → son kontrol → kullanıcı onayı. Onay gelmeden sonraki sürüme geçme.
- Her görev: önce başarısız test → kod → testler, `gofmt`, `go vet` (arayüzde lint), build temiz → curl ya da tarayıcı → sonuçları `tasks/test-log.md`'ye yaz → ayrı commit.
- `vibe-shop-db`'yi kullanıcı deneyip onay vermeden kapatma.
- Yeni özellikleri `SPEC.md`'ye ekle, ayrı `SPEC-<özellik>.md` açma.
- Tasarım sorularını tek tek ve çoktan seçmeli sor, cevabı bekle. Boşlukları kendin doldurma.
- Önce sor: yeni dış kütüphane, yeni tablo, yeni route, klasör yapısında değişiklik.
