# Görevler: vibe-shop Backend — V4 (sepet)

Source spec: SPEC.md · Plan: tasks/plan.md · Test sonuçları: tasks/test-log.md

Tamamlananlar: Görev 1 (V1), Görev 2 (V2), Görev 3 ve 4 (V3).

Her görevin doğrulaması aynı:
önce başarısız test → kod → `go test ./...` → `gofmt -l .`, `go vet ./...`, `go build -o /dev/null .` temiz →
`vibe-shop-db` ile curl → sonuçlar `tasks/test-log.md`'ye → commit.

## Görev 5: Ürün adreslerini `/api` altına taşı

**Kabul:**
- [x] `GET /api/products` ve `GET /api/products/1` → `200`; `/api/products/abc` → `400`; `/api/products/999` → `404`
- [x] Eski `GET /products` → `404`; `GET /health` → `200`, adresi aynı

**Doğrulama:**
- [x] Yukarıdaki adımların hepsi yapıldı, commit atıldı

**Bağımlılık:** yok
**Dosyalar:** `main.go`, `internal/handlers/health_test.go`, `internal/handlers/products_test.go`

## Görev 6: Sepet aç ve gör

**Kabul:**
- [x] `POST /api/carts` → `201`, `{"id": N, "items": [], "total": 0}`; her istek yeni numara verir
- [x] `GET /api/carts/N` → `200`, aynı sepet
- [x] `GET /api/carts/abc` → `400`; olmayan sepet → `404`; yanlış metot → `405`

**Doğrulama:**
- [x] Yukarıdaki adımların hepsi yapıldı, commit atıldı

**Bağımlılık:** Görev 5
**Dosyalar:** `internal/store/carts.go`, `internal/store/products.go` (tabloyu açmak için), `internal/handlers/carts.go`,
`internal/handlers/carts_test.go`, `internal/handlers/health_test.go`, `main.go`

## Görev 7: Sepete ürün ekle

**Kabul:**
- [x] `POST /api/carts/N/items` → `200`, sepetin son hali: ad, fiyat, adet, doğru toplam; ürünler numara sırasıyla
- [x] 2 Kupa + 1 Kupa → tek satır, adet 3, toplam `26970`; aynı anda gelen eklemelerde adet kaybolmaz
- [x] Bozuk JSON, adet 0, -1, 101 ya da eksik → `400`; toplam adet 100'ü geçerse → `400`; olmayan sepet ya da ürün → `404`;
      hatalarda sepet değişmez

**Doğrulama:**
- [x] Yukarıdaki adımların hepsi yapıldı, commit atıldı

**Bağımlılık:** Görev 6
**Dosyalar:** Görev 6'dakilerle aynı

## Görev 8: Fiyatları spec'e uydur

**Kabul:**
- [ ] `/api/products` ve `/api/products/1` yanıtında `price` yanında `price_text` var (`199,99 TL`)
- [ ] Sepette her üründe `price_text`, `subtotal`, `subtotal_text`; sepette `total_text`; boş sepette `0,00 TL`
- [ ] Metin biçimi doğru: `0,05 TL`, `89,90 TL`, `1.999,90 TL`, `1.234.567,89 TL`
- [ ] Ürün sepetteyken fiyatı değişince sepet yeni fiyatı ve toplamı gösterir (Görev 7'de atlanan test)
- [ ] Veritabanı eksi fiyatı kabul etmez, `vibe-shop-db`'deki var olan tabloda da

**Doğrulama:**
- [ ] Yukarıdaki adımların hepsi yapıldı, commit atıldı

**Bağımlılık:** Görev 7
**Dosyalar:** `internal/store/products.go`, `internal/store/carts.go`, `internal/handlers/products_test.go`,
`internal/handlers/carts_test.go`, `internal/store/products_test.go` (metin biçimi testi)

## Görev 9: Adet değiştir ve ürün çıkar

**Kabul:**
- [ ] `PUT /api/carts/N/items/2` → `200`, adet verilen sayı olur, ara toplam ve toplam doğru
- [ ] `DELETE /api/carts/N/items/2` → `200`, ürün sepette yok, diğer ürünler duruyor
- [ ] Geçersiz numara, gövde ya da adet → `400`; olmayan sepet, sepette olmayan ürün → `404`; hatalarda sepet değişmez

**Doğrulama:**
- [ ] Yukarıdaki adımların hepsi yapıldı, commit atıldı

**Bağımlılık:** Görev 8
**Dosyalar:** `internal/store/carts.go`, `internal/handlers/carts.go`, `internal/handlers/carts_test.go`,
`internal/handlers/health_test.go`, `main.go`

## Kontrol: V4 tamam
- [ ] curl ile baştan sona: sepet aç, 2 Kupa, 1 Kupa daha (`26970`), adedi 1 yap (`8990`), çıkar (boş)
- [ ] Fiyatlar hem kuruş hem metin; fiyat değişince sepet yeni fiyatı gösteriyor
- [ ] Sunucu kapatılıp açılınca sepet ve içindekiler yerinde
- [ ] Kullanıcıya sorulduktan sonra `docker stop vibe-shop-db` → sepet istekleri `500`, `/health` `200`;
      `docker start` → sepet yeniden `200`
- [ ] SPEC.md'deki "V4 ne zaman biter" listesi işaretlendi, sonuçlar `tasks/test-log.md`'de
- [ ] `vibe-shop-db` açık bırakıldı, komutlar kullanıcıya verildi
- [ ] Kullanıcı denedi ve onayladı; `vibe-shop-db` ancak bundan sonra kapatıldı
