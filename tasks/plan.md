# Implementation Plan: vibe-shop Backend — V2

Source spec: SPEC.md

## Overview
V1 (iskelet) tamam. V2: sunucunun ayakta olduğunu gösteren `GET /health` (200, düz metin
`ok`). Tek dikey dilim: handler + testi + `main.go`'da route kaydı.

## Architecture Decisions
- Yalnızca stdlib (`net/http`, `net/http/httptest`, `testing`).
- `main.go` doğrudan `backend/` kökünde; route'lar varsayılan mux'a kaydedilir (`nil` ile `ListenAndServe`).
- Handler'lar `internal/handlers` paketinde, düz `http.HandlerFunc` imzasıyla; struct/DI yok.
- Metot kısıtı Go 1.22+ desenle (`"GET /health"`): GET dışı → otomatik 405, elle kontrol yok.
- Sağlık yanıtı düz metin `ok` (SPEC açık sorusu: öneri kabul edildi, JSON ertelendi).
- `internal/store/` boş kalır (`.gitkeep` yok).

## Dependency Graph
```
go.mod (modül)
  └── main.go (sunucu :8080, route kaydı)
        ├── internal/handlers/health.go  ← V2
        │     └── health_test.go          ← V2
        └── internal/store                (boş, ileride)
```

## Task List
Ayrıntılar: `tasks/todo.md`.

### Phase 1: Foundation (V1)
- [x] Task 1: Backend iskeleti

### Checkpoint: V1 tamam
- [x] gofmt/build/vet temiz, curl 404, insan incelemesi yapıldı

### Phase 2: Health (V2)
- [x] Task 2: GET /health endpoint'i

### Checkpoint: V2 tamam
- [x] `go test ./...`, gofmt/build/vet temiz
- [x] curl: /health 200 `ok`, POST /health 405, / 404
- [x] İnsan incelemesi

## Risks and Mitigations
| Risk | Impact | Mitigation |
|------|--------|------------|
| `go build ./...` backend/ içine `vibe-shop` binary'si bırakır | Low | Doğrulamada `go build -o /dev/null .` |
| Test handler'ı doğrudan çağırırsa 405 davranışı test edilmez | Med | 405 testi `"GET /health"` desenli `ServeMux` üzerinden |
| Test `main.go`'daki kaydı kapsamaz (yanlış desen yazılabilir) | Low | Checkpoint'te curl ile uçtan uca kontrol |
| Sunucuda timeout yok | Low (yalnızca yerel) | SPEC Deferred |

## Open Questions
- Yok. (Gövde düz metin `ok`; JSON SPEC'te ertelendi.)
