# Plan: vibe-shop Backend — V3 (ürünler)

Source spec: SPEC.md · Görevler: tasks/todo.md

## Özet
Ürünler PostgreSQL'den okunur: önce tüm liste, sonra tek ürün. İki görev var; her biri veritabanından
curl'e kadar çalışan bir parça bırakır ve ayrı commit olur.

V1 (iskelet) ve V2 (`/health`) tamam; eski planları git geçmişinde (`fa7a0d5`).

## Bağımlılıklar
```
vibe-shop-db (Docker) ──┐
                        ├── store/products.go ── handlers/products.go ── main.go
geçici test container'ı ┘        (GORM)              (JSON, hatalar)      (route'lar)
```
Görev 4, Görev 3'teki bağlantıyı ve `Product` modelini kullanır; sıra değişmez.

## Teknik kararlar
- Sürümler (2026-12-15): `gorm` v1.31.2, `driver/postgres` v1.6.3, `testcontainers-go` v0.45.0. Hepsi Go 1.27 ile uyumlu.
- `store.Open(dsn)` bağlantıyı paket içinde bir değişkende tutar, `AutoMigrate` çalıştırır, üç ürünü
  `ON CONFLICT DO NOTHING` ile ekler. Böylece ikinci açılış ürünleri çoğaltmaz.
- `id` otomatik artmaz (`autoIncrement:false`), çünkü numaraları biz veriyoruz.
- Testlerde `TestMain` bir kez geçici `postgres:17` açar, tüm testler onu paylaşır, sonunda siler.
- `health_test.go` içindeki `newMux()` genişletilir, ikinci bir yardımcı yazılmaz.

## Görevler
- [ ] Görev 3: `GET /products`, tüm ürünler
- [ ] Görev 4: `GET /products/{id}`, tek ürün
- [ ] Kontrol: V3 tamam

## Riskler
| Risk | Etki | Önlem |
|---|---|---|
| testcontainers bu makinedeki Docker 29 ile çalışmayabilir | Yüksek | Görev 3'te ilk iş olarak denenir; çalışmazsa durup sorulur |
| İlk test yavaş olur: kütüphaneler ve yardımcı `ryuk` imajı iner | Düşük | Bir kereliktir, internet gerekir |
| Docker kapalıyken `/health` testleri de çalışmaz (aynı pakette) | Düşük | Kabul edildi, SPEC.md "Testler" |
| PostgreSQL kapanıp açılınca bağlantı bozuk kalabilir | Orta | Kontrol adımında yeniden açıp `/products` tekrar denenir |

## Açık sorular
Yok.
