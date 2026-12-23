# Blueprint Teknis: Aplikasi Kalkulator Gizi (Clean-Room Design)

> **Acuan Riset:** [nutritools.id](https://www.nutritools.id/) — Modul **Nutri-Diet Calculator** (44 kalkulator gizi & dietetika sekali jalan / stateless)
> **Tech Stack Target:** **Golang (Go Fiber)** + **MySQL 8.0**
> **Dokumen ini:** Acuan arsitektur untuk pengerjaan bertahap (bukan implementasi langsung seluruh 44 kalkulator).

---

## Ringkasan Hasil Observasi Langsung (`nutritools.id`)

Dari inspeksi langsung terhadap `https://www.nutritools.id/`:
- **Target pengguna:** Dietisien, nutrisionis/praktisi gizi, dan mahasiswa gizi di Indonesia.
- **Model produk:** Platform terpadu berisi **Nutri-Diet Calculator** (44 kalkulator cepat/stateless dalam 6 kategori), **FNCA & SQ-FFQ** (7.000+ bahan makanan), **Community Nutritools** (riwayat individu/bulky), **Clinical Nutritools** (CPPT ADIME/SOAP), dan **Nutri-Shop**.
- **Struktur Modul Nutri-Diet Calculator:**
  - Berjalan sebagai SPA terpisah di dalam iframe (`/ndc/app.html`) dengan *hash routing* (`#/sg-dewasa`, `#/keb-dewasa`, `#/sg-balita`).
  - **Gratis 3× coba per kalkulator setelah login** (*"Masuk untuk mencoba"*). Saat belum login, form dan panel **"Rumus & sumber"** tetap bisa dilihat, tetapi tombol **Hitung** dinonaktifkan.
  - Fitur UX menonjol: pencarian *real-time*, **Terakhir Dipakai**, **Favorit** (bintang), dark mode, *segmented toggle*, serta accordion **"Rumus & sumber"** & **"Keterangan"**.
- **Skema Harga Referensi (untuk model bisnis):**
  - Trial All-Access 7 hari: ~Rp9.900 (1× per akun)
  - Nutri-Diet Calculator Unlimited: mulai Rp10.000/bulan
  - Clinical Nutritools (bonus Nutri-Diet): mulai Rp25.000/bulan
  - Paket Semua Fitur: mulai Rp64.000/bulan

---

## 1. User Flow & Autentikasi Berbasis Role (RBAC)

> **Catatan Keputusan Produk:** Aplikasi ini **100% gratis** tanpa kuota trial dan tanpa langganan/paywall. Pengguna cukup **login sesuai role** untuk memakai seluruh 44 kalkulator secara bebas.

### 1.1 Alur Pengguna End-to-End

```mermaid
flowchart TD
    A[Buka Katalog Kalkulator] --> B[Search / Filter Kategori / Pilih Favorit]
    B --> C[Buka Detail Kalkulator]
    C --> D{Sudah Login?}
    D -- Belum --> E[Lihat Form & Rumus & Sumber<br/>Tombol Hitung Meminta Login]
    E --> F[Redirect /login atau /register]
    F --> C
    D -- Sudah --> G[Hitung Bebas - Tanpa Batas Kuota]
    G --> H[Tampilkan Hasil + Langkah + Rumus]
    G -.-> I{Role Admin?}
    I -- Ya --> J[Kelola Master Kalkulator / User / Data Makanan]
```

### 1.2 Pembagian Role Sederhana

| Role | Hak Akses |
|---|---|
| **`guest` (belum login)** | Lihat katalog, pencarian, filter kategori, lihat form & accordion **"Rumus & sumber"**. Tidak bisa mengeksekusi perhitungan. |
| **`user` (default setelah daftar)** | Akses penuh **semua 44 kalkulator** tanpa batas, simpan favorit, dan opsional simpan riwayat perhitungan sendiri. |
| **`admin`** | Semua akses `user` + kelola metadata kalkulator (`calculators`), aktif/nonaktifkan kalkulator, kelola `food_items` (TKPI), dan kelola data user/role. |

> Jika nanti perlu membedakan tampilan atau fitur antara mahasiswa dan praktisi gizi, cukup tambahkan nilai role baru di kolom `users.role` (mis. `mahasiswa`, `praktisi`, `admin`) tanpa mengubah tabel lain.

### 1.3 Skenario Edge Case Auth & Role

| Skenario Edge Case | Solusi Arsitektur (Go Fiber + MySQL) |
|---|---|
| **User belum login memanggil API `/calculate`** | Middleware JWT menolak dengan `401 Unauthorized` dan frontend mengarahkan ke halaman login. |
| **User biasa mengakses endpoint `/admin/*`** | Middleware `RequireRole("admin")` menolak dengan `403 Forbidden`. |
| **Input tidak valid (Error 400 / 422)** | Validasi dilakukan di server sebelum kalkulasi berjalan; kembalikan pesan error per field yang jelas. |
| **Token kedaluwarsa** | Gunakan JWT *access token* pendek + *refresh token* (atau session cookie `HttpOnly`) agar pengalaman login tetap mulus. |
| **Akun dinonaktifkan admin** | Cek `users.is_active = TRUE` saat login / refresh token agar akses langsung bisa dicabut. |

---

## 2. Inventaris 44 Kalkulator Gizi (Input → Rumus → Output)

Seluruh 44 kalkulator terbagi dalam **6 kategori** yang sama dengan modul Nutri-Diet Calculator di `nutritools.id`.

### A. Status Gizi & Antropometri (11 Kalkulator)

| # | Slug | Nama Kalkulator | Input Utama (Satuan) | Rumus & Standar Acuan | Output & Interpretasi |
|---|---|---|---|---|---|
| 1 | `sg-balita` | Status Gizi Balita | `gender`, `birth_date`, `measure_date`, `weight_kg`, `height_cm`, `measure_pos` (auto/telentang/berdiri), `head_circ_cm?`, `lila_cm?`, `gest_age_wk?` | LMS Z-Score + koreksi SD ekstrem `|z|>3`, koreksi posisi ±0.7 cm, usia koreksi prematur (<37 mgg). Acuan: **WHO 2006 / Permenkes No. 2/2020**, Elmrayed, CDC 2000. | Z-Score & kategori BB/U, PB/TB/U, BB/PB-TB, IMT/U, LK/U, data grafik. |
| 2 | `sg-anak-remaja` | Status Gizi Anak & Remaja | `gender`, `birth_date`, `measure_date`, `weight_kg`, `height_cm` | LMS Z-Score 5–19 thn (**WHO 2007 / Permenkes No. 2/2020**; opsi **CDC 2000** 2–20 thn). | Z-Score & kategori IMT/U, TB/U, persentil. |
| 3 | `sg-dewasa` | Status Gizi Dewasa (IMT) | `gender`, `weight_kg`, `height_cm` | `IMT = BB / TB(m)²`. Ambang **Permenkes RI No. 41/2014** (`<17.0`, `17.0–18.4`, `18.5–25.0`, `25.1–27.0`, `>27.0`). BBI Broca modifikasi (`0.9 × (TB−100)`). `BB Adjusted = BBI + 0.25 × (BB−BBI)`. | IMT, kategori status gizi, BBI, % BBI, BB Adjusted. |
| 4 | `lila-persen-lemak` | LILA & Persen Lemak Tubuh | `gender`, `age_yr`, `lila_cm`, `tlk_cm?`, `triceps_mm?`, `biceps_mm?`, `subscap_mm?`, `suprailiac_mm?` | `% LILA = LILA / Standar WHO/NHANES × 100`. Persen lemak: **Durnin-Womersley** (4 lipatan) & **Siri Equation**. | % LILA & kategori, massa otot lengan atas (AMA), % lemak tubuh, kategori. |
| 5 | `perubahan-bb` | Perubahan Berat Badan | `initial_weight_kg`, `current_weight_kg`, `duration_value`, `duration_unit` (hari/minggu/bulan) | `% Perubahan = ((BB awal − BB kini) / BB awal) × 100`. Ambang **ASPEN / Blackburn**. | Selisih kg, %, klasifikasi (tidak bermakna / bermakna / berat). |
| 6 | `estimasi-tb` | Estimasi Tinggi Badan | `gender`, `age_yr`, `method` (tinggi lutut / rentang lengan / demispan / panjang ulna), `value_cm` | **Chumlea (1985)** (tinggi lutut), **BAPEN/MUST** (ulna), rasio **Demispan** & **Armspan**. | Estimasi TB (cm) ± rentang/catatan metode. |
| 7 | `estimasi-bb` | Estimasi Berat Badan | `gender`, `age_yr`, `method` (Chumlea / LiLA / LILA+TLK), `knee_height_cm?`, `lila_cm?`, `calf_circ_cm?`, `subscap_mm?` | **Chumlea (1988)** / rumus berbasis LiLA untuk pasien *bedridden*. | Estimasi BB (kg) + catatan akurasi. |
| 8 | `koreksi-edema-asites` | Koreksi Edema & Asites | `current_weight_kg`, `edema_grade` (none/ringan/sedang/berat), `ascites_grade` (none/ringan/sedang/berat) | Pengurangan bobot cairan standar klinis (edema ±1–10 kg, asites ±2.2–14 kg / **KDOQI / ADA**). | BB Kering (*Dry Weight*) & total koreksi cairan (kg). |
| 9 | `koreksi-amputasi` | Koreksi Amputasi | `current_weight_kg`, `height_cm?`, `segments[]` (tangan, lengan bawah/atas, kaki, betis, paha, sisi) | Persentase segmen tubuh **Osterkamp (1995)**. `BB estimasi penuh = BB aktual / (1 − total%)`. | Total % amputasi, estimasi BB penuh, BBI terkoreksi. |
| 10 | `usia-tinggi-bbi-anak` | Usia Tinggi & BB Ideal Anak | `gender`, `age_month`, `weight_kg`, `height_cm` | Cari *Height-Age* (usia saat TB anak berada di median/Z=0 WHO/CDC), lalu cari BB median pada usia tinggi tersebut. | *Height-Age*, BBI anak (kg), % BBI (*Waterlow*). |
| 11 | `sg-ibu-hamil` | Status Gizi Ibu Hamil | `pre_weight_kg`, `current_weight_kg`, `height_cm`, `gest_age_wk`, `lila_cm`, `fetus_count` (tunggal/kembar) | IMT pra-hamil + kurva kenaikan BB **IOM (2009)** & batas LiLA KEK `<23.5 cm` (**Kemenkes RI**). | IMT pra-hamil, status LiLA (KEK/normal), kenaikan BB aktual vs rekomendasi total & per minggu. |

### B. Kebutuhan Gizi (5 Kalkulator)

| # | Slug | Nama Kalkulator | Input Utama (Satuan) | Rumus & Standar Acuan | Output & Interpretasi |
|---|---|---|---|---|---|
| 12 | `keb-dewasa` | Kebutuhan Gizi Dewasa | `gender`, `age_yr`, `weight_kg`, `height_cm`, `method` (10 pilihan*), `weight_mode` (auto/aktual/BBI/adj), `af`, `sf`, `target_kcal`, `protein_mode`, `fat_pct?`, `fluid_mode?` | *10 metode: Mifflin-St Jeor (1990), Harris-Benedict (1919), Katch-McArdle, PERKENI DM (2024), PNPK DM (2026), KDOQI CKD (2020), Penn State (ventilator), Ireton-Jones, Kalorimetri indirek, kkal/kg BB. `TEE = BMR × AF × SF ± target`. | Energi (kkal), Protein (g & %), Lemak (g & %), Karbohidrat (g & %), Cairan (mL). |
| 13 | `keb-balita` | Kebutuhan Gizi Balita | `gender`, `age_month`, `weight_kg`, `height_cm`, `method` (AKG/WHO/Holliday-Segar/Catch-up), `stress_factor?` | **AKG 2019 (Permenkes 28/2019)**, **WHO/FAO/UNU**, `Catch-up = (AKG usia tinggi × BBI) / BB aktual`. | Energi (kkal), Protein, Lemak, KH, Cairan. |
| 14 | `keb-anak-remaja` | Kebutuhan Gizi Anak & Remaja | `gender`, `age_yr`, `weight_kg`, `height_cm`, `activity_level`, `method` (AKG/IOM/Schofield/WHO) | **AKG 2019**, **IOM DRI EER**, **Schofield**. | Energi (kkal), Protein, Lemak, KH, Cairan. |
| 15 | `keb-bumil-busui` | Kebutuhan Gizi Ibu Hamil & Menyusui | `base_energy_params...`, `status` (hamil/menyusui), `trimester` (1/2/3) atau `lactation_period` (0–6 / 7–12 bln) | Kebutuhan dasar dewasa + tambahan **AKG 2019** (Hamil T1 +180, T2/T3 +300 kkal; Busui +330/+400 kkal; tambahan protein & cairan). | Energi total, Protein, Lemak, KH, Cairan, tambahan spesifik fase. |
| 16 | `keb-cairan` | Kebutuhan Cairan | `age_yr`, `weight_kg`, `method` (Holliday-Segar / 30–35 mL/kg / 1 mL/kkal / CKD restrict), `fever_c?`, `output_ml?` | **Holliday-Segar** (100/50/20 mL), **30–35 mL/kg BB**, koreksi demam (+12% per °C di atas 37°C). | Kebutuhan cairan harian (mL) & rata-rata per jam. |

### C. Skrining & Asesmen Gizi (20 Kalkulator)

Seluruh kalkulator ini berbasis **kuesioner terstruktur / skor** (field bertipe `select` / `radio` / `number` untuk IMT & penurunan BB otomatis).

| # | Slug | Nama Kalkulator | Input Utama | Acuan & Logika Skor | Output & Tindak Lanjut |
|---|---|---|---|---|---|
| 17 | `skrining-mst` | MST (Dewasa) | `weight_loss_score`, `appetite_score` | Ferguson (1999), skor 0–5. | Skor & risiko (≥2 berisiko malnutrisi). |
| 18 | `skrining-stamp` | STAMP (Anak) | `diagnosis_score`, `intake_score`, `anthropometry_score` | McCarthy (2012), skor 0–9. | Skor & kategori risiko (rendah/sedang/tinggi). |
| 19 | `skrining-pyms` | PYMS (Anak) | `bmi_score`, `weight_loss_score`, `intake_score`, `acute_effect_score` | Gerasimidis (2010), skor 0–7. | Skor & rekomendasi asesmen. |
| 20 | `skrining-strongkids` | STRONGkids (Anak) | `clinical_assessment`, `high_risk_disease`, `intake_loss`, `weight_loss` | Hulst (2010), skor 0–5. | Skor & kategori risiko (0 rendah, 1–3 sedang, 4–5 tinggi). |
| 21 | `skrining-pnst` | PNST (Anak) | 4 pertanyaan ya/tidak (penurunan BB, kurang tambah BB, asupan turun, tampak kurus) | White et al. (2016), jumlah jawaban "Ya". | Risiko malnutrisi (≥2 Ya). |
| 22 | `skrining-pnrs` | PNRS (Anak) | `food_intake`, `pain_level`, `pathology_score` | Sermet-Gaudelus (2000), skor 0–5. | Risiko malnutrisi (0 rendah, 1–2 sedang, ≥3 tinggi). |
| 23 | `skrining-scan` | SCAN (Anak Onkologi) | 6 pertanyaan skrining onkologi anak | Murphy et al. (2016), skor 0–10. | Skor & risiko (≥3 perlu rujukan dietisien). |
| 24 | `skrining-must` | MUST (Dewasa) | `bmi_val`, `weight_loss_pct`, `acute_disease_npo` | BAPEN (2003), skor 0–6. | Skor 0 (rendah), 1 (sedang), ≥2 (tinggi). |
| 25 | `skrining-nrs2002` | NRS 2002 (Dewasa) | Pre-screening (4 ya/tidak) + `nutrition_status` (0–3), `disease_severity` (0–3), `age_yr` (+1 jika ≥70) | ESPEN / Kondrup (2003). | Skor total 0–7 (≥3 berisiko nutrisi). |
| 26 | `skrining-snaq` | SNAQ (Dewasa) | `unintentional_loss`, `appetite_loss`, `sip_feed_use` | Kruizenga (2005), skor 0–5. | Risiko malnutrisi (0–1 tidak, 2 sedang, ≥3 berat). |
| 27 | `skrining-mna-sf` | MNA-SF (Lansia) | 6 item (asupan, BB, mobilitas, stres, neuropsiko, IMT atau LiLA/betis) | Nestlé / Kaiser (2009), skor 0–14. | 12–14 normal, 8–11 risiko, 0–7 malnutrisi. |
| 28 | `skrining-mna` | MNA Full (Lansia) | 6 item MNA-SF + 12 item asesmen lengkap | Nestlé / Guigoz (1994), skor 0–30. | ≥24 normal, 17–23.5 risiko, <17 malnutrisi. |
| 29 | `asesmen-sga` | SGA (Dewasa) | Riwayat (BB, asupan, GI, kapasitas fungsional, stres) + pemeriksaan fisik | Detsky (1987). | Rating A (baik), B (ringan-sedang), C (berat). |
| 30 | `asesmen-sga-7` | SGA 7-Poin (Ginjal) | 6–7 domain klinis & fisik CKD skala 1–7 | CANUSA / Steiber (2007). | Skor rata-rata / rating A (6–7), B (3–5), C (1–2). |
| 31 | `asesmen-mis` | MIS (Ginjal/HD) | 7 item DMS + IMT, Albumin, TIBC (masing-masing 0–3) | Kalantar-Zadeh (2001), skor 0–30. | Skor total & tingkat inflamasi-malnutrisi. |
| 32 | `skrining-pg-sga-sf` | PG-SGA SF (Kanker) | 4 kotak pasien (BB, asupan, gejala, aktivitas) | Ottery / Pt-Global. | Skor Box 1–4 & tingkat triase intervensi. |
| 33 | `asesmen-pg-sga` | PG-SGA Full (Kanker) | PG-SGA SF + Worksheet (penyakit, stres metabolik, pemeriksaan fisik) | Ottery / Bauer (2002). | Skor numerik + kategori A/B/C + rekomendasi triase. |
| 34 | `skrining-nri` | NRI (Dewasa) | `albumin_g_dl`, `current_weight_kg`, `usual_weight_kg` | `NRI = (1.519 × Alb) + 41.7 × (BB kini / BB biasa)`. Buzby (1988). | >100 normal, 97.5–100 ringan, 83.5–97.5 sedang, <83.5 berat. |
| 35 | `asesmen-glim` | GLIM (Dewasa) | 3 kriteria fenotipik (BB turun, IMT rendah, massa otot) + 2 etiologi (asupan turun, inflamasi) | **GLIM Consensus (2019)**. Wajib min 1 fenotipik + 1 etiologi. | Diagnosis tidak/sedang/berat (Stage 1/2). |
| 36 | `skrining-mnutric` | mNUTRIC (ICU) | `age_yr`, `apache_ii`, `sofa`, `comorbidities`, `days_in_hospital` | Heyland / Rahman (2016), skor 0–9. | 0–4 risiko rendah, 5–9 risiko tinggi. |

### D. Klinis & Dukungan Gizi (3 Kalkulator)

| # | Slug | Nama Kalkulator | Input Utama (Satuan) | Rumus & Standar Acuan | Output & Interpretasi |
|---|---|---|---|---|---|
| 37 | `egfr-kreatinin` | eGFR & Klirens Kreatinin | `gender`, `age_yr`, `weight_kg`, `height_cm?`, `creatinine_mg_dl`, `formula` (CKD-EPI 2021 / Cockcroft-Gault / Schwartz anak) | **CKD-EPI 2021** (tanpa ras), **Cockcroft-Gault**, **Bedside Schwartz** (anak). | eGFR / CrCl (mL/menit/1.73m²), stadium CKD (G1–G5). |
| 38 | `kalkulator-enteral` | Kalkulator Enteral | `target_kcal`, `target_protein_g?`, `formula_kcal_per_ml` (mis. 1.0/1.5/2.0), `protein_per_100ml?`, `feeds_per_day`, `flush_water_ml?` | Perhitungan volume total, dosis per pemberian, kecepatan pompa (mL/jam jika drip). | Volume harian, mL/porsi, tetesan/kecepatan mL/jam, estimasi protein & cairan bebas. |
| 39 | `kalkulator-parenteral` | Kalkulator Parenteral | `weight_kg`, `target_kcal`, `dextrose_pct`, `amino_acid_pct`, `lipid_pct`, `route` (perifer/sentral), `infusion_hrs` | Konversi gram ↔ kkal (Dextrose 3.4 kkal/g, AA 4 kkal/g, Lipid 9–10 kkal/g), estimasi **osmolaritas**. | Volume tiap komponen, total kalori, rasio NPC:N, osmolaritas (aman perifer <900 mOsm/L). |

### E. Asupan & Bahan Makanan (3 Kalkulator)

| # | Slug | Nama Kalkulator | Input Utama | Rumus & Standar Acuan | Output & Interpretasi |
|---|---|---|---|---|---|
| 40 | `persen-asupan` | Persen Asupan | `actual_energy/pro/fat/carb`, `target_energy/pro/fat/carb` | `% Asupan = (Aktual / Target) × 100`. Ambang **WNPG / Kemenkes** (kurang <80%, cukup 80–110%, lebih >110%). | % kecukupan tiap zat gizi & klasifikasi warna. |
| 41 | `porsi-penukar-dbmp` | Porsi Penukar (DBMP) | `target_kcal`, `target_pro/fat/carb?`, atau jumlah penukar per 8 golongan DBMP | **Daftar Bahan Makanan Penukar (DBMP)** Kemenkes RI (KH, Hewani rendah/sedang/tinggi lemak, Nabati, Sayur A/B, Buah, Susu, Minyak, Gula). | Jumlah satuan penukar, total zat gizi & deviasi dari target (%). |
| 42 | `nilai-gizi-bahan` | Nilai Gizi Bahan Makanan | `food_id` (pencarian master bahan TKPI/DKBM), `weight_g`, `bdd_pct?` | `Nilai = (Berat × BDD/100) / 100 × nilai_per_100g`. | Energi, Protein, Lemak, KH, Serat, mikro utama. |

### F. Menu & Meal Plan (2 Kalkulator)

| # | Slug | Nama Kalkulator | Input Utama | Rumus & Standar Acuan | Output & Interpretasi |
|---|---|---|---|---|---|
| 43 | `meal-plan-otomatis` | Meal Plan (Susun Menu Otomatis) | `target_kcal`, `diet_type` (normal/DM/RG/RP/rendah lemak), `meal_freq` (3x makan + 2 snack), `macro_ratio` | Distribusi porsi per waktu makan (mis. 20%/10%/30%/10%/30%) + alokasi satuan DBMP otomatis. | Template distribusi kalori, makro & contoh satuan penukar per waktu makan. |
| 44 | `resep-enteral-blender` | Resep Formula Enteral (Blender) Otomatis | `target_kcal`, `target_protein_g`, `total_volume_ml`, `ingredient_profile` (tinggi protein / rendah sisa / standar / DM) | Optimasi proporsi bahan makanan segar (susu, telur/putih telur, tepung maizena/oat, minyak nabati, gula/maltodekstrin) terhadap target makro & densitas kalori. | Daftar gram bahan, total zat gizi, densitas kkal/mL, langkah pembuatan ringkas. |

---

## 3. Desain Database MySQL Minimal & Strategi Referensi Data

### 3.1 Skema Tabel MySQL (`utf8mb4_unicode_ci`)

```sql
-- 1. Pengguna (Login & Role)
CREATE TABLE users (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    email         VARCHAR(191) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(150) NOT NULL,
    role          ENUM('user', 'admin') NOT NULL DEFAULT 'user', -- bisa diperluas: 'mahasiswa', 'praktisi', 'admin'
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 2. Metadata & Schema Form Dinamis 44 Kalkulator
CREATE TABLE calculators (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    slug             VARCHAR(80) NOT NULL UNIQUE,
    name             VARCHAR(150) NOT NULL,
    category         VARCHAR(80) NOT NULL, -- 'antropometri', 'kebutuhan', 'skrining', 'klinis', 'asupan', 'menu'
    short_desc       VARCHAR(255) NOT NULL,
    icon_name        VARCHAR(50) NOT NULL,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order       SMALLINT UNSIGNED NOT NULL DEFAULT 0,
    form_schema_json JSON NOT NULL,        -- Definisi field untuk Dynamic Form
    references_json  JSON NOT NULL,        -- Daftar rumus & sumber untuk accordion
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_calc_cat_order (category, is_active, sort_order)
);

-- 3. (Opsional jika ingin disimpan di DB) Tabel Referensi WHO LMS
CREATE TABLE who_zscore_lms (
    id        INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    indicator VARCHAR(20) NOT NULL, -- 'wfa', 'lhfa', 'wfl', 'wfh', 'bfa', 'hcfa', 'acfa'
    gender    CHAR(1) NOT NULL,     -- 'M' atau 'F'
    x_value   DECIMAL(6,2) NOT NULL,-- umur (hari/bulan) atau panjang/tinggi (cm)
    l_val     DECIMAL(10,6) NOT NULL,
    m_val     DECIMAL(10,6) NOT NULL,
    s_val     DECIMAL(10,6) NOT NULL,
    UNIQUE KEY uk_who_lookup (indicator, gender, x_value)
);

-- 4. (Opsional) Master Bahan Makanan untuk Kalkulator #42 & #44
CREATE TABLE food_items (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    code        VARCHAR(30) NULL UNIQUE,
    name        VARCHAR(200) NOT NULL,
    source      VARCHAR(50) NOT NULL DEFAULT 'TKPI',
    bdd_pct     DECIMAL(5,2) NOT NULL DEFAULT 100.00,
    energy_kcal DECIMAL(8,2) NOT NULL DEFAULT 0,
    protein_g   DECIMAL(8,2) NOT NULL DEFAULT 0,
    fat_g       DECIMAL(8,2) NOT NULL DEFAULT 0,
    carbs_g     DECIMAL(8,2) NOT NULL DEFAULT 0,
    fiber_g     DECIMAL(8,2) NOT NULL DEFAULT 0,
    FULLTEXT KEY ft_food_name (name)
);
```

### 3.2 Strategi Referensi WHO LMS: Embed Go vs MySQL

| Aspek | Embed CSV/JSON di Go (`//go:embed`) | Tabel MySQL `who_zscore_lms` |
|---|---|---|
| **Kecepatan Lookup** | Sangat cepat (in-memory `map` / slice *binary search*, nanodetik) | Query DB per kalkulasi (~1–5 ms) |
| **Perubahan Data** | Standar WHO 2006/2007 hampir tidak pernah berubah | Mudah diedit tanpa *rebuild* binary |
| **Ukuran Binary** | Tambahan sangat kecil (~1–2 MB terkompresi) | Tidak menambah ukuran binary |
| **Rekomendasi** | **Gunakan `//go:embed` untuk WHO LMS & DBMP** | **Gunakan MySQL untuk `food_items` (7.000+ item) & user/kuota** |

### 3.3 Seeder Wajib Sebelum Aplikasi Jalan
1. **Seeder `calculators`**: 44 metadata kalkulator lengkap dengan `slug`, `category`, `form_schema_json`, dan `references_json`.
2. **File referensi `internal/data/who_lms/*.csv`**: tabel LMS resmi WHO 2006 (0–60 bln: WFA, LHFA, WFL, WFH, BFA, HCFA, ACFA) & WHO 2007 (5–19 thn: BFA, HFA).
3. **File referensi `internal/data/dbmp.json`**: nilai gizi standar 8–9 golongan Daftar Bahan Makanan Penukar.
4. **Seeder `food_items`**: import CSV TKPI (Tabel Komposisi Pangan Indonesia) untuk fitur pencarian bahan makanan.
5. **Seeder `users` (dev only)**: 1 akun `admin` + 1 akun `user` biasa untuk *testing* login & RBAC.

---

## 4. Desain API Contract & Arsitektur Go Fiber

### 4.1 Daftar Endpoint REST API

| Method | Endpoint | Auth / Role | Fungsi |
|---|---|---|---|
| `POST` | `/api/v1/auth/register` | Publik | Daftar akun baru (role default `user`) |
| `POST` | `/api/v1/auth/login` | Publik | Login & dapatkan JWT / session cookie |
| `GET` | `/api/v1/auth/me` | Login | Profil user & role aktif |
| `GET` | `/api/v1/calculators` | Publik | List katalog kalkulator (`?q=`, `?category=`) |
| `GET` | `/api/v1/calculators/:slug` | Publik | Detail kalkulator, `form_schema`, dan `references` |
| `POST` | `/api/v1/calculators/:slug/calculate` | Login (`user`/`admin`) | Validasi input → eksekusi rumus → kembalikan hasil |
| `GET` | `/api/v1/foods?q=` | Publik | Autocomplete bahan makanan (untuk kalkulator #42) |
| `POST` | `/api/v1/admin/calculators` | `admin` | Tambah metadata kalkulator baru |
| `PATCH` | `/api/v1/admin/calculators/:slug` | `admin` | Edit/aktif/nonaktifkan kalkulator |
| `GET` | `/api/v1/admin/users` | `admin` | Kelola daftar user & role |

### 4.2 Contoh Kontrak JSON Standar (1 Dynamic Form untuk Semua 44 Kalkulator)

**Response `GET /api/v1/calculators/sg-dewasa`:**
```json
{
  "slug": "sg-dewasa",
  "name": "Status Gizi Dewasa (IMT)",
  "category": "antropometri",
  "fields": [
    {
      "name": "gender",
      "label": "Jenis Kelamin",
      "type": "segmented",
      "required": true,
      "default": "male",
      "options": [
        { "label": "Laki-laki", "value": "male" },
        { "label": "Perempuan", "value": "female" }
      ]
    },
    {
      "name": "weight_kg",
      "label": "Berat Badan",
      "type": "number",
      "unit": "kg",
      "required": true,
      "min": 1,
      "max": 400,
      "step": 0.1
    },
    {
      "name": "height_cm",
      "label": "Tinggi Badan",
      "type": "number",
      "unit": "cm",
      "required": true,
      "min": 50,
      "max": 260,
      "step": 0.1
    }
  ],
  "references": [
    { "title": "Permenkes RI No. 41 Tahun 2014", "note": "Ambang batas IMT untuk Indonesia" },
    { "title": "Modified Broca", "note": "Perhitungan Berat Badan Ideal (BBI)" }
  ]
}
```

**Request `POST /api/v1/calculators/sg-dewasa/calculate`:**
```json
{
  "inputs": {
    "gender": "male",
    "weight_kg": 72.5,
    "height_cm": 170
  }
}
```

**Response `200 OK`:**
```json
{
  "slug": "sg-dewasa",
  "summary": {
    "headline": "IMT 25.1 kg/m² — Berat Badan Lebih Ringan",
    "status": "warning"
  },
  "metrics": [
    { "key": "bmi", "label": "IMT", "value": 25.1, "unit": "kg/m²", "interpretation": "BB lebih tingkat ringan" },
    { "key": "bbi", "label": "BB Ideal (BBI)", "value": 63.0, "unit": "kg", "interpretation": "" },
    { "key": "bbi_pct", "label": "% BBI", "value": 115.1, "unit": "%", "interpretation": "" },
    { "key": "adjusted_bb", "label": "BB Adjusted", "value": 65.4, "unit": "kg", "interpretation": "Digunakan bila obesitas" }
  ],
  "steps": [
    "TB (m) = 170 / 100 = 1.70 m",
    "IMT = 72.5 / (1.70²) = 25.09 → dibulatkan 25.1 kg/m²",
    "BBI = 0.9 × (170 - 100) = 63.0 kg",
    "BB Adjusted = 63.0 + 0.25 × (72.5 - 63.0) = 65.4 kg"
  ],
  "references": [
    "Permenkes RI No. 41 Tahun 2014",
    "Modified Broca Formula"
  ],
  "copy_text": "IMT: 25.1 kg/m² (BB lebih ringan) | BBI: 63.0 kg (115.1%) | BB Adj: 65.4 kg"
}
```

### 4.3 Struktur Folder Go Fiber

```text
hitung-gizi-api/
├── cmd/server/main.go
├── internal/
│   ├── config/            # env, DB pool
│   ├── middleware/        # JWT auth, RequireRole, rate limit, CORS
│   ├── model/             # struct User, Calculator, FoodItem
│   ├── repository/        # query MySQL (users, calculators, food_items)
│   ├── service/           # auth service, calculator orchestrator
│   ├── handler/           # Go Fiber HTTP handlers
│   ├── data/              # //go:embed WHO LMS CSV & DBMP JSON
│   └── calculator/        # Inti Registry Pattern
│       ├── types.go       # Interface Calculator, CalcRequest, CalcResult
│       ├── registry.go    # Map slug -> Calculator
│       ├── helpers.go     # Rounding, safe division, unit convert, LMS math
│       ├── antropometri/  # 11 kalkulator
│       ├── kebutuhan/     # 5 kalkulator
│       ├── skrining/      # 20 kalkulator (bisa share 1 generic scoring engine!)
│       ├── klinis/        # 3 kalkulator
│       ├── asupan/        # 3 kalkulator
│       └── menu/          # 2 kalkulator
└── migrations/            # SQL migrations
```

### 4.4 Calculator Interface & Registry Pattern di Go

```go
// internal/calculator/types.go
package calculator

type Metric struct {
	Key            string  `json:"key"`
	Label          string  `json:"label"`
	Value          any     `json:"value"`
	Unit           string  `json:"unit,omitempty"`
	Interpretation string  `json:"interpretation,omitempty"`
}

type CalcResult struct {
	Slug       string   `json:"slug"`
	Summary    Summary  `json:"summary"`
	Metrics    []Metric `json:"metrics"`
	Steps      []string `json:"steps"`
	References []string `json:"references"`
	CopyText   string   `json:"copy_text"`
	ChartData  any      `json:"chart_data,omitempty"` // khusus grafik WHO
}

type Summary struct {
	Headline string `json:"headline"`
	Status   string `json:"status"` // "normal" | "warning" | "danger" | "info"
}

type Calculator interface {
	Slug() string
	Validate(inputs map[string]any) error
	Calculate(inputs map[string]any) (CalcResult, error)
}
```

```go
// internal/calculator/registry.go
package calculator

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu    sync.RWMutex
	items map[string]Calculator
}

func NewRegistry() *Registry {
	return &Registry{items: make(map[string]Calculator)}
}

func (r *Registry) Register(c Calculator) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[c.Slug()] = c
}

func (r *Registry) Get(slug string) (Calculator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.items[slug]
	if !ok {
		return nil, fmt.Errorf("calculator %q not found", slug)
	}
	return c, nil
}
```

> **Tip agar tidak ada kode berulang pada 20 kalkulator Skrining:** sebagian besar (MST, STAMP, STRONGkids, MUST, SNAQ, MNA-SF, dll.) hanya menjumlahkan skor dari dropdown. Buat 1 struct generik `QuestionnaireCalculator` yang membaca aturan skor & ambang interpretasi dari konfigurasi JSON/Go slice—cukup tulis *logic* khusus untuk GLIM, NRI, SGA, dan PG-SGA.

---

## 5. Bedah UI/UX & Fitur Pendukung

### 5.1 Halaman Katalog (`/calculators`)
- **Search Bar real-time**: filter nama, slug, atau kata kunci (mis. *"IMT"*, *"eGFR"*, *"MNA"*).
- **Filter Kategori**: tab/pills (*Semua*, *Antropometri*, *Kebutuhan*, *Skrining*, *Klinis*, *Asupan*, *Menu*).
- **Baris "Terakhir Dipakai"**: simpan maks. 4–5 slug di `localStorage`.
- **Toggle Favorit (Bintang)**: simpan array slug favorit di `localStorage` (atau sync ke DB per `user_id`).
- **Status Akses di kartu**:
  - Belum login: tetap tampil rapi, dengan label *"Login untuk menghitung"* saat membuka halaman kalkulator.
  - Sudah login: seluruh kartu terbuka bebas tanpa badge kuota atau paywall.
- **Grid Responsif**: 5 kolom desktop → 3 kolom tablet → 2 kolom mobile, plus toggle **Dark Mode**.

### 5.2 Halaman Kalkulator (`/calculators/:slug`)
- **Dynamic Form Renderer**: 1 komponen frontend yang merender tipe field dari API:
  - `segmented` (untuk pilihan 2–4 opsi seperti Laki-laki/Perempuan, posisi ukur, mode protein)
  - `number` (dengan suffix satuan `kg`, `cm`, `tahun` dan hint min/max)
  - `select` (dropdown metode / faktor aktivitas / skor skrining)
  - `date` (tanggal lahir & tanggal ukur)
  - `conditional` field (mis. field *"Usia kehamilan"* atau *"Lemak %"* yang muncul hanya saat opsi tertentu dipilih)
- **Pair Tombol Aksi**: **Hitung** (primary) dan **Kosongkan** (secondary/outline).
- **Panel Hasil**:
  - Kartu *headline* berwarna sesuai `summary.status` (hijau/kuning/merah/biru).
  - Grid metrik angka utama.
  - **Tombol Copy Hasil** (salin `copy_text` siap tempel ke CPPT / ADIME / WhatsApp) dengan toast *"Berhasil disalin!"*.
  - Grafik pertumbuhan (Recharts / Chart.js) khusus `sg-balita` & `sg-anak-remaja` dari `chart_data`.
- **Accordion "Rumus & sumber"** & **"Keterangan faktor"**: tertutup secara default agar form tetap bersih, tapi selalu bisa dibuka bahkan tanpa login.

---

## 6. Validasi & Edge Cases Medis / Teknis

| Kategori | Kasus Wajib Divalidasi di Backend Go |
|---|---|
| **Angka & Division by Zero** | Tolak nilai `<= 0` untuk BB, TB, umur (kecuali bayi 0 bulan), kreatinin, albumin. Gunakan helper `safeDiv(a, b)` agar tidak menghasilkan `NaN` atau `+Inf` (yang membuat `json.Marshal` gagal!). |
| **Batas Fisiologis Masuk Akal** | Contoh: `height_cm` dewasa 100–250 cm, `weight_kg` dewasa 20–400 kg, `gest_age_wk` ibu hamil 1–44 minggu, `albumin` 0.5–6.0 g/dL. |
| **Rentang Usia WHO LMS** | Balita: tepat `0–60` bulan (0–1856 hari). Anak & Remaja: `61–228` bulan (5–19 tahun). Tolak dengan pesan jelas jika umur di luar rentang atau `birth_date > measure_date`. |
| **Koreksi Posisi Ukur Balita** | WHO 2006: anak `<24 bln` idealnya **telentang (PB)**; jika diukur berdiri tambahkan `+0.7 cm`. Anak `>=24 bln` idealnya **berdiri (TB)**; jika diukur telentang kurangi `-0.7 cm`. |
| **WHO Restricted SD (`\|Z\| > 3`)** | Pada indikator berbasis berat (BB/U, BB/PB, IMT/U), wajib gunakan rumus koreksi ekor WHO (`SD23pos` / `SD23neg`) jika `Z > 3` atau `Z < -3` agar nilai Z ekstrem tidak melenceng jauh. |
| **Usia Koreksi Prematur** | Jika `gest_age_wk < 37`, kurangi umur kronologis sebesar `(40 - gest_age_wk) × 7` hari sampai usia kronologis 24 bulan (atau 36 bulan jika `<32` minggu). |
| **Pembulatan Desimal Konsisten** | Helper terpusat `math.Round`: IMT `1` desimal, Z-Score `2` desimal, Energi bilangan bulat (`0` desimal), Makronutrien (P/L/KH) `1` desimal, Cairan bilangan bulat (`10` mL atau `1` mL). |
| **Validasi Server-Side** | Validasi di frontend hanya untuk UX. Backend Go wajib memvalidasi ulang tipe data, batas min/max, enum yang sah, serta status langganan. |
| **Rate Limiting** | Pasang limiter Go Fiber (mis. maks 30 req/menit per user) pada endpoint `/calculate` dan `/auth/login`. |

---

## 7. Roadmap Pengerjaan Bertahap (Rekomendasi)

1. **Fase 1 — Fondasi Backend & Auth Role:** Setup Go Fiber, MySQL migrations (`users`, `calculators`, `food_items`), JWT auth, dan middleware `RequireRole`.
2. **Fase 2 — Registry & 3 Kalkulator Percontohan:** Bangun `Calculator` interface + `Registry`, lalu implementasi `sg-dewasa`, `keb-dewasa`, dan `skrining-mst` (1 rumus sederhana, 1 multi-metode, 1 skoring) untuk memvalidasi kontrak JSON Dynamic Form.
3. **Fase 3 — Dynamic Form Frontend:** Bangun halaman katalog (search, filter, favorit, terakhir dipakai) dan 1 komponen Dynamic Form + accordion *"Rumus & sumber"* + tombol copy hasil.
4. **Fase 4 — Embed WHO LMS & Kalkulator Kompleks:** Masukkan tabel CSV WHO 2006/2007 via `//go:embed`, implementasi `sg-balita`, `sg-anak-remaja`, dan `sg-ibu-hamil` + grafik pertumbuhan.
5. **Fase 5 — Ekspansi ke 44 Kalkulator & Panel Admin:** Tambahkan sisa kategori skrining (pakai generic scoring engine), klinis (eGFR, enteral, parenteral), asupan (DBMP & TKPI), menu/meal plan, lalu halaman admin untuk mengelola kalkulator, bahan makanan, dan user/role.
