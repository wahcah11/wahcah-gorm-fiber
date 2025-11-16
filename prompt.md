Jelaskan secara lengkap struktur arsitektur backend Go dengan Fiber + GORM menggunakan pola MVC yang profesional dan scalable. 

Gunakan struktur folder seperti berikut:

/cmd/server          → entry point (main.go)
/config              → konfigurasi app & env
/internal
    /database        → koneksi db & migrasi
    /model           → model GORM
    /dto
        /request     → DTO input dari client
        /response    → DTO output ke client
    /repository      → akses database (CRUD)
    /service         → business logic
    /controller      → handler Fiber (HTTP)
    /router          → route definitions
    /middleware      → auth, logging, dll
    /util            → helper umum
/pkg                 → util global jika diperlukan

Berikan:
1. Penjelasan fungsi setiap folder.
2. Gambaran alur kerja request → controller → service → repository → database → response.
3. Kenapa struktur ini optimal untuk produksi.
4. Diagram arsitektur sederhana (ASCII).

