# AGENTS.md

Backend POS (Go, tanpa framework web). Module: `pos-backend`.

## Stack
- Go 1.25, `net/http` standar library untuk routing dan handler
- MySQL 8 (`database/sql`), migrasi dengan `golang-migrate`
- Auth: JWT HS256 + bcrypt
- Dokumentasi API: Swagger/OpenAPI (swaggo/swag + http-swagger)
- Dev: `air` (hot-reload)

## Perintah
- Jalankan: `air` atau `go run ./cmd/api`
- Test: `go test ./...`
- Format & cek: `gofmt -w . && go vet ./...`
- Migrasi: `migrate -database "$DB_DSN" -path migrations up`
- Generate Swagger: `swag init -g cmd/api/main.go -o docs`

## Arsitektur
Alur dependensi satu arah: `handler -> service -> repository -> domain`.
- `cmd/api`: hanya wiring dan startup (config, DB, router, server)
- `internal/domain`: struct dan interface, tanpa dependensi ke layer lain
- `internal/service`: logika bisnis; bergantung pada interface repository
- `internal/repository`: query SQL saja, tanpa logika bisnis
- `internal/handler`: parse request, validasi input, panggil service, tulis response. Tanpa SQL dan tanpa logika bisnis
- `internal/pkg`: utilitas umum (JWT, hasher, helper)
- `docs/`: hasil generate Swagger (jangan diedit manual)

## Aturan Kode
- Gunakan standard library dulu. Jangan tambah dependensi baru tanpa alasan jelas.
- Jangan pakai framework web (gin, echo, fiber, dll).
- Selalu teruskan `context.Context` dari handler sampai query DB.
- Gunakan query berparameter (`?`), jangan pernah menyambung string SQL.
- Bungkus error dengan konteks: `fmt.Errorf("create ticket: %w", err)`. Jangan abaikan error.
- Response API memakai format JSON yang konsisten; jangan bocorkan error internal ke client.
- Semua endpoint di bawah `/api/v1`. Endpoint non-publik wajib lewat middleware JWT.
- Waktu memakai zona Asia/Jakarta (DSN sudah berisi `loc=Asia%2FJakarta`). Jangan ubah.

## Dokumentasi API (Swagger)
- Setiap handler/endpoint baru atau yang diubah WAJIB punya anotasi swag di atas fungsinya:
  `@Summary`, `@Tags`, `@Accept`, `@Produce`, `@Param`, `@Success`, `@Failure`, `@Router`.
- Endpoint yang butuh login wajib menyertakan `@Security BearerAuth`.
- Anotasi umum (title, version, `@BasePath /api/v1`, definisi `BearerAuth`) hanya ditulis sekali di `cmd/api/main.go`.
- Struct request/response yang dipakai di anotasi harus berupa tipe nyata (bukan `map[string]interface{}`) dan punya tag `json`; tambahkan `example:"..."` bila membantu.
- Setelah mengubah anotasi, struct request/response, atau route, jalankan `swag init -g cmd/api/main.go -o docs` dan sertakan hasil `docs/` dalam perubahan.
- Jangan edit `docs/docs.go`, `docs/swagger.json`, atau `docs/swagger.yaml` secara manual.
- Anotasi harus sesuai perilaku kode (path, method, status code, field). Dokumentasi yang tidak cocok dianggap bug.
- UI Swagger hanya diaktifkan di lingkungan development, tidak di production.

## Database
- Perubahan skema = file migrasi baru berpasangan `NNNNNN_nama.up.sql` dan `.down.sql`.
- Jangan edit migrasi yang sudah ada.
- Nilai uang jangan pakai `float`; gunakan integer (satuan terkecil) atau `DECIMAL`.

## Testing
- Fitur atau bugfix baru harus disertai test (table-driven bila cocok).
- Service di-test dengan mock repository; handler dengan `httptest`.
- Pastikan `go test ./...` lulus dan `swag init` berjalan tanpa error sebelum selesai.

## Keamanan
- Jangan commit `.env`, secret, atau kredensial. Gunakan `.env.example` sebagai acuan.
- Jangan hardcode `JWT_SECRET` atau password di kode, dokumentasi, maupun contoh Swagger.
- Jangan log password, token, atau data sensitif.

## Cara Bekerja
- Ubah seminimal mungkin dan sesuai gaya kode yang sudah ada.
- Jangan refactor atau mengubah file di luar lingkup tugas.
- Jika permintaan ambigu atau berisiko (migrasi destruktif, perubahan auth), tanyakan dulu.