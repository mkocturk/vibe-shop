# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Bu proje nedir

vibe-shop, Go ile yazılmış bir e-ticaret JSON API'sidir ve yalnızca curl ile kullanılır: arayüz, giriş ve ödeme yok. Kod `backend/` altındadır. Proje sürüm sürüm büyür: V1 iskelet, V2 `/health` (ikisi de tamam), V3 `products`, V4 `cart`, V5 `orders`.

**Tek doğruluk kaynağı `SPEC.md`'dir.** Her sürümün kararları, route'ları, durum kodları, dosya yapısı ve başarı kriterleri oradadır. Bir şeyi değiştirmeden önce onu oku. Mevcut sürümün planı `tasks/plan.md`'de, görev listesi `tasks/todo.md`'dedir.

## Komutlar

Hepsini `backend/` içinden çalıştır:

```
go test ./...                              # tüm testler
go test ./internal/handlers -run TestHealth   # tek test ya da bir grup test (regex ile)
gofmt -l .                                 # hiçbir şey yazdırmamalı
go vet ./...
go build -o /dev/null .                    # `go build ./...` kullanma: backend/ içine vibe-shop binary'si bırakır
go run .                                   # :8080'de sunucu (port sabit)
curl -i localhost:8080/health
```

## Mimari

- **Standart kütüphane + GORM + testcontainers.** `go.mod` (`module vibe-shop`, Go 1.27) içinde doğrudan bağımlılık olarak yalnızca `gorm.io/gorm`, `gorm.io/driver/postgres` ve testler için `testcontainers-go` (`modules/postgres` ile) olabilir (V3 ile gelir). Başka bağımlılık için önce kullanıcının onayı gerekir.
- **Yönlendirme:** `main.go` her route'u varsayılan mux'a Go 1.22+ metot desenleriyle kaydeder (`http.HandleFunc("GET /health", ...)`), sonra `ListenAndServe(":8080", nil)` çağırır. Yanlış metot mux'tan otomatik olarak 405 alır, bu yüzden handler'lar metodu kendileri kontrol etmez.
- **Handler'lar** (`internal/handlers`) düz `http.HandlerFunc`'tır; struct ya da dependency injection yok. Hata yanıtları JSON değil, `http.Error` ile düz metindir.
- **Store** (`internal/store`): ürünler yerel PostgreSQL'de durur (Docker container'ı `vibe-shop-db`, V3 ile gelir) ve GORM ile okunur. Interface yok, düz paket fonksiyonları var (ör. `store.Products()` ve `store.ProductByID(id)`). Kurulum komutları `SPEC.md`'de.
- **Para** kuruş cinsinden tam sayıdır (`19999` = 199,99 TL). Asla float kullanma.
- **Testler**, `main.go`'dakiyle aynı desenlerle kurulmuş bir `http.ServeMux` üzerinden gider (bkz. `health_test.go` içindeki `newMux()`). Böylece metot yönlendirmesi ve 405 yolu da test edilir; handler'ı doğrudan çağıran bir test bunları kapsamaz. V3'ten itibaren testler PostgreSQL'i `testcontainers-go` ile kendileri açar; Docker çalışıyor olmalı, `vibe-shop-db` gerekmez.

## Çalışma kuralları

- Her sürüm kendi döngüsünden geçer: önce spec, sonra plan, sonra TDD ile yapım (önce testin başarısız olduğunu gör), en sonda curl kontrolü ve kullanıcı incelemesi. Kullanıcı olmadan bir sonraki sürüme başlama.
- Yeni özellikler için kökteki `SPEC.md`'yi genişlet. Asla `SPEC-<özellik>.md` dosyası oluşturma.
- Tasarım sorularını tek tek sor ve her cevabı bekle. Boşlukları varsayılan değerlerle doldurma.
- Şunları eklemeden önce sor: başka bir harici bağımlılık, yeni tablo, klasör yapısında değişiklik ya da spec'te olmayan bir route. `backend/` dışına asla kod dosyası koyma.
