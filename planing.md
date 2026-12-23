Bertindaklah sebagai Senior Full-Stack Architect, Systems Analyst, dan Nutrition Informatics Engineer.

Lanjutkan proses reverse engineering (clean-room design) terhadap aplikasi web:
- Target: https://www.nutritools.id/
- Fokus Utama: Modul Nutri-Diet Calculator (44 kalkulator gizi & dietetika sekali jalan / stateless)
- Tech Stack Target: Golang (Go Fiber) + MySQL

Tolong bedah arsitektur internal aplikasi ini secara menyeluruh dan terstruktur, mencakup:

1. Bedah User Flow & Sistem Akses (Entitlement)
   - Bagaimana alur pengguna dari membuka katalog kalkulator, memilih kalkulator, memakai kuota gratis 3x per kalkulator, sampai diarahkan ke halaman langganan (paywall).
   - Jelaskan skenario edge case untuk tracking kuota (misal: user belum login vs sudah login, ganti device, atau akses bersamaan).

2. Bedah Inventaris 44 Kalkulator Gizi (Input → Rumus → Output)
   - Petakan daftar 44 kalkulator gizi yang umum dipakai praktisi gizi Indonesia (Status Gizi & Antropometri, Kebutuhan Energi & Zat Gizi, Skrining Gizi, dan Meal Plan/Diet).
   - Untuk setiap kalkulator, sebutkan secara ringkas:
     * slug
     * parameter input (nama field & satuan)
     * logika/rumus & standar acuan (misal: WHO/Permenkes No. 2 Tahun 2020, Mifflin-St Jeor, Harris-Benedict, PERKENI 2024, KDOQI 2020)
     * format output & interpretasi

3. Desain Database MySQL Minimal & Strategi Referensi Data
   - Rancang skema tabel MySQL (nama tabel, kolom penting, tipe data, index, dan relasi) khusus untuk:
     * metadata kalkulator (`calculators`)
     * tabel referensi standar WHO / LMS (`who_zscore_lms`) atau strategi embed JSON/CSV di memori Go
     * tracking kuota trial 3x (`calculator_trial_usages`)
     * hak akses / langganan (`users`, `subscriptions`)
   - Sebutkan data master/seeder apa saja yang wajib disiapkan sebelum aplikasi bisa jalan.

4. Desain API Contract & Arsitektur Go Fiber
   - Endpoint apa saja yang dibutuhkan (list katalog, detail schema form dinamis, execute calculation, cek sisa kuota).
   - Berikan contoh payload Request & Response JSON standar agar frontend cukup memakai 1 komponen form dinamis untuk semua 44 kalkulator.
   - Bagaimana menerapkan Calculator Interface & Registry Pattern di Go Fiber agar tidak ada kode berulang atau spaghetti code.

5. Bedah UI/UX & Fitur Pendukung Halaman Kalkulator
   - Komponen UI apa saja yang harus ada di halaman katalog (search, filter kategori, badge status akses) dan di halaman kalkulator (form dinamis, hasil, accordion langkah perhitungan + rumus + referensi, tombol copy hasil).

6. Daftar Validasi & Edge Cases Medis/Teknis
   - Hal krusial yang wajib divalidasi di backend Go (nilai nol/negatif, division by zero, rentang usia Z-Score WHO, pembulatan desimal yang konsisten, dll.).

Jangan langsung menulis seluruh kode 44 kalkulator sekaligus. Fokus dulu menghasilkan dokumen blueprint teknis yang lengkap dan siap dijadikan acuan pengerjaan bertahap.