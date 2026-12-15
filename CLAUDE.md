# CLAUDE.md

vibe-shop: Go ile yazılmış, curl ile kullanılan bir e-ticaret JSON API'si. Kod `backend/` altında.

**Önce `SPEC.md`'yi oku:** ne yapılacağı, API, kurulum ve hangi sürümde olduğumuz orada.
Plan `tasks/plan.md`'de, görevler `tasks/todo.md`'de.

## Komutlar
`backend/` içinden:
```
go test ./...                                 # tüm testler (V3'ten itibaren Docker çalışıyor olmalı)
go test ./internal/handlers -run TestHealth   # tek test ya da bir grup
gofmt -l .                                    # hiçbir şey yazdırmamalı
go vet ./...
go build -o /dev/null .                       # `go build ./...` kullanma, klasöre binary bırakır
go run .                                      # sunucu, :8080
```

## Kod kuralları
- HTTP için yalnızca standart kütüphane. İzinli dış kütüphaneler: GORM, onun PostgreSQL sürücüsü ve testlerde `testcontainers-go`.
- Route'lar `main.go`'da metotla birlikte kaydedilir: `http.HandleFunc("GET /health", handlers.Health)`. 405'i Go kendisi döner, handler metodu kontrol etmez.
- Handler'lar ve store düz fonksiyonlardır; interface ve dependency injection yok.
- Hatalar `http.Error` ile düz metin döner. Veritabanı hatası log'a yazılır, kullanıcıya gösterilmez.
- Para kuruş cinsinden tam sayıdır, asla float değil.
- Testler handler'ı doğrudan çağırmaz, `main.go`'dakiyle aynı desenlerle kurulmuş bir `ServeMux` üzerinden gider (bkz. `health_test.go`). Yoksa 405 test edilmemiş olur.

## Çalışma kuralları
- Her sürümün sırası: spec → plan → önce başarısız test, sonra kod → curl kontrolü → kullanıcı onayı. Onay gelmeden sonraki sürüme geçme.
- Kontrol bitince `vibe-shop-db`'yi açık bırak. Kullanıcı kendisi deneyip onay vermeden kapatma.
- V3'ten itibaren her görev ayrı bir commit olur.
- Yeni özellikleri `SPEC.md`'ye ekle, ayrı `SPEC-<özellik>.md` dosyası açma.
- Tasarım sorularını tek tek ve çoktan seçmeli sor, cevabı bekle. Boşlukları kendin doldurma.
- Önce sor: başka bir dış kütüphane, yeni tablo, yeni route, klasör yapısında değişiklik.
