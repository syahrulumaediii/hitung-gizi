-- 001_hitung_gizi_full.sql
-- Gabungan lengkap migrasi 001 s.d. 038 (skema + seed + pembaruan kalkulator)

-- ====================================================================
-- SOURCE: 001_init.sql
-- ====================================================================
-- 001_init.sql
-- Skema awal Hitung Gizi (100% gratis, login berbasis role)

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    email         VARCHAR(191) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(150) NOT NULL,
    role          ENUM('user', 'admin') NOT NULL DEFAULT 'user',
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS calculators (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    slug             VARCHAR(80) NOT NULL UNIQUE,
    name             VARCHAR(150) NOT NULL,
    category         VARCHAR(80) NOT NULL,
    short_desc       VARCHAR(255) NOT NULL,
    icon_name        VARCHAR(50) NOT NULL DEFAULT 'calculator',
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order       SMALLINT UNSIGNED NOT NULL DEFAULT 0,
    form_schema_json JSON NOT NULL,
    references_json  JSON NOT NULL,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_calc_cat_order (category, is_active, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS food_items (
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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ====================================================================
-- SOURCE: 002_seed_calculators.sql
-- ====================================================================
-- 002_seed_calculators.sql
-- Seeder metadata & form schema dinamis untuk 3 kalkulator percontohan (Fase 2)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'sg-dewasa',
  'Status Gizi Dewasa (IMT)',
  'antropometri',
  'Hitung IMT, kategori status gizi Indonesia, BB Ideal (BBI), % BBI, dan BB Adjusted.',
  'scale',
  TRUE,
  1,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"weight_kg","label":"Berat Badan","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"height_cm","label":"Tinggi Badan","type":"number","unit":"cm","required":true,"min":50,"max":260,"step":0.1}
  ]',
  '[
    {"title":"Permenkes RI No. 41 Tahun 2014","note":"Ambang batas IMT Indonesia (<17.0, 17.0–18.4, 18.5–25.0, 25.1–27.0, >27.0)."},
    {"title":"Modified Broca","note":"BBI = 0.9 × (TB − 100); tanpa 0.9 bila laki-laki <160 cm atau perempuan <150 cm."}
  ]'
),
(
  'keb-dewasa',
  'Kebutuhan Gizi Dewasa',
  'kebutuhan',
  'Hitung kebutuhan energi (BMR/TEE), protein, lemak, karbohidrat, dan cairan harian.',
  'flame',
  TRUE,
  1,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
    {"name":"weight_kg","label":"Berat Badan","type":"number","unit":"kg","required":true,"min":20,"max":400,"step":0.1},
    {"name":"height_cm","label":"Tinggi Badan","type":"number","unit":"cm","required":true,"min":100,"max":250,"step":0.1},
    {"name":"method","label":"Metode Perhitungan","type":"select","required":true,"default":"mifflin","options":[{"label":"Mifflin-St Jeor (1990)","value":"mifflin"},{"label":"Harris-Benedict (1919)","value":"harris_benedict"},{"label":"kkal/kg BB","value":"per_kg"}]},
    {"name":"weight_mode","label":"Berat Badan yang Dipakai","type":"segmented","required":false,"default":"auto","options":[{"label":"Otomatis","value":"auto"},{"label":"Aktual","value":"actual"},{"label":"BBI","value":"bbi"},{"label":"Adjusted","value":"adjusted"}]},
    {"name":"activity_factor","label":"Faktor Aktivitas","type":"select","required":false,"default":1.2,"options":[{"label":"Bedrest / Sedenter (1.2)","value":1.2},{"label":"Ringan (1.375)","value":1.375},{"label":"Sedang (1.55)","value":1.55},{"label":"Berat (1.725)","value":1.725},{"label":"Ekstra Aktif (1.9)","value":1.9}]},
    {"name":"stress_factor","label":"Faktor Stres","type":"select","required":false,"default":1.0,"options":[{"label":"Tanpa stres (1.0)","value":1.0},{"label":"Stres ringan (1.1)","value":1.1},{"label":"Infeksi/bedah sedang (1.2)","value":1.2},{"label":"Sepsis/trauma berat (1.3)","value":1.3},{"label":"Luka bakar (1.5)","value":1.5}]},
    {"name":"target_kcal","label":"Target Energi","type":"select","required":false,"default":0,"options":[{"label":"Mempertahankan (0 kkal)","value":0},{"label":"Turun perlahan (−300 kkal)","value":-300},{"label":"Turun (−500 kkal)","value":-500},{"label":"Naik perlahan (+300 kkal)","value":300},{"label":"Naik (+500 kkal)","value":500}]},
    {"name":"protein_mode","label":"Mode Protein","type":"segmented","required":false,"default":"g_per_kg","options":[{"label":"g/kg BB","value":"g_per_kg"},{"label":"% Energi","value":"pct"}]},
    {"name":"protein_value","label":"Nilai Protein","type":"number","required":false,"default":1.0,"min":0.4,"max":40,"step":0.1},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"%","required":false,"default":25,"min":10,"max":45,"step":1},
    {"name":"fluid_mode","label":"Kebutuhan Cairan","type":"segmented","required":false,"default":"ml_per_kcal","options":[{"label":"1 mL/kkal","value":"ml_per_kcal"},{"label":"30 mL/kg","value":"ml_per_kg"},{"label":"Tidak dihitung","value":"none"}]}
  ]',
  '[
    {"title":"Mifflin-St Jeor (1990)","note":"Pria: (10×BB)+(6.25×TB)−(5×U)+5; Wanita: −161."},
    {"title":"Harris-Benedict (1919)","note":"Rumus klasik BMR berdasarkan berat, tinggi, dan usia."},
    {"title":"IOM DRI (2005)","note":"Distribusi makronutrien protein, lemak, dan karbohidrat."}
  ]'
),
(
  'skrining-mst',
  'MST (Dewasa)',
  'skrining',
  'Malnutrition Screening Tool cepat untuk dewasa di rawat inap atau rawat jalan.',
  'clipboard-check',
  TRUE,
  1,
  '[
    {"name":"weight_loss","label":"Apakah pasien mengalami penurunan BB tanpa direncanakan?","type":"select","required":true,"default":"none","options":[{"label":"Tidak ada penurunan BB (0)","value":"none"},{"label":"Tidak yakin (2)","value":"unsure"},{"label":"Ya, turun 1–5 kg (1)","value":"1_5_kg"},{"label":"Ya, turun 6–10 kg (2)","value":"6_10_kg"},{"label":"Ya, turun 11–15 kg (3)","value":"11_15_kg"},{"label":"Ya, turun >15 kg (4)","value":"over_15"},{"label":"Ya, tetapi tidak tahu jumlahnya (2)","value":"unk_count"}]},
    {"name":"poor_appetite","label":"Apakah asupan makan berkurang karena nafsu makan menurun?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]}
  ]',
  '[
    {"title":"Ferguson M et al. (1999)","note":"Skor ≥2 menandakan pasien berisiko malnutrisi dan perlu asesmen gizi lanjutan."}
  ]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);

-- ====================================================================
-- SOURCE: 003_seed_fase4.sql
-- ====================================================================
-- 003_seed_fase4.sql
-- Seeder Fase 4: 12 kalkulator baru (total 15) + info tooltip untuk keb-dewasa

UPDATE calculators
SET form_schema_json = '[
  {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
  {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
  {"name":"weight_kg","label":"Berat Badan","type":"number","unit":"kg","required":true,"min":20,"max":400,"step":0.1},
  {"name":"height_cm","label":"Tinggi Badan","type":"number","unit":"cm","required":true,"min":100,"max":250,"step":0.1},
  {"name":"method","label":"Metode Perhitungan","type":"select","required":true,"default":"mifflin","options":[{"label":"Mifflin-St Jeor (1990)","value":"mifflin"},{"label":"Harris-Benedict (1919)","value":"harris_benedict"},{"label":"kkal/kg BB","value":"per_kg"}]},
  {"name":"weight_mode","label":"Berat Badan yang Dipakai","type":"segmented","required":false,"default":"auto","options":[{"label":"Otomatis","value":"auto"},{"label":"Aktual","value":"actual"},{"label":"BBI","value":"bbi"},{"label":"Adjusted","value":"adjusted"}]},
  {"name":"activity_factor","label":"Faktor Aktivitas","type":"select","required":false,"default":1.2,"info":"Sedenter/bedrest (1.2): sedikit/tanpa olahraga. Ringan (1.375): aktivitas ringan 1–3x/mgg. Sedang (1.55): 3–5x/mgg. Berat (1.725): 6–7x/mgg. Ekstra aktif (1.9): kerja fisik berat/atlet.","options":[{"label":"Sedenter 1.2","value":1.2},{"label":"Ringan 1.375","value":1.375},{"label":"Sedang 1.55","value":1.55},{"label":"Berat 1.725","value":1.725},{"label":"Ekstra Aktif 1.9","value":1.9}]},
  {"name":"stress_factor","label":"Faktor Stres","type":"select","required":false,"default":1.0,"info":"Tanpa stres (1.0): rawat jalan/sehat. Ringan (1.1): operasi minor. Sedang (1.2): infeksi/bedah sedang. Berat (1.3): sepsis/trauma. Luka bakar (1.5): metabolisme sangat meningkat.","options":[{"label":"Tanpa stres 1.0","value":1.0},{"label":"Stres ringan 1.1","value":1.1},{"label":"Infeksi/bedah sedang 1.2","value":1.2},{"label":"Sepsis/trauma berat 1.3","value":1.3},{"label":"Luka bakar 1.5","value":1.5}]},
  {"name":"target_kcal","label":"Target Energi","type":"select","required":false,"default":0,"options":[{"label":"Mempertahankan (0 kkal)","value":0},{"label":"Turun perlahan (−300 kkal)","value":-300},{"label":"Turun (−500 kkal)","value":-500},{"label":"Naik perlahan (+300 kkal)","value":300},{"label":"Naik (+500 kkal)","value":500}]},
  {"name":"protein_mode","label":"Mode Protein","type":"segmented","required":false,"default":"g_per_kg","options":[{"label":"g/kg BB","value":"g_per_kg"},{"label":"% Energi","value":"pct"}]},
  {"name":"protein_value","label":"Nilai Protein","type":"number","required":false,"default":1.0,"min":0.4,"max":40,"step":0.1},
  {"name":"fat_pct","label":"Lemak","type":"number","unit":"%","required":false,"default":25,"min":10,"max":45,"step":1},
  {"name":"fluid_mode","label":"Kebutuhan Cairan","type":"segmented","required":false,"default":"ml_per_kcal","options":[{"label":"1 mL/kkal","value":"ml_per_kcal"},{"label":"30 mL/kg","value":"ml_per_kg"},{"label":"Tidak dihitung","value":"none"}]}
]'
WHERE slug = 'keb-dewasa';

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'perubahan-bb',
  'Perubahan Berat Badan',
  'antropometri',
  'Hitung persentase perubahan BB dan klasifikasi bermakna/berat (Blackburn & ASPEN).',
  'trending-down', TRUE, 2,
  '[
    {"name":"initial_weight_kg","label":"Berat Badan Awal","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"current_weight_kg","label":"Berat Badan Saat Ini","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"duration_months","label":"Periode Perubahan","type":"number","unit":"bulan","required":false,"default":1,"min":0.1,"max":60,"step":0.25,"info":"Isi 0.25 untuk 1 minggu, 1 untuk 1 bulan, 3 untuk 3 bulan, 6 untuk 6 bulan."}
  ]',
  '[{"title":"Blackburn GL et al. (1977)","note":"Ambang penurunan berat badan bermakna dan berat."},{"title":"ASPEN/AND Consensus (2012)","note":"Kriteria klinis malnutrisi."}]'
),
(
  'estimasi-tb',
  'Estimasi Tinggi Badan',
  'antropometri',
  'Estimasi tinggi badan pasien bedridden dari tinggi lutut (Chumlea), demispan, atau armspan.',
  'ruler', TRUE, 3,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
    {"name":"method","label":"Metode Pengukuran","type":"select","required":true,"default":"knee_height","options":[{"label":"Tinggi Lutut (Chumlea)","value":"knee_height"},{"label":"Demispan (Bassey)","value":"demispan"},{"label":"Rentang Lengan (Armspan)","value":"armspan"}]},
    {"name":"value_cm","label":"Nilai Pengukuran","type":"number","unit":"cm","required":true,"min":20,"max":240,"step":0.1}
  ]',
  '[{"title":"Chumlea WC et al. (1985)","note":"Estimasi tinggi badan dewasa/lansia dari tinggi lutut."},{"title":"Bassey (1986)","note":"Estimasi tinggi badan dari demispan."}]'
),
(
  'koreksi-edema-asites',
  'Koreksi Edema & Asites',
  'antropometri',
  'Hitung berat badan kering (dry weight) pada pasien dengan edema atau asites.',
  'droplets', TRUE, 4,
  '[
    {"name":"current_weight_kg","label":"Berat Badan Aktual","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"edema_grade","label":"Derajat Edema","type":"select","required":false,"default":"none","info":"Ringan (pergelangan kaki): −1 kg | Sedang (lutut): −5 kg | Berat (anasarka): −10 kg.","options":[{"label":"Tidak ada (0 kg)","value":"none"},{"label":"Ringan (−1 kg)","value":"minimal"},{"label":"Sedang (−5 kg)","value":"moderate"},{"label":"Berat (−10 kg)","value":"severe"}]},
    {"name":"ascites_grade","label":"Derajat Asites","type":"select","required":false,"default":"none","info":"Ringan: −2.2 kg | Sedang: −6 kg | Berat: −14 kg.","options":[{"label":"Tidak ada (0 kg)","value":"none"},{"label":"Ringan (−2.2 kg)","value":"minimal"},{"label":"Sedang (−6 kg)","value":"moderate"},{"label":"Berat (−14 kg)","value":"severe"}]}
  ]',
  '[{"title":"AND / KDOQI","note":"Standar koreksi cairan edema dan asites untuk estimasi BB kering."}]'
),
(
  'keb-cairan',
  'Kebutuhan Cairan',
  'kebutuhan',
  'Hitung kebutuhan cairan harian dengan metode Holliday-Segar, mL/kg BB, atau 1 mL/kkal.',
  'droplet', TRUE, 2,
  '[
    {"name":"weight_kg","label":"Berat Badan","type":"number","unit":"kg","required":true,"min":1,"max":300,"step":0.1},
    {"name":"method","label":"Metode","type":"select","required":true,"default":"holliday_segar","options":[{"label":"Holliday-Segar","value":"holliday_segar"},{"label":"30 mL/kg BB","value":"ml_30_kg"},{"label":"35 mL/kg BB","value":"ml_35_kg"},{"label":"1 mL/kkal","value":"ml_per_kcal"}]},
    {"name":"energy_kcal","label":"Target Energi (khusus 1 mL/kkal)","type":"number","unit":"kkal","required":false,"default":1800,"min":100,"max":6000,"step":50},
    {"name":"fever_c","label":"Suhu Tubuh (koreksi demam)","type":"number","unit":"°C","required":false,"default":37,"min":34,"max":43,"step":0.1,"info":"Bila >37°C, cairan ditambah 12% per 1°C kenaikan suhu."}
  ]',
  '[{"title":"Holliday MA & Segar WE (1957)","note":"100 mL/kg (10 kg pertama), 50 mL/kg (10 kg kedua), 20 mL/kg sisanya."}]'
),
(
  'skrining-must',
  'MUST (Dewasa)',
  'skrining',
  'Malnutrition Universal Screening Tool untuk dewasa (IMT, turun BB, penyakit akut).',
  'clipboard-check', TRUE, 2,
  '[
    {"name":"bmi_score","label":"IMT (kg/m²)","type":"select","required":true,"default":"gt_20","options":[{"label":">20 (0)","value":"gt_20"},{"label":"18.5–20.0 (1)","value":"18_5_20"},{"label":"<18.5 (2)","value":"lt_18_5"}]},
    {"name":"weight_loss_score","label":"Penurunan BB 3–6 bulan terakhir","type":"select","required":true,"default":"lt_5","options":[{"label":"<5% (0)","value":"lt_5"},{"label":"5–10% (1)","value":"5_10"},{"label":">10% (2)","value":"gt_10"}]},
    {"name":"acute_effect","label":"Penyakit akut & tidak ada asupan >5 hari?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]}
  ]',
  '[{"title":"BAPEN (2003)","note":"Skor 0 rendah, 1 sedang, ≥2 risiko tinggi malnutrisi."}]'
),
(
  'skrining-strongkids',
  'STRONGkids (Anak)',
  'skrining',
  'Skrining risiko malnutrisi untuk anak usia 1 bulan hingga 18 tahun di rumah sakit.',
  'baby', TRUE, 3,
  '[
    {"name":"clinical_status","label":"Tampak kurang gizi secara klinis?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"high_risk_disease","label":"Penyakit berisiko tinggi malnutrisi / bedah mayor?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"intake_loss","label":"Asupan makan turun / diare / muntah berlebihan?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"weight_loss","label":"Penurunan BB atau tidak naik BB pada bayi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]}
  ]',
  '[{"title":"Hulst JM et al. (2010)","note":"Skor 0 rendah, 1–3 sedang, 4–5 risiko tinggi."}]'
),
(
  'skrining-snaq',
  'SNAQ (Dewasa)',
  'skrining',
  'Short Nutritional Assessment Questionnaire untuk deteksi cepat malnutrisi rawat inap.',
  'clipboard-list', TRUE, 4,
  '[
    {"name":"weight_loss","label":"Penurunan BB tidak disengaja","type":"select","required":true,"default":"no","options":[{"label":"Tidak ada (0)","value":"no"},{"label":">3 kg dalam 1 bulan (2)","value":"3kg_1mo"},{"label":">6 kg dalam 6 bulan (3)","value":"6kg_6mo"}]},
    {"name":"appetite_loss","label":"Nafsu makan menurun 1 bulan terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"sip_feed","label":"Pakai suplemen cair / sonde 1 bulan terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]}
  ]',
  '[{"title":"Kruizenga HM et al. (2005)","note":"Skor 0–1 normal, 2 sedang, ≥3 malnutrisi berat."}]'
),
(
  'skrining-mna-sf',
  'MNA-SF (Lansia)',
  'skrining',
  'Mini Nutritional Assessment Short-Form khusus skrining gizi lansia (≥60 tahun).',
  'heart-pulse', TRUE, 5,
  '[
    {"name":"food_intake","label":"Penurunan asupan makan 3 bulan terakhir","type":"select","required":true,"default":"none","options":[{"label":"Penurunan berat (0)","value":"severe"},{"label":"Penurunan sedang (1)","value":"moderate"},{"label":"Tidak menurun (2)","value":"none"}]},
    {"name":"weight_loss","label":"Penurunan BB 3 bulan terakhir","type":"select","required":true,"default":"none","options":[{"label":">3 kg (0)","value":"gt_3"},{"label":"Tidak tahu (1)","value":"unk"},{"label":"1–3 kg (2)","value":"1_3"},{"label":"Tidak turun (3)","value":"none"}]},
    {"name":"mobility","label":"Mobilitas","type":"select","required":true,"default":"outdoor","options":[{"label":"Hanya di tempat tidur/kursi (0)","value":"bed_chair"},{"label":"Bisa di dalam rumah (1)","value":"indoor"},{"label":"Bisa keluar rumah (2)","value":"outdoor"}]},
    {"name":"stress_acute","label":"Stres psikologis / penyakit akut 3 bulan terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Ya (0)","value":"yes"},{"label":"Tidak (2)","value":"no"}]},
    {"name":"neuropsych","label":"Masalah neuropsikologis","type":"select","required":true,"default":"none","options":[{"label":"Demensia/depresi berat (0)","value":"severe"},{"label":"Demensia ringan (1)","value":"mild"},{"label":"Tidak ada (2)","value":"none"}]},
    {"name":"bmi_or_cc","label":"IMT (atau lingkar betis bila tidak ada)","type":"select","required":true,"default":"gte_23","options":[{"label":"IMT <19 (0)","value":"lt_19"},{"label":"IMT 19–<21 (1)","value":"19_21"},{"label":"IMT 21–<23 (2)","value":"21_23"},{"label":"IMT ≥23 (3)","value":"gte_23"}]}
  ]',
  '[{"title":"Kaiser MJ et al. (2009)","note":"Skor 12–14 normal, 8–11 risiko malnutrisi, 0–7 malnutrisi."}]'
),
(
  'skrining-pnst',
  'PNST (Anak)',
  'skrining',
  'Pediatric Nutrition Screening Tool cepat 4 pertanyaan ya/tidak.',
  'check-square', TRUE, 6,
  '[
    {"name":"q1_loss","label":"Apakah anak kehilangan BB tanpa sengaja?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"q2_gain","label":"Penambahan BB anak kurang beberapa bulan terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"q3_intake","label":"Asupan makan/minum anak menurun?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"q4_thin","label":"Anak tampak kurus / kurang gizi secara fisik?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]}
  ]',
  '[{"title":"White M et al. (2016)","note":"≥2 jawaban Ya menunjukkan risiko malnutrisi."}]'
),
(
  'egfr-kreatinin',
  'eGFR & Klirens Kreatinin',
  'klinis',
  'Hitung fungsi ginjal dengan CKD-EPI 2021 (tanpa ras) atau Cockcroft-Gault.',
  'activity', TRUE, 1,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"formula","label":"Rumus","type":"segmented","required":true,"default":"ckd_epi_2021","options":[{"label":"CKD-EPI 2021","value":"ckd_epi_2021"},{"label":"Cockcroft-Gault","value":"cockcroft_gault"}]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
    {"name":"creatinine_mg_dl","label":"Kreatinin Serum (SCr)","type":"number","unit":"mg/dL","required":true,"min":0.1,"max":30,"step":0.01},
    {"name":"weight_kg","label":"Berat Badan (wajib untuk Cockcroft-Gault)","type":"number","unit":"kg","required":false,"default":60,"min":20,"max":300,"step":0.1}
  ]',
  '[{"title":"CKD-EPI 2021 (Inker et al.)","note":"Rumus eGFR dewasa tanpa faktor ras."},{"title":"Cockcroft-Gault (1976)","note":"Estimasi klirens kreatinin berbasis berat badan."},{"title":"KDIGO (2024)","note":"Stadium PGK/CKD G1–G5."}]'
),
(
  'kalkulator-enteral',
  'Kalkulator Enteral',
  'klinis',
  'Hitung volume harian nutrisi enteral, mL per pemberian, kecepatan drip, dan estimasi protein.',
  'flask-conical', TRUE, 2,
  '[
    {"name":"target_kcal","label":"Target Energi Enteral","type":"number","unit":"kkal","required":true,"min":100,"max":6000,"step":50},
    {"name":"kcal_per_ml","label":"Densitas Formula","type":"number","unit":"kkal/mL","required":false,"default":1.0,"min":0.3,"max":3.0,"step":0.1},
    {"name":"feeds_per_day","label":"Frekuensi Pemberian","type":"number","unit":"x/hari","required":false,"default":6,"min":1,"max":24,"step":1},
    {"name":"protein_per_100ml","label":"Protein per 100 mL","type":"number","unit":"g","required":false,"default":4.0,"min":0,"max":20,"step":0.1},
    {"name":"flush_water_ml","label":"Air Bilas per Pemberian","type":"number","unit":"mL","required":false,"default":30,"min":0,"max":200,"step":5}
  ]',
  '[{"title":"ASPEN Enteral Nutrition Guidelines","note":"Perhitungan dasar volume, dosis bolus/drip, dan air bilas."}]'
),
(
  'persen-asupan',
  'Persen Asupan',
  'asupan',
  'Bandingkan asupan aktual energi & makronutrien terhadap kebutuhan target (WNPG).',
  'percent', TRUE, 1,
  '[
    {"name":"actual_energy","label":"Energi Aktual","type":"number","unit":"kkal","required":true,"min":0.1,"max":10000,"step":1},
    {"name":"target_energy","label":"Energi Target","type":"number","unit":"kkal","required":true,"min":0.1,"max":10000,"step":1},
    {"name":"actual_protein","label":"Protein Aktual (opsional)","type":"number","unit":"g","required":false,"min":0,"max":500,"step":0.1},
    {"name":"target_protein","label":"Protein Target (opsional)","type":"number","unit":"g","required":false,"min":0,"max":500,"step":0.1},
    {"name":"actual_fat","label":"Lemak Aktual (opsional)","type":"number","unit":"g","required":false,"min":0,"max":500,"step":0.1},
    {"name":"target_fat","label":"Lemak Target (opsional)","type":"number","unit":"g","required":false,"min":0,"max":500,"step":0.1},
    {"name":"actual_carb","label":"Karbohidrat Aktual (opsional)","type":"number","unit":"g","required":false,"min":0,"max":1500,"step":0.1},
    {"name":"target_carb","label":"Karbohidrat Target (opsional)","type":"number","unit":"g","required":false,"min":0,"max":1500,"step":0.1}
  ]',
  '[{"title":"WNPG / Kemenkes RI","note":"<80% Kurang, 80–110% Cukup/Baik, >110% Lebih."}]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);

-- ====================================================================
-- SOURCE: 004_seed_fase5.sql
-- ====================================================================
-- 004_seed_fase5.sql
-- Seeder Fase 5: 7 kalkulator baru (total 22 di semua 6 kategori)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'koreksi-amputasi',
  'Koreksi Amputasi',
  'antropometri',
  'Estimasi berat badan penuh pasien amputasi berdasarkan persentase segmen Osterkamp (1995).',
  'accessibility', TRUE, 5,
  '[
    {"name":"current_weight_kg","label":"Berat Badan Aktual","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"left_arm","label":"Lengan Kiri","type":"select","required":false,"default":"none","options":[{"label":"Utuh (0%)","value":"none"},{"label":"Tangan (0.7%)","value":"hand"},{"label":"Lengan bawah (2.3%)","value":"forearm"},{"label":"Seluruh lengan (5.0%)","value":"entire_arm"}]},
    {"name":"right_arm","label":"Lengan Kanan","type":"select","required":false,"default":"none","options":[{"label":"Utuh (0%)","value":"none"},{"label":"Tangan (0.7%)","value":"hand"},{"label":"Lengan bawah (2.3%)","value":"forearm"},{"label":"Seluruh lengan (5.0%)","value":"entire_arm"}]},
    {"name":"left_leg","label":"Tungkai Kiri","type":"select","required":false,"default":"none","options":[{"label":"Utuh (0%)","value":"none"},{"label":"Kaki (1.5%)","value":"foot"},{"label":"Bawah lutut (5.9%)","value":"below_knee"},{"label":"Seluruh tungkai (16.0%)","value":"entire_leg"}]},
    {"name":"right_leg","label":"Tungkai Kanan","type":"select","required":false,"default":"none","options":[{"label":"Utuh (0%)","value":"none"},{"label":"Kaki (1.5%)","value":"foot"},{"label":"Bawah lutut (5.9%)","value":"below_knee"},{"label":"Seluruh tungkai (16.0%)","value":"entire_leg"}]}
  ]',
  '[{"title":"Osterkamp LK (1995)","note":"Persentase bobot segmen tubuh untuk koreksi berat badan amputasi."}]'
),
(
  'skrining-stamp',
  'STAMP (Anak)',
  'skrining',
  'Screening Tool for the Assessment of Malnutrition in Paediatrics (rawat inap anak).',
  'baby', TRUE, 7,
  '[
    {"name":"diagnosis","label":"Implikasi gizi dari diagnosis klinis","type":"select","required":true,"default":"none","options":[{"label":"Tidak ada implikasi gizi (0)","value":"none"},{"label":"Kemungkinan ada implikasi (2)","value":"possible"},{"label":"Pasti ada implikasi gizi (3)","value":"definite"}]},
    {"name":"intake","label":"Asupan makan anak","type":"select","required":true,"default":"normal","options":[{"label":"Normal / tidak berubah (0)","value":"normal"},{"label":"Menurun baru-baru ini (2)","value":"decreased"},{"label":"Tidak ada asupan (3)","value":"none"}]},
    {"name":"anthropometry","label":"Status berat & tinggi badan","type":"select","required":true,"default":"normal","options":[{"label":"Normal / sesuai kurva (0)","value":"normal"},{"label":"Selisih ≥1–2 jalur sentil (1)","value":"discrepancy_1"},{"label":"Selisih >3 jalur sentil / sangat kurus (3)","value":"discrepancy_3"}]}
  ]',
  '[{"title":"McCarthy H et al. (2012)","note":"Skor 0–1 rendah, 2–3 sedang, ≥4 risiko tinggi."}]'
),
(
  'skrining-pyms',
  'PYMS (Anak)',
  'skrining',
  'Paediatric Yorkhill Malnutrition Score untuk skrining anak usia 1–16 tahun.',
  'shield-check', TRUE, 8,
  '[
    {"name":"bmi","label":"IMT di bawah cut-off (<persentil ke-2)?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"weight_loss","label":"Penurunan berat badan akhir-akhir ini?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"intake","label":"Asupan makan berkurang ≥1 minggu?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"acute_effect","label":"Kondisi saat ini akan menurunkan status gizi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]}
  ]',
  '[{"title":"Gerasimidis K et al. (2010)","note":"Skor 0 rendah, 1 sedang, ≥2 risiko tinggi."}]'
),
(
  'skrining-mnutric',
  'mNUTRIC (ICU)',
  'skrining',
  'Modified NUTRIC Score untuk skrining risiko gizi pasien kritis ICU (tanpa IL-6).',
  'heart-pulse', TRUE, 9,
  '[
    {"name":"age","label":"Usia Pasien","type":"select","required":true,"default":"lt_50","options":[{"label":"<50 tahun (0)","value":"lt_50"},{"label":"50–74 tahun (1)","value":"50_74"},{"label":"≥75 tahun (2)","value":"gte_75"}]},
    {"name":"apache_ii","label":"Skor APACHE II","type":"select","required":true,"default":"lt_15","options":[{"label":"<15 (0)","value":"lt_15"},{"label":"15–19 (1)","value":"15_19"},{"label":"20–27 (2)","value":"20_27"},{"label":"≥28 (3)","value":"gte_28"}]},
    {"name":"sofa","label":"Skor SOFA","type":"select","required":true,"default":"lt_6","options":[{"label":"<6 (0)","value":"lt_6"},{"label":"6–9 (1)","value":"6_9"},{"label":"≥10 (2)","value":"gte_10"}]},
    {"name":"comorbidities","label":"Jumlah Komorbiditas","type":"segmented","required":true,"default":"0_1","options":[{"label":"0–1 (0)","value":"0_1"},{"label":"≥2 (1)","value":"gte_2"}]},
    {"name":"hosp_days","label":"Lama Rawat RS Sebelum ICU","type":"segmented","required":true,"default":"lt_1","options":[{"label":"<1 hari (0)","value":"lt_1"},{"label":"≥1 hari (1)","value":"gte_1"}]}
  ]',
  '[{"title":"Rahman A et al. (2016)","note":"Skor 0–4 risiko rendah, 5–9 risiko gizi tinggi."}]'
),
(
  'skrining-nri',
  'NRI (Dewasa)',
  'skrining',
  'Nutritional Risk Index berdasarkan kadar albumin serum dan rasio BB aktual/biasa.',
  'test-tube', TRUE, 10,
  '[
    {"name":"albumin_g_dl","label":"Albumin Serum","type":"number","unit":"g/dL","required":true,"min":0.5,"max":6.5,"step":0.01},
    {"name":"current_weight_kg","label":"Berat Badan Kini","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"usual_weight_kg","label":"Berat Badan Biasa","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1}
  ]',
  '[{"title":"Buzby GP et al. (1988)","note":"NRI = (1.519 × Alb g/L) + 41.7 × (BB kini / BB biasa)."}]'
),
(
  'kalkulator-parenteral',
  'Kalkulator Parenteral',
  'klinis',
  'Hitung kalori total, osmolaritas, keamanan jalur perifer/sentral, dan rasio NPC:N.',
  'syringe', TRUE, 3,
  '[
    {"name":"dextrose_g","label":"Dextrose","type":"number","unit":"g","required":true,"default":150,"min":0,"max":1000,"step":5},
    {"name":"amino_acid_g","label":"Asam Amino","type":"number","unit":"g","required":true,"default":60,"min":0,"max":300,"step":1},
    {"name":"lipid_g","label":"Lipid","type":"number","unit":"g","required":true,"default":40,"min":0,"max":250,"step":1},
    {"name":"total_volume_l","label":"Total Volume Cairan","type":"number","unit":"L","required":true,"default":1.5,"min":0.25,"max":5.0,"step":0.1},
    {"name":"infusion_hours","label":"Durasi Infus","type":"number","unit":"jam","required":false,"default":24,"min":6,"max":24,"step":1}
  ]',
  '[{"title":"ASPEN Safe Practices for PN","note":"Jalur perifer direkomendasikan bila estimasi osmolaritas <900 mOsm/L."}]'
),
(
  'meal-plan-otomatis',
  'Meal Plan (Distribusi Energi)',
  'menu',
  'Bagi target energi & makronutrien otomatis ke jadwal makan utama dan selingan.',
  'utensils', TRUE, 1,
  '[
    {"name":"target_kcal","label":"Target Energi Harian","type":"number","unit":"kkal","required":true,"default":1800,"min":800,"max":5000,"step":50},
    {"name":"diet_type","label":"Jenis Diet","type":"select","required":true,"default":"normal","options":[{"label":"Normal / Seimbang (P15 L25 KH60)","value":"normal"},{"label":"Diabetes Melitus (P20 L25 KH55)","value":"dm"},{"label":"TETP / Tinggi Protein (P20 L25 KH55)","value":"tinggi_protein"},{"label":"Rendah Protein / CKD (P10 L25 KH65)","value":"rendah_protein"}]},
    {"name":"meal_freq","label":"Pola Makan","type":"select","required":true,"default":"3_main_2_snack","options":[{"label":"3x Makan Utama + 2x Selingan","value":"3_main_2_snack"},{"label":"3x Makan Utama + 1x Selingan","value":"3_main_1_snack"},{"label":"3x Makan Utama","value":"3_main"}]}
  ]',
  '[{"title":"Pedoman Diet / DBMP Kemenkes RI","note":"Distribusi standar kalori per waktu makan."}]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);

-- ====================================================================
-- SOURCE: 005_seed_fase6.sql
-- ====================================================================
-- 005_seed_fase6.sql
-- Seeder Fase 6: 15 kalkulator baru (total 37 dari 44)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'lila-persen-lemak', 'LILA & Persen Lemak Tubuh', 'antropometri',
  'Hitung % LILA dan estimasi % lemak tubuh (Durnin-Womersley 4 lipatan + Siri).', 'ruler', TRUE, 6,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":17,"max":100,"step":1},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm","required":true,"min":10,"max":70,"step":0.1},
    {"name":"biceps_mm","label":"Lipatan Biseps (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5},
    {"name":"triceps_mm","label":"Lipatan Triseps (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5},
    {"name":"subscap_mm","label":"Lipatan Subskapula (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5},
    {"name":"suprailiac_mm","label":"Lipatan Suprailiaka (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5}
  ]',
  '[{"title":"Durnin & Womersley (1974) + Siri (1956)","note":"Estimasi % lemak tubuh dari 4 lipatan kulit."}]'
),
(
  'estimasi-bb', 'Estimasi Berat Badan', 'antropometri',
  'Estimasi berat badan pasien bedridden dari tinggi lutut & LiLA (Chumlea 1988).', 'scale', TRUE, 7,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"knee_height_cm","label":"Tinggi Lutut","type":"number","unit":"cm","required":true,"min":30,"max":80,"step":0.1},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm","required":true,"min":10,"max":70,"step":0.1}
  ]',
  '[{"title":"Chumlea WC et al. (1988)","note":"Estimasi BB dewasa/lansia non-ambulatory."}]'
),
(
  'sg-ibu-hamil', 'Status Gizi Ibu Hamil', 'antropometri',
  'Evaluasi IMT pra-hamil, risiko KEK (LiLA <23.5 cm), dan target kenaikan BB IOM 2009.', 'heart', TRUE, 8,
  '[
    {"name":"pre_weight_kg","label":"BB Pra-hamil","type":"number","unit":"kg","required":true,"min":25,"max":250,"step":0.1},
    {"name":"current_weight_kg","label":"BB Saat Ini","type":"number","unit":"kg","required":true,"min":25,"max":280,"step":0.1},
    {"name":"height_cm","label":"Tinggi Badan","type":"number","unit":"cm","required":true,"min":120,"max":220,"step":0.1},
    {"name":"gest_age_wk","label":"Usia Kehamilan","type":"number","unit":"minggu","required":true,"min":1,"max":44,"step":1},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm","required":true,"min":12,"max":60,"step":0.1}
  ]',
  '[{"title":"IOM (2009) & Kemenkes RI","note":"Batas LiLA KEK <23.5 cm dan kurva kenaikan BB kehamilan."}]'
),
(
  'keb-bumil-busui', 'Kebutuhan Gizi Ibu Hamil & Menyusui', 'kebutuhan',
  'Hitung kebutuhan energi, makro, dan cairan bumil/busui sesuai tambahan AKG 2019.', 'heart', TRUE, 3,
  '[
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":15,"max":55,"step":1},
    {"name":"weight_kg","label":"BB Pra-hamil / Saat Ini","type":"number","unit":"kg","required":true,"min":30,"max":200,"step":0.1},
    {"name":"height_cm","label":"Tinggi Badan","type":"number","unit":"cm","required":true,"min":120,"max":210,"step":0.1},
    {"name":"activity_factor","label":"Faktor Aktivitas","type":"select","required":false,"default":1.375,"options":[{"label":"Sedenter (1.2)","value":1.2},{"label":"Ringan (1.375)","value":1.375},{"label":"Sedang (1.55)","value":1.55},{"label":"Berat (1.725)","value":1.725}]},
    {"name":"phase","label":"Fase","type":"select","required":true,"default":"hamil_t1","options":[{"label":"Hamil Trimester 1 (+180 kkal)","value":"hamil_t1"},{"label":"Hamil Trimester 2 (+300 kkal)","value":"hamil_t2"},{"label":"Hamil Trimester 3 (+300 kkal)","value":"hamil_t3"},{"label":"Menyusui 0–6 bln (+330 kkal)","value":"busui_0_6"},{"label":"Menyusui 7–12 bln (+400 kkal)","value":"busui_7_12"}]}
  ]',
  '[{"title":"AKG 2019 (Permenkes No. 28/2019)","note":"Tambahan energi, protein, dan cairan bumil/busui."}]'
),
(
  'skrining-pnrs', 'PNRS (Anak)', 'skrining',
  'Pediatric Nutritional Risk Score berdasarkan asupan, nyeri, dan patologi.', 'baby', TRUE, 11,
  '[
    {"name":"food_intake","label":"Asupan makan <50% kebutuhan?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"pain","label":"Adanya nyeri bermakna?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"pathology","label":"Tingkat keparahan patologi","type":"select","required":true,"default":"mild","options":[{"label":"Ringan (0)","value":"mild"},{"label":"Sedang (1)","value":"moderate"},{"label":"Berat (3)","value":"severe"}]}
  ]',
  '[{"title":"Sermet-Gaudelus I et al. (2000)","note":"Skor 0 rendah, 1–2 sedang, ≥3 risiko tinggi."}]'
),
(
  'skrining-scan', 'SCAN (Anak Onkologi)', 'skrining',
  'Screening Tool for Childhood Cancer untuk pasien onkologi pediatrik.', 'shield', TRUE, 12,
  '[
    {"name":"high_risk_cancer","label":"Jenis kanker berisiko tinggi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"intensive_tx","label":"Sedang terapi intensif?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"gi_symptoms","label":"Ada gejala GI (mual/muntah/diare)?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"poor_intake","label":"Asupan makan turun 1 minggu terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"weight_loss","label":"Penurunan BB 1 bulan terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"undernutrition_signs","label":"Tampak tanda fisik kurang gizi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]}
  ]',
  '[{"title":"Murphy AJ et al. (2016)","note":"Skor ≥3 perlu rujukan dietisien onkologi."}]'
),
(
  'skrining-nrs2002', 'NRS 2002 (Dewasa)', 'skrining',
  'ESPEN Nutritional Risk Screening 2002 termasuk penyesuaian usia ≥70 tahun.', 'clipboard-check', TRUE, 13,
  '[
    {"name":"nutrition_status","label":"Gangguan status gizi","type":"select","required":true,"default":"normal","options":[{"label":"Normal (0)","value":"normal"},{"label":"Ringan: turun >5%/3 bln atau asupan 50–75% (1)","value":"mild"},{"label":"Sedang: turun >5%/2 bln atau IMT 18.5–20.5 (2)","value":"moderate"},{"label":"Berat: turun >5%/1 bln atau IMT <18.5 (3)","value":"severe"}]},
    {"name":"disease_severity","label":"Tingkat keparahan penyakit","type":"select","required":true,"default":"normal","options":[{"label":"Normal (0)","value":"normal"},{"label":"Ringan: kronik stabil/fraktur pinggul (1)","value":"mild"},{"label":"Sedang: bedah mayor/stroke/pneumonia berat (2)","value":"moderate"},{"label":"Berat: cedera kepala/ICU APACHE >10 (3)","value":"severe"}]},
    {"name":"age_70_plus","label":"Usia ≥70 tahun?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (+1)","value":"yes"}]}
  ]',
  '[{"title":"Kondrup J et al. (2003)","note":"Skor ≥3 menandakan berisiko malnutrisi."}]'
),
(
  'skrining-mna', 'MNA Full (Lansia)', 'skrining',
  'Mini Nutritional Assessment lengkap (skor 0–30) untuk asesmen gizi lansia.', 'heart-pulse', TRUE, 14,
  '[
    {"name":"mna_sf_score","label":"Skor MNA-SF","type":"select","required":true,"default":"12_14","options":[{"label":"0–7 (Malnutrisi)","value":"0_7"},{"label":"8–11 (Risiko)","value":"8_11"},{"label":"12–14 (Normal)","value":"12_14"}]},
    {"name":"independent","label":"Tinggal mandiri?","type":"segmented","required":true,"default":"yes","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"meds_gt3","label":"Konsumsi >3 obat resep/hari?","type":"segmented","required":true,"default":"no","options":[{"label":"Ya (0)","value":"yes"},{"label":"Tidak (1)","value":"no"}]},
    {"name":"pressure_sore","label":"Ada luka tekan/ulkus kulit?","type":"segmented","required":true,"default":"no","options":[{"label":"Ya (0)","value":"yes"},{"label":"Tidak (1)","value":"no"}]},
    {"name":"full_meals","label":"Makan lengkap/hari","type":"segmented","required":true,"default":"3","options":[{"label":"1x (0)","value":"1"},{"label":"2x (1)","value":"2"},{"label":"3x (2)","value":"3"}]},
    {"name":"protein_intake","label":"Asupan protein harian","type":"segmented","required":true,"default":"high","options":[{"label":"Rendah (0)","value":"low"},{"label":"Sedang (1)","value":"mid"},{"label":"Tinggi (2)","value":"high"}]},
    {"name":"fruit_veg","label":"≥2 porsi buah/sayur per hari?","type":"segmented","required":true,"default":"yes","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"fluid","label":"Asupan cairan harian","type":"segmented","required":true,"default":"gt_5","options":[{"label":"<3 gelas (0)","value":"lt_3"},{"label":"3–5 gelas (1)","value":"3_5"},{"label":">5 gelas (2)","value":"gt_5"}]},
    {"name":"feeding_mode","label":"Cara makan","type":"segmented","required":true,"default":"self","options":[{"label":"Dibantu (0)","value":"assisted"},{"label":"Sendiri sulit (1)","value":"self_diff"},{"label":"Mandiri (2)","value":"self"}]},
    {"name":"self_nutrition","label":"Persepsi status gizi","type":"segmented","required":true,"default":"good","options":[{"label":"Kurang (0)","value":"malnourished"},{"label":"Tidak tahu (1)","value":"unsure"},{"label":"Baik (2)","value":"good"}]},
    {"name":"self_health","label":"Kesehatan dibanding sebaya","type":"segmented","required":true,"default":"better","options":[{"label":"Lebih buruk (0)","value":"worse"},{"label":"Sama (1)","value":"same"},{"label":"Lebih baik (2)","value":"better"}]}
  ]',
  '[{"title":"Guigoz Y et al. (1994)","note":"Skor ≥24 normal, 17–23 risiko, <17 malnutrisi."}]'
),
(
  'asesmen-sga', 'SGA (Dewasa)', 'skrining',
  'Subjective Global Assessment (rating A, B, C) berdasarkan riwayat & pemeriksaan fisik.', 'clipboard-list', TRUE, 15,
  '[
    {"name":"weight_change","label":"Perubahan BB","type":"segmented","required":true,"default":"A","options":[{"label":"A (Stabil)","value":"A"},{"label":"B (Sedang)","value":"B"},{"label":"C (Berat)","value":"C"}]},
    {"name":"diet_intake","label":"Asupan makan","type":"segmented","required":true,"default":"A","options":[{"label":"A (Normal)","value":"A"},{"label":"B (Kurang)","value":"B"},{"label":"C (Sangat kurang)","value":"C"}]},
    {"name":"gi_symptoms","label":"Gejala GI >2 minggu","type":"segmented","required":true,"default":"A","options":[{"label":"A (Tidak ada)","value":"A"},{"label":"B (Ringan/sedang)","value":"B"},{"label":"C (Berat)","value":"C"}]},
    {"name":"functional_cap","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"A","options":[{"label":"A (Normal)","value":"A"},{"label":"B (Menurun)","value":"B"},{"label":"C (Bedridden)","value":"C"}]},
    {"name":"physical_exam","label":"Pemeriksaan fisik","type":"segmented","required":true,"default":"A","options":[{"label":"A (Normal)","value":"A"},{"label":"B (Defisit ringan)","value":"B"},{"label":"C (Wasting berat)","value":"C"}]}
  ]',
  '[{"title":"Detsky AS et al. (1987)","note":"Asesmen global subjektif dewasa."}]'
),
(
  'asesmen-sga-7', 'SGA 7-Poin (Ginjal)', 'skrining',
  'Asesmen SGA 7-poin khusus pasien penyakit ginjal kronik (CKD/HD).', 'activity', TRUE, 16,
  '[
    {"name":"weight","label":"Riwayat BB","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"intake","label":"Asupan makan","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"gi","label":"Gejala GI","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"func","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"fat","label":"Cadangan lemak","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"muscle","label":"Massa otot","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]}
  ]',
  '[{"title":"CANUSA / Steiber AL et al. (2007)","note":"Skor 6–17 berat, 18–32 ringan-sedang, 33–42 baik."}]'
),
(
  'asesmen-mis', 'MIS (Ginjal/HD)', 'skrining',
  'Malnutrition-Inflammation Score (0–30) khusus pasien hemodialisis.', 'activity', TRUE, 17,
  '[
    {"name":"dry_weight","label":"Perubahan BB kering","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"diet","label":"Asupan makan","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"gi","label":"Gejala GI","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"functional","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"comorb","label":"Komorbiditas & lama HD","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"fat","label":"Cadangan lemak","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"muscle","label":"Wasting otot","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"bmi","label":"IMT","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"albumin","label":"Albumin serum","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"tibc","label":"TIBC","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]}
  ]',
  '[{"title":"Kalantar-Zadeh K et al. (2001)","note":"Skor 0–5 normal, 6–10 sedang, ≥11 risiko tinggi."}]'
),
(
  'skrining-pg-sga-sf', 'PG-SGA SF (Kanker)', 'skrining',
  'Patient-Generated SGA Short Form (Box 1–4) untuk pasien onkologi.', 'clipboard-check', TRUE, 18,
  '[
    {"name":"box1_weight","label":"Kotak 1: Penurunan BB","type":"select","required":true,"default":"0","options":[{"label":"0 poin","value":"0"},{"label":"1 poin","value":"1"},{"label":"2 poin","value":"2"},{"label":"3 poin","value":"3"},{"label":"4 poin","value":"4"}]},
    {"name":"box2_intake","label":"Kotak 2: Asupan makan","type":"select","required":true,"default":"0","options":[{"label":"0 poin","value":"0"},{"label":"1 poin","value":"1"},{"label":"2 poin","value":"2"},{"label":"3 poin","value":"3"},{"label":"4 poin","value":"4"}]},
    {"name":"box3_symptoms","label":"Kotak 3: Gejala nutrisi","type":"select","required":true,"default":"0","options":[{"label":"Tidak ada (0)","value":"0"},{"label":"Ringan (1)","value":"1"},{"label":"Sedang (2)","value":"2"},{"label":"Banyak (3)","value":"3"},{"label":"Berat (6)","value":"6"}]},
    {"name":"box4_activity","label":"Kotak 4: Aktivitas & fungsi","type":"select","required":true,"default":"0","options":[{"label":"Normal (0)","value":"0"},{"label":"Ringan (1)","value":"1"},{"label":"Sedang (2)","value":"2"},{"label":"Berat (3)","value":"3"}]}
  ]',
  '[{"title":"Ottery FD / Pt-Global","note":"Triase intervensi gizi pasien kanker."}]'
),
(
  'asesmen-pg-sga', 'PG-SGA Full (Kanker)', 'skrining',
  'Skor lengkap PG-SGA (pasien + worksheet klinis) dan rekomendasi triase.', 'clipboard-list', TRUE, 19,
  '[
    {"name":"sf_score","label":"Total Skor Box 1–4","type":"select","required":true,"default":"0_1","options":[{"label":"0–1 poin","value":"0_1"},{"label":"2–3 poin","value":"2_3"},{"label":"4–8 poin","value":"4_8"},{"label":"≥9 poin","value":"9_plus"}]},
    {"name":"disease","label":"Worksheet 2: Penyakit & usia","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"metabolic","label":"Worksheet 3: Stres metabolik","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"physical","label":"Worksheet 4: Pemeriksaan fisik","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]}
  ]',
  '[{"title":"Bauer J et al. (2002)","note":"Skor ≥9 menandakan kebutuhan kritis intervensi gizi."}]'
),
(
  'asesmen-glim', 'GLIM (Dewasa)', 'skrining',
  'Diagnosis malnutrisi dewasa berdasarkan kriteria fenotipik + etiologi GLIM 2019.', 'check-square', TRUE, 20,
  '[
    {"name":"pheno_weight","label":"Fenotipik: Penurunan BB","type":"segmented","required":true,"default":"none","options":[{"label":"Tidak","value":"none"},{"label":"Sedang","value":"moderate"},{"label":"Berat","value":"severe"}]},
    {"name":"pheno_bmi","label":"Fenotipik: IMT rendah","type":"segmented","required":true,"default":"none","options":[{"label":"Tidak","value":"none"},{"label":"Sedang","value":"moderate"},{"label":"Berat","value":"severe"}]},
    {"name":"pheno_muscle","label":"Fenotipik: Penurunan massa otot","type":"segmented","required":true,"default":"none","options":[{"label":"Tidak","value":"none"},{"label":"Sedang","value":"moderate"},{"label":"Berat","value":"severe"}]},
    {"name":"etio_intake","label":"Etiologi: Asupan makan turun / malabsorpsi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"etio_inflam","label":"Etiologi: Inflamasi / beban penyakit?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]}
  ]',
  '[{"title":"Cederholm T et al. (2019)","note":"Diagnosis malnutrisi wajib minimal 1 kriteria fenotipik + 1 etiologi."}]'
),
(
  'porsi-penukar-dbmp', 'Porsi Penukar (DBMP)', 'asupan',
  'Hitung total energi, protein, lemak, dan KH dari satuan penukar DBMP Kemenkes.', 'utensils', TRUE, 2,
  '[
    {"name":"kh","label":"Sumber Karbohidrat (175 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"hewani_rendah","label":"Hewani Rendah Lemak (50 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"hewani_sedang","label":"Hewani Sedang Lemak (75 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"hewani_tinggi","label":"Hewani Tinggi Lemak (150 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"nabati","label":"Protein Nabati (75 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"sayur_b","label":"Sayuran Gol. B (25 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"buah","label":"Buah & Gula (50 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"susu_rendah","label":"Susu Rendah Lemak (125 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"minyak","label":"Minyak / Lemak (50 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5}
  ]',
  '[{"title":"DBMP Kemenkes RI / AsDI","note":"Daftar Bahan Makanan Penukar standar Indonesia."}]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);

-- ====================================================================
-- SOURCE: 006_update_keb_cairan.sql
-- ====================================================================
-- 006_update_keb_cairan.sql
-- Samakan kolom Kebutuhan Cairan dengan nutritools.id

UPDATE calculators
SET
  short_desc = 'Dewasa ml/kg atau 1 ml/kkal; anak Holliday-Segar',
  form_schema_json = '[
    {"name":"group","label":"Kelompok","type":"segmented","required":true,"default":"dewasa","options":[{"label":"Dewasa","value":"dewasa"},{"label":"Anak (Holliday-Segar)","value":"anak"}]},
    {"name":"basis","label":"Dasar","type":"segmented","required":true,"default":"ml_per_kg","show_if":{"group":"dewasa"},"options":[{"label":"ml/kg BB","value":"ml_per_kg"},{"label":"1 ml/kkal","value":"ml_per_kcal"}]},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":1,"max":300,"step":0.1,"show_if":[{"group":"anak"},{"group":"dewasa","basis":"ml_per_kg"}]},
    {"name":"ml_per_kg","label":"Cairan","type":"number","unit":"ml/kg","required":false,"default":30,"min":10,"max":60,"step":1,"show_if":{"group":"dewasa","basis":"ml_per_kg"}},
    {"name":"energy_kcal","label":"Target energi","type":"number","unit":"kkal","required":true,"default":1800,"min":100,"max":6000,"step":50,"show_if":{"group":"dewasa","basis":"ml_per_kcal"}}
  ]',
  references_json = '[
    {"title":"Dewasa","note":"Standar 30–35 mL/kg BB atau 1 mL/kkal energi."},
    {"title":"Holliday MA & Segar WE (1957)","note":"Anak: 100 mL/kg (10 kg pertama), 50 mL/kg (10 kg kedua), 20 mL/kg sisanya."}
  ]'
WHERE slug = 'keb-cairan';

-- ====================================================================
-- SOURCE: 007_update_estimasi_bb.sql
-- ====================================================================
-- 007_update_estimasi_bb.sql
-- Samakan Estimasi Berat Badan persis dengan nutritools.id (termasuk Umur opsional)

UPDATE calculators
SET
  short_desc = 'Dari LILA, tinggi badan, atau tinggi lutut',
  form_schema_json = '[
    {"name":"method","label":"Rumus","type":"select","required":true,"default":"crandall","options":[
      {"label":"Crandall dkk. (2009)","value":"crandall"},
      {"label":"Cattermole dkk. (2017)","value":"cattermole"},
      {"label":"Mulyasari dan Purbowati (2018)","value":"mulyasari"},
      {"label":"Katherina dan Sudiarti (2020)","value":"katherina"}
    ]},
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","show_if":[{"method":"crandall"},{"method":"mulyasari"},{"method":"katherina"}],"options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"lila_cm","label":"Lingkar lengan atas","type":"number","unit":"cm","required":true,"min":10,"max":70,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":100,"max":240,"step":0.1,"show_if":{"method":"crandall"}},
    {"name":"knee_height_cm","label":"Tinggi lutut","type":"number","unit":"cm","required":true,"min":30,"max":80,"step":0.1,"show_if":{"method":"katherina"}},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun opsional","required":false,"min":1,"max":120,"step":1,"hint":"Untuk mengecek apakah umur pasien sesuai populasi penelitian rumus"}
  ]',
  references_json = '[
    {"title":"Crandall dkk. (2009)","note":"Pria: −93.2 + (3.29×LiLA) + (0.43×TB); Wanita: −64.6 + (2.15×LiLA) + (0.54×TB)."},
    {"title":"Cattermole dkk. (2017)","note":"BB = (4 × LiLA) − 50."},
    {"title":"Mulyasari dan Purbowati (2018)","note":"BB = (2.863×LiLA) − (4.019×JK) − 14.533 (JK: Pria=0, Wanita=1)."},
    {"title":"Katherina dan Sudiarti (2020)","note":"BB = (2.8×LiLA) + (1.2×TL) − (1.25×Z) − 75.1 (Z: Wanita=1, Pria=2)."}
  ]'
WHERE slug = 'estimasi-bb';

-- ====================================================================
-- SOURCE: 008_seed_fase7.sql
-- ====================================================================
-- 008_seed_fase7.sql
-- Seeder Fase 7: keb-balita, keb-anak-remaja (AKG 2019), resep-enteral-blender (total 40/44)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'keb-balita',
  'Kebutuhan Gizi Balita',
  'kebutuhan',
  'Kebutuhan energi, makro, dan cairan bayi & balita (AKG 2019)',
  'baby', TRUE, 2,
  '[
    {"name":"age_group","label":"Kelompok umur","type":"select","required":true,"default":"1_3_thn","options":[
      {"label":"0–5 bulan (ASI eksklusif)","value":"0_5_bln"},
      {"label":"6–11 bulan","value":"6_11_bln"},
      {"label":"1–3 tahun","value":"1_3_thn"},
      {"label":"4–6 tahun","value":"4_6_thn"}
    ]},
    {"name":"calc_mode","label":"Dasar perhitungan","type":"segmented","required":true,"default":"akg","options":[
      {"label":"AKG 2019 standar","value":"akg"},
      {"label":"Disesuaikan BB aktual","value":"by_weight"}
    ]},
    {"name":"weight_kg","label":"Berat badan aktual","type":"number","unit":"kg","required":true,"min":1,"max":50,"step":0.1,"show_if":{"calc_mode":"by_weight"},"hint":"Kebutuhan diskalakan proporsional terhadap BB standar AKG 2019."}
  ]',
  '[{"title":"AKG 2019 (Permenkes RI No. 28 Tahun 2019)","note":"Angka Kecukupan Gizi bayi dan balita Indonesia (0–6 tahun)."}]'
),
(
  'keb-anak-remaja',
  'Kebutuhan Gizi Anak & Remaja',
  'kebutuhan',
  'Kebutuhan energi, makro, dan cairan anak & remaja (AKG 2019)',
  'users', TRUE, 3,
  '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"age_group","label":"Kelompok umur","type":"select","required":true,"default":"10_12_thn","options":[
      {"label":"4–6 tahun","value":"4_6_thn"},
      {"label":"7–9 tahun","value":"7_9_thn"},
      {"label":"10–12 tahun","value":"10_12_thn"},
      {"label":"13–15 tahun","value":"13_15_thn"},
      {"label":"16–18 tahun","value":"16_18_thn"}
    ]},
    {"name":"calc_mode","label":"Dasar perhitungan","type":"segmented","required":true,"default":"akg","options":[
      {"label":"AKG 2019 standar","value":"akg"},
      {"label":"Disesuaikan BB aktual","value":"by_weight"}
    ]},
    {"name":"weight_kg","label":"Berat badan aktual","type":"number","unit":"kg","required":true,"min":10,"max":150,"step":0.1,"show_if":{"calc_mode":"by_weight"},"hint":"Kebutuhan diskalakan proporsional terhadap BB standar AKG 2019."}
  ]',
  '[{"title":"AKG 2019 (Permenkes RI No. 28 Tahun 2019)","note":"Angka Kecukupan Gizi anak dan remaja (dibedakan jenis kelamin mulai usia 10 tahun)."}]'
),
(
  'resep-enteral-blender',
  'Resep Formula Enteral (Blender)',
  'menu',
  'Susun resep bahan segar formula enteral blenderized otomatis',
  'blend', TRUE, 2,
  '[
    {"name":"profile","label":"Profil formula","type":"segmented","required":true,"default":"standar","options":[
      {"label":"Standar","value":"standar"},
      {"label":"Tinggi Protein","value":"tinggi_protein"},
      {"label":"Rendah Lemak","value":"rendah_lemak"}
    ]},
    {"name":"target_kcal","label":"Target energi total","type":"number","unit":"kkal","required":true,"default":1500,"min":300,"max":4000,"step":50},
    {"name":"total_volume_ml","label":"Total volume cairan","type":"number","unit":"mL","required":true,"default":1500,"min":200,"max":4000,"step":50},
    {"name":"feeds_per_day","label":"Frekuensi pemberian","type":"number","unit":"×/hari","required":false,"default":6,"min":1,"max":24,"step":1}
  ]',
  '[{"title":"Formulasi Makanan Cair Rumah Sakit","note":"Komposisi bahan segar blenderized enteral disesuaikan proporsional terhadap target kalori & volume."}]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);

-- ====================================================================
-- SOURCE: 009_seed_fase8.sql
-- ====================================================================
-- 009_seed_fase8.sql
-- Seeder Fase 8: sg-balita, sg-anak-remaja, usia-tinggi-bbi-anak (total 43/44)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'sg-balita',
  'Status Gizi Balita',
  'antropometri',
  'Z-Score WHO 2006 / Permenkes No. 2/2020 (0–60 bulan)',
  'baby', TRUE, 0,
  '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":0.5,"max":45,"step":0.01},
    {"name":"height_cm","label":"Panjang / tinggi badan","type":"number","unit":"cm","required":true,"min":35,"max":130,"step":0.1},
    {"name":"measure_pos","label":"Cara ukur","type":"segmented","required":false,"default":"auto","options":[{"label":"Sesuai umur","value":"auto"},{"label":"Telentang (PB)","value":"recumbent"},{"label":"Berdiri (TB)","value":"standing"}]},
    {"name":"head_circ_cm","label":"Lingkar kepala","type":"number","unit":"cm opsional","required":false,"min":20,"max":65,"step":0.1},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm opsional","required":false,"min":6,"max":30,"step":0.1},
    {"name":"gest_age_wk","label":"Usia kehamilan lahir","type":"number","unit":"minggu opsional","required":false,"min":22,"max":42,"step":1,"hint":"Diisi jika lahir prematur (<37 minggu) untuk koreksi usia otomatis."}
  ]',
  '[
    {"title":"WHO Child Growth Standards (2006)","note":"Tabel resmi LMS untuk usia 0–1856 hari (koreksi SD ekstrem |Z|>3)."},
    {"title":"Permenkes RI No. 2 Tahun 2020","note":"Ambang batas BB/U, PB/U atau TB/U, BB/PB atau BB/TB, dan IMT/U."}
  ]'
),
(
  'sg-anak-remaja',
  'Status Gizi Anak & Remaja',
  'antropometri',
  'Z-Score WHO 2007 / Permenkes No. 2/2020 (5–19 tahun)',
  'users', TRUE, 0,
  '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":8,"max":250,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":80,"max":220,"step":0.1}
  ]',
  '[
    {"title":"WHO Growth Reference 2007","note":"Tabel resmi LMS untuk usia 60–228 bulan (BB/U tersedia hingga 10 tahun)."},
    {"title":"Permenkes RI No. 2 Tahun 2020","note":"Ambang batas IMT/U dan TB/U anak & remaja."}
  ]'
),
(
  'usia-tinggi-bbi-anak',
  'Usia Tinggi & BB Ideal Anak',
  'antropometri',
  'Hitung Height-Age, BBI anak (median WHO), dan % BBI (Waterlow)',
  'bar-chart', TRUE, 9,
  '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"age_months","label":"Umur anak","type":"number","unit":"bulan","required":true,"min":0,"max":228,"step":1},
    {"name":"weight_kg","label":"Berat badan aktual","type":"number","unit":"kg","required":true,"min":1,"max":150,"step":0.1},
    {"name":"height_cm","label":"Tinggi / panjang badan","type":"number","unit":"cm","required":true,"min":45,"max":200,"step":0.1}
  ]',
  '[
    {"title":"WHO 2006 & 2007","note":"Median tinggi & berat badan untuk menentukan Height-Age dan BBI anak."},
    {"title":"Kriteria Waterlow","note":"Klasifikasi status gizi berdasarkan persentase BB aktual terhadap BBI."}
  ]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);

-- ====================================================================
-- SOURCE: 010_seed_fase9_final.sql
-- ====================================================================
-- 010_seed_fase9_final.sql
-- Seeder Fase 9: nilai-gizi-bahan (GENAP 44/44 KALKULATOR!)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'nilai-gizi-bahan',
  'Nilai Gizi Bahan Makanan',
  'asupan',
  'Cari & hitung nilai gizi bahan makanan Indonesia (TKPI Kemenkes)',
  'apple', TRUE, 3,
  '[
    {"name":"food_query","label":"Nama atau kode bahan makanan","type":"text","required":true,"placeholder":"Contoh: beras, telur ayam, tempe, atau AR001","hint":"Pencarian dari database TKPI Indonesia (embedded)."},
    {"name":"weight_g","label":"Berat bahan","type":"number","unit":"gram","required":true,"default":100,"min":1,"max":10000,"step":1},
    {"name":"bdd_pct","label":"BDD kustom","type":"number","unit":"% opsional","required":false,"min":1,"max":100,"step":1,"hint":"Kosongkan untuk memakai nilai BDD standar TKPI."}
  ]',
  '[{"title":"TKPI Kemenkes RI","note":"Tabel Komposisi Pangan Indonesia (energi, makro, serat, mineral, dan vitamin per 100 g BDD)."}]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);

-- ====================================================================
-- SOURCE: 011_update_keb_balita.sql
-- ====================================================================
-- 011_update_keb_balita.sql
-- Samakan 10 metode & field dinamis (show_if) Kebutuhan Gizi Balita persis dengan nutritools.id

UPDATE calculators
SET
  short_desc = '0–59 bulan: EER, RDA usia tinggi, WHO, Schofield, anak obesitas (≥ 3 tahun), gizi buruk, prematur',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":0.5,"max":45,"step":0.1},
    {"name":"height_cm","label":"Panjang/tinggi badan","type":"number","unit":"cm","required":true,"min":35,"max":130,"step":0.1},
    {"name":"method","label":"Metode","type":"select","required":true,"default":"eer","options":[
      {"label":"EER (PERSAGI & ASDI 2025)","value":"eer"},
      {"label":"RDA usia tinggi","value":"rda_ha"},
      {"label":"WHO (sakit akut)","value":"who_akut"},
      {"label":"Schofield (sakit akut)","value":"schofield"},
      {"label":"Anak obesitas (TEE)","value":"obesitas_tee"},
      {"label":"Kondisi kronis (kkal/cm)","value":"kronis_cm"},
      {"label":"Gizi buruk","value":"gizi_buruk"},
      {"label":"Bayi prematur","value":"prematur"},
      {"label":"Kalorimetri indirek","value":"kalorimetri"},
      {"label":"kkal/kg berat badan","value":"per_kg"}
    ]},

    {"name":"gagal_tumbuh","label":"Gagal tumbuh: pakai usia tinggi & BB ideal","type":"segmented","required":false,"default":"no","show_if":{"method":"eer"},"options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},
    {"name":"disease_factor","label":"Faktor penyakit","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. fibrosis kistik 1.3–1.5","show_if":{"method":"eer"}},
    {"name":"rda_kcal_per_kg","label":"kkal/kg BB ideal","type":"number","unit":"kosongkan = sesuai usia tinggi opsional","required":false,"min":20,"max":160,"step":1,"show_if":{"method":"rda_ha"}},

    {"name":"activity_factor","label":"Faktor aktivitas","type":"segmented","required":false,"default":1.0,"show_if":[{"method":"who_akut"},{"method":"schofield"}],"info":"1,0: tirah baring total | 1,1: tirah baring tetapi bisa bergerak di tempat tidur | 1,2: bisa berjalan (rawat inap) | 1,3: aktivitas normal","options":[
      {"label":"1,0","value":1.0},
      {"label":"1,1","value":1.1},
      {"label":"1,2","value":1.2},
      {"label":"1,3","value":1.3}
    ]},
    {"name":"stress_factor","label":"Faktor stres","type":"select","required":false,"default":1.0,"show_if":[{"method":"who_akut"},{"method":"schofield"},{"method":"kalorimetri"}],"options":[
      {"label":"Tanpa stres 1,0","value":1.0},
      {"label":"Starvasi 0,7–0,85 (0,8)","value":0.8},
      {"label":"Operasi 1,05–1,5 (1,2)","value":1.2},
      {"label":"Sepsis 1,2–1,6 (1,4)","value":1.4},
      {"label":"Cedera kepala tertutup 1,3","value":1.3},
      {"label":"Trauma 1,1–1,8 (1,5)","value":1.5},
      {"label":"Gagal tumbuh 1,5–2,0 (1,75)","value":1.75},
      {"label":"Luka bakar 1,5–2,5 (2,0)","value":2.0}
    ]},

    {"name":"pa_level","label":"Aktivitas fisik (koefisien PA IOM 2005)","type":"segmented","required":false,"default":"sedentary","show_if":{"method":"obesitas_tee"},"options":[
      {"label":"Sangat ringan 1,00","value":"sedentary"},
      {"label":"Ringan 1,12","value":"low"},
      {"label":"Aktif 1,24","value":"active"},
      {"label":"Sangat aktif 1,45","value":"very_active"}
    ]},
    {"name":"energy_deficit","label":"Defisit energi","type":"number","unit":"kkal opsional","required":false,"default":0,"min":0,"max":1000,"step":50,"show_if":{"method":"obesitas_tee"}},

    {"name":"kcal_per_cm","label":"Kondisi","type":"select","required":false,"default":16.1,"show_if":{"method":"kronis_cm"},"options":[
      {"label":"Down syndrome, laki-laki 5–11 th · 16,1 kkal/cm","value":16.1},
      {"label":"Down syndrome, perempuan 5–11 th · 14,3 kkal/cm","value":14.3},
      {"label":"Spina bifida > 8 th, menjaga BB (9–11) · 10 kkal/cm","value":10},
      {"label":"Spina bifida > 8 th, mencegah kenaikan BB · 7 kkal/cm","value":7},
      {"label":"Prader-Willi, menjaga pertumbuhan (10–11) · 10,5 kkal/cm","value":10.5},
      {"label":"Prader-Willi, penurunan BB lambat · 8,5 kkal/cm","value":8.5},
      {"label":"Cerebral palsy ambulatori 5–12 th · 13,9 kkal/cm","value":13.9},
      {"label":"Cerebral palsy non-ambulatori 5–12 th · 11,1 kkal/cm","value":11.1},
      {"label":"Cerebral palsy, aktivitas terbatas · 10 kkal/cm","value":10},
      {"label":"Cerebral palsy, aktivitas rendah–sedang · 15 kkal/cm","value":15}
    ]},

    {"name":"gb_phase","label":"Fase","type":"segmented","required":false,"default":"stabilisasi","show_if":{"method":"gizi_buruk"},"options":[
      {"label":"Stabilisasi","value":"stabilisasi"},
      {"label":"Transisi","value":"transisi"},
      {"label":"Rehabilitasi","value":"rehabilitasi"}
    ]},
    {"name":"gb_kcal_per_kg","label":"kkal/kg","type":"number","unit":"opsional","required":false,"min":50,"max":250,"step":5,"placeholder":"otomatis","show_if":{"method":"gizi_buruk"}},

    {"name":"prematur_route","label":"Nutrisi","type":"segmented","required":false,"default":"enteral","show_if":{"method":"prematur"},"options":[
      {"label":"Parenteral","value":"parenteral"},
      {"label":"Enteral","value":"enteral"}
    ]},
    {"name":"prematur_kcal_per_kg","label":"kkal/kg","type":"number","required":false,"min":60,"max":160,"step":5,"placeholder":"110–135","show_if":{"method":"prematur"}},

    {"name":"ree_kcal","label":"Hasil kalorimetri indirek","type":"number","unit":"kkal/hari","required":true,"min":100,"max":4000,"step":10,"show_if":{"method":"kalorimetri"}},
    {"name":"ic_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"1,0","show_if":{"method":"kalorimetri"}},

    {"name":"kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg","required":true,"min":30,"max":250,"step":5,"show_if":{"method":"per_kg"}},
    {"name":"per_kg_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"mis. 1,2","show_if":{"method":"per_kg"}},
    {"name":"per_kg_sf","label":"Faktor stres","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. 1,3","show_if":{"method":"per_kg"}},

    {"name":"protein_mode","label":"Protein","type":"segmented","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"% energi","value":"pct"},
      {"label":"g/kg BB","value":"g_per_kg"}
    ]},
    {"name":"protein_value","label":"Nilai protein","type":"number","required":false,"min":0.4,"max":40,"step":0.1,"show_if":[{"protein_mode":"pct"},{"protein_mode":"g_per_kg"}]},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"% energi opsional","required":false,"min":15,"max":55,"step":1,"placeholder":"otomatis"},
    {"name":"fluid_mode","label":"Cairan","type":"segmented","required":false,"default":"none","options":[
      {"label":"Tidak dihitung","value":"none"},
      {"label":"Hitung","value":"calc"}
    ]}
  ]',
  references_json = '[
    {"title":"PERSAGI & ASDI (2025) / IOM DRI","note":"Estimated Energy Requirement (EER) dan TEE anak obesitas (≥3 tahun)."},
    {"title":"WHO/FAO/UNU (1985) & Schofield (1985)","note":"BMR balita untuk kondisi sakit akut."},
    {"title":"WHO Child Growth Standards 2006","note":"Usia tinggi (Height-Age) & BBI otomatis pada gagal tumbuh / RDA usia tinggi."},
    {"title":"Kemenkes RI / WHO","note":"Tata laksana gizi buruk fase stabilisasi, transisi, dan rehabilitasi."}
  ]'
WHERE slug = 'keb-balita';

-- ====================================================================
-- SOURCE: 012_update_pnrs.sql
-- ====================================================================
-- 012_update_pnrs.sql
-- Samakan PNRS persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'PNRS (Pediatric Nutritional Risk Score)',
  short_desc = 'Anak · anak rawat inap',
  form_schema_json = '[
    {"name":"pathology","label":"Derajat stres penyakit","type":"radio_cards","required":true,"default":"mild","info":"Grade 0: tidak ada stres metabolik. Grade 1 (ringan): infeksi, bedah minor, gastroenteritis. Grade 2 (berat): bedah mayor, sepsis, keganasan, penyakit kronik berat.","options":[
      {"label":"Tidak ada (0)","value":"mild"},
      {"label":"Ringan (grade 1: infeksi, bedah minor, gastroenteritis) (1)","value":"moderate"},
      {"label":"Berat (grade 2: bedah mayor, sepsis, keganasan, penyakit kronik berat) (3)","value":"severe"}
    ]},
    {"name":"food_intake","label":"Asupan makan < 50% kebutuhan?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"pain","label":"Nyeri?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]}
  ]',
  references_json = '[
    {"title":"Sermet-Gaudelus I et al. (2000)","note":"Pediatric Nutritional Risk Score (PNRS): skor 0 risiko rendah, 1–2 sedang, ≥3 tinggi."}
  ]'
WHERE slug = 'skrining-pnrs';

-- ====================================================================
-- SOURCE: 013_skrining_radio_cards.sql
-- ====================================================================
-- 013_skrining_radio_cards.sql
-- Ubah semua pilihan di kategori Skrining & Asesmen (kecuali NRI numerik)
-- agar memakai tampilan kartu vertikal radio_cards persis seperti nutritools.id

UPDATE calculators
SET form_schema_json = CAST(
  REPLACE(
    REPLACE(CAST(form_schema_json AS CHAR), '"type":"segmented"', '"type":"radio_cards"'),
    '"type":"select"', '"type":"radio_cards"'
  ) AS JSON
)
WHERE category = 'skrining' AND slug <> 'skrining-nri';

-- ====================================================================
-- SOURCE: 014_update_sg_anak_remaja.sql
-- ====================================================================
-- 014_update_sg_anak_remaja.sql
-- Samakan kolom Status Gizi Anak & Remaja dengan screenshot nutritools.id

UPDATE calculators
SET
  short_desc = '5–18 tahun: IMT/U, TB/U, BB/U (≤ 10 tahun), grafik; opsi CDC 2000',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":8,"max":250,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":80,"max":220,"step":0.1},
    {"name":"reference","label":"Rujukan","type":"segmented","required":false,"default":"who","options":[
      {"label":"WHO (Permenkes)","value":"who"},
      {"label":"WHO + CDC 2000","value":"who_cdc"},
      {"label":"CDC 2000","value":"cdc"}
    ]}
  ]',
  references_json = '[
    {"title":"WHO Growth Reference 2007","note":"Tabel resmi LMS untuk usia 60–228 bulan (BB/U tersedia hingga 10 tahun)."},
    {"title":"Permenkes RI No. 2 Tahun 2020","note":"Ambang batas IMT/U dan TB/U anak & remaja."}
  ]'
WHERE slug = 'sg-anak-remaja';

-- ====================================================================
-- SOURCE: 015_update_lila_lemak.sql
-- ====================================================================
-- 015_update_lila_lemak.sql
-- Samakan LILA & Persen Lemak Tubuh persis dengan screenshot nutritools.id

UPDATE calculators
SET
  short_desc = 'Risiko KEK, perkiraan IMT dari LiLA, kategori % lemak',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":1,"max":120,"step":1},
    {"name":"lila_cm","label":"Lingkar lengan atas","type":"number","unit":"cm opsional","required":false,"min":10,"max":70,"step":0.1},
    {"name":"body_fat_pct","label":"Persen lemak tubuh","type":"number","unit":"% opsional","required":false,"min":2,"max":70,"step":0.1}
  ]',
  references_json = '[
    {"title":"Perkiraan IMT dari LiLA","note":"LiLA dewasa < 23,5 cm: perkiraan IMT < 20; > 32 cm: perkiraan IMT > 30."},
    {"title":"Risiko KEK","note":"Perempuan usia subur (15–49 tahun) atau ibu hamil dengan LiLA < 23,5 cm."},
    {"title":"% Lemak Perempuan","note":"< 18 di bawah normal · 18–<28 normal · 28–<33 berlebih · ≥ 33 obesitas."},
    {"title":"% Lemak Laki-laki","note":"< 10 di bawah normal · 10–<20 normal · 20–<25 berlebih · ≥ 25 obesitas."},
    {"title":"Sumber","note":"Kementerian Kesehatan RI (batas LiLA KEK < 23,5 cm); Gallagher D, dkk. Am J Clin Nutr 2000;72(3):694–701."}
  ]'
WHERE slug = 'lila-persen-lemak';

-- ====================================================================
-- SOURCE: 016_update_perubahan_bb.sql
-- ====================================================================
-- 016_update_perubahan_bb.sql
-- Samakan Perubahan Berat Badan persis dengan screenshot nutritools.id

UPDATE calculators
SET
  short_desc = 'Selisih, persen perubahan, dan signifikansi penurunan',
  form_schema_json = '[
    {"name":"current_weight_kg","label":"Berat badan sekarang","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"initial_weight_kg","label":"Berat badan sebelumnya","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"duration_months","label":"Jarak waktu","type":"number","unit":"bulan","required":true,"min":0.1,"max":60,"step":0.05,"placeholder":"mis. 0,25 = 1 minggu"}
  ]',
  references_json = '[
    {"title":"Perubahan BB (%)","note":"(BB sekarang − BB sebelumnya) ÷ BB sebelumnya × 100"},
    {"title":"Penurunan signifikan bila mencapai","note":"≤ 1 minggu 2% · ≤ 1 bulan 5% · ≤ 3 bulan 7,5% · ≤ 6 bulan 10% · > 6 bulan 20%"},
    {"title":"Konversi","note":"1 bulan = 30 hari (1 minggu ≈ 0,25 bulan)"},
    {"title":"Sumber","note":"Blackburn GL, dkk. JPEN 1977;1(1):11–22 (batas penurunan berat badan bermakna)."}
  ]'
WHERE slug = 'perubahan-bb';

-- ====================================================================
-- SOURCE: 017_update_estimasi_tb.sql
-- ====================================================================
-- 017_update_estimasi_tb.sql
-- Samakan 13 rumus & pengelompokan optgroup Estimasi Tinggi Badan dengan nutritools.id

UPDATE calculators
SET
  short_desc = 'Dari tinggi lutut, panjang ulna, rentang lengan, tibia, atau fibula',
  form_schema_json = '[
    {"name":"method","label":"Rumus","type":"select","required":true,"default":"chumlea","options":[
      {"group":"Tinggi lutut","label":"Chumlea dkk. (1985)","value":"chumlea"},
      {"group":"Tinggi lutut","label":"Cheng dkk. (2001)","value":"cheng"},
      {"group":"Tinggi lutut","label":"Fatmah dkk. (2008)","value":"fatmah"},
      {"group":"Panjang ulna","label":"Tarnowski dkk. (2017)","value":"tarnowski"},
      {"group":"Panjang ulna","label":"Mulyasari dan Purbowati (2018)","value":"mulyasari_ulna"},
      {"group":"Panjang ulna","label":"Madden dkk. (2020)","value":"madden"},
      {"group":"Panjang ulna","label":"Ilayperuma dkk. (2010)","value":"ilayperuma"},
      {"group":"Panjang ulna","label":"MUST (Elia dkk., 2011)","value":"must_elia"},
      {"group":"Panjang ulna","label":"Pureepatpong dkk. (2012)","value":"pureepatpong"},
      {"group":"Panjang ulna","label":"Thummar dkk. (2011)","value":"thummar"},
      {"group":"Rentang lengan","label":"Sarma dkk. (2020)","value":"sarma"},
      {"group":"Panjang tibia","label":"Banerjee dkk. (2015)","value":"banerjee"},
      {"group":"Panjang fibula","label":"Ahmad dkk. (2014)","value":"ahmad"}
    ]},
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","show_if":[{"method":"chumlea"},{"method":"cheng"},{"method":"fatmah"},{"method":"tarnowski"},{"method":"mulyasari_ulna"},{"method":"madden"},{"method":"ilayperuma"},{"method":"must_elia"},{"method":"pureepatpong"},{"method":"sarma"},{"method":"banerjee"}],"options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1,"show_if":[{"method":"chumlea"},{"method":"cheng"},{"method":"must_elia"}]},
    {"name":"knee_height_cm","label":"Tinggi lutut","type":"number","unit":"cm","required":true,"min":30,"max":80,"step":0.1,"show_if":[{"method":"chumlea"},{"method":"cheng"},{"method":"fatmah"}]},
    {"name":"ulna_cm","label":"Panjang ulna","type":"number","unit":"cm","required":true,"min":15,"max":45,"step":0.1,"show_if":[{"method":"tarnowski"},{"method":"mulyasari_ulna"},{"method":"madden"},{"method":"ilayperuma"},{"method":"must_elia"},{"method":"pureepatpong"},{"method":"thummar"}]},
    {"name":"armspan_cm","label":"Rentang lengan","type":"number","unit":"cm","required":true,"min":100,"max":230,"step":0.1,"show_if":{"method":"sarma"}},
    {"name":"tibia_cm","label":"Panjang tibia","type":"number","unit":"cm","required":true,"min":20,"max":60,"step":0.1,"show_if":{"method":"banerjee"}},
    {"name":"fibula_cm","label":"Panjang fibula","type":"number","unit":"cm","required":true,"min":20,"max":60,"step":0.1,"show_if":{"method":"ahmad"}}
  ]',
  references_json = '[
    {"title":"Tinggi lutut","note":"Chumlea dkk. (1985), Cheng dkk. (2001), Fatmah dkk. (2008)."},
    {"title":"Panjang ulna","note":"Tarnowski (2017), Mulyasari & Purbowati (2018), Madden (2020), Ilayperuma (2010), MUST Elia (2011), Pureepatpong (2012), Thummar (2011)."},
    {"title":"Rentang lengan, Tibia, Fibula","note":"Sarma dkk. (2020), Banerjee dkk. (2015), Ahmad dkk. (2014)."}
  ]'
WHERE slug = 'estimasi-tb';

-- ====================================================================
-- SOURCE: 018_update_usia_tinggi_bbi.sql
-- ====================================================================
-- 018_update_usia_tinggi_bbi.sql
-- Samakan Usia Tinggi & BB Ideal Anak persis dengan screenshot nutritools.id

UPDATE calculators
SET
  short_desc = 'Height age dan berat badan ideal menurut tinggi badan',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"height_cm","label":"Panjang/tinggi badan","type":"number","unit":"cm","required":true,"min":45,"max":200,"step":0.1}
  ]',
  references_json = '[
    {"title":"Usia tinggi","note":"Usia saat median PB/TB menurut umur (WHO) sama dengan PB/TB anak (WHO 2006 per hari, lalu WHO 2007 per bulan; maksimal 228 bulan)."},
    {"title":"BB ideal (aturan pertama yang cocok)","note":"Usia tinggi < 24 bulan dan PB 45–110 cm → median BB/PB; TB 65–120 cm → median BB/TB; selain itu → median IMT pada usia tinggi × (TB/100)²."},
    {"title":"Sumber","note":"WHO Child Growth Standards 2006; WHO Growth Reference 2007 (5–19 tahun); PERSAGI & ASDI (2025)."}
  ]'
WHERE slug = 'usia-tinggi-bbi-anak';

-- ====================================================================
-- SOURCE: 019_update_sg_ibu_hamil.sql
-- ====================================================================
-- 019_update_sg_ibu_hamil.sql
-- Samakan Status Gizi Ibu Hamil persis dengan screenshot nutritools.id

UPDATE calculators
SET
  short_desc = 'IMT sebelum hamil, rekomendasi dan kenaikan BB (IOM), risiko KEK',
  form_schema_json = '[
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":120,"max":220,"step":0.1},
    {"name":"pre_weight_kg","label":"BB sebelum hamil","type":"number","unit":"kg","required":true,"min":25,"max":250,"step":0.1},
    {"name":"current_weight_kg","label":"BB sekarang","type":"number","unit":"kg opsional","required":false,"min":25,"max":280,"step":0.1},
    {"name":"gest_age_wk","label":"Usia kehamilan","type":"number","unit":"minggu opsional","required":false,"min":1,"max":44,"step":1},
    {"name":"fetus_count","label":"Janin","type":"segmented","required":false,"default":"tunggal","options":[
      {"label":"Tunggal","value":"tunggal"},
      {"label":"Ganda","value":"ganda"}
    ]},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm opsional","required":false,"min":12,"max":60,"step":0.1}
  ]',
  references_json = '[
    {"title":"IMT sebelum hamil","note":"BB sebelum hamil ÷ [TB (m)]²; kategori: < 18,5 kurus · 18,5–24,9 normal · 25,0–29,9 gemuk · ≥ 30 obesitas."},
    {"title":"Kenaikan BB","note":"BB sekarang − BB sebelum hamil."},
    {"title":"Rekomendasi total (tunggal / ganda)","note":"Kurus 12,5–18 kg / −; normal 11,5–16 / 17–25 kg; gemuk 7–11,5 / 14–23 kg; obesitas 5–9 / 11–19 kg."},
    {"title":"Trimester & Risiko KEK","note":"≤ 13 minggu T1, 14–27 minggu T2, ≥ 28 minggu T3. Risiko KEK: LiLA < 23,5 cm."},
    {"title":"Sumber","note":"Institute of Medicine (IOM). Weight Gain During Pregnancy: Reexamining the Guidelines. 2009; Kementerian Kesehatan RI (batas LiLA KEK < 23,5 cm)."}
  ]'
WHERE slug = 'sg-ibu-hamil';

-- ====================================================================
-- SOURCE: 020_update_koreksi_amputasi.sql
-- ====================================================================
-- 020_update_koreksi_amputasi.sql
-- Samakan Koreksi Amputasi persis dengan screenshot nutritools.id

UPDATE calculators
SET
  short_desc = 'BB utuh estimasi, IMT terkoreksi, dan BBI disesuaikan',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"current_weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm opsional","required":false,"min":50,"max":260,"step":0.1},
    {"name":"right_side","label":"Sisi kanan","type":"checkbox_group","required":false,"default":[],"options":[
      {"label":"Tangan (0,7%)","value":"hand"},
      {"label":"Lengan bawah + tangan (2,3%)","value":"forearm"},
      {"label":"Seluruh lengan (5%)","value":"entire_arm"},
      {"label":"Kaki (1,5%)","value":"foot"},
      {"label":"Tungkai bawah + kaki (5,9%)","value":"below_knee"},
      {"label":"Seluruh tungkai (16%)","value":"entire_leg"}
    ]},
    {"name":"left_side","label":"Sisi kiri","type":"checkbox_group","required":false,"default":[],"options":[
      {"label":"Tangan (0,7%)","value":"hand"},
      {"label":"Lengan bawah + tangan (2,3%)","value":"forearm"},
      {"label":"Seluruh lengan (5%)","value":"entire_arm"},
      {"label":"Kaki (1,5%)","value":"foot"},
      {"label":"Tungkai bawah + kaki (5,9%)","value":"below_knee"},
      {"label":"Seluruh tungkai (16%)","value":"entire_leg"}
    ]}
  ]',
  references_json = '[
    {"title":"Persentase hilang (p)","note":"p = jumlah persen bagian tubuh yang hilang (per sisi dan per anggota gerak hanya bagian terbesar)."},
    {"title":"BB utuh & BBI disesuaikan","note":"BB utuh estimasi = BB ÷ (1 − p/100) (hanya untuk IMT); BBI disesuaikan = BBI × (1 − p/100)."},
    {"title":"Sumber","note":"Osterkamp LK. J Am Diet Assoc 1995;95(2):215–218; Lahner CR. S Afr J Clin Nutr 2019;32(2):28–31."}
  ]'
WHERE slug = 'koreksi-amputasi';

-- ====================================================================
-- SOURCE: 021_update_keb_dewasa.sql
-- ====================================================================
-- 021_update_keb_dewasa.sql
-- Samakan 10 metode & seluruh field kondisional Kebutuhan Gizi Dewasa persis dengan nutritools.id

UPDATE calculators
SET
  short_desc = 'Energi, protein, lemak, karbohidrat (Mifflin, Harris-Benedict, PERKENI, PNPK DM 2026, KDOQI, Penn State, dll.)',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":20,"max":400,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":100,"max":250,"step":0.1},
    {"name":"method","label":"Metode","type":"select","required":true,"default":"mifflin","options":[
      {"label":"Mifflin-St Jeor","value":"mifflin"},
      {"label":"Harris-Benedict","value":"harris_benedict"},
      {"label":"Katch-McArdle","value":"katch_mcardle"},
      {"label":"PERKENI (diabetes melitus)","value":"perkeni_dm"},
      {"label":"PNPK DM 2026 (diabetes melitus)","value":"pnpk_dm"},
      {"label":"KDOQI (penyakit ginjal kronik)","value":"kdoqi"},
      {"label":"Penn State (ventilator)","value":"penn_state"},
      {"label":"Ireton-Jones","value":"ireton_jones"},
      {"label":"Kalorimetri indirek","value":"kalorimetri"},
      {"label":"kkal/kg berat badan","value":"per_kg"}
    ]},
    {"name":"weight_mode","label":"Berat badan yang dipakai","type":"select","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"Aktual","value":"actual"},
      {"label":"Ideal (BBI)","value":"bbi"},
      {"label":"Adjusted","value":"adjusted"}
    ]},

    {"name":"body_fat_pct","label":"Persen lemak tubuh","type":"number","unit":"%","required":true,"min":2,"max":70,"step":0.1,"show_if":{"method":"katch_mcardle"}},

    {"name":"activity_factor","label":"Faktor aktivitas","type":"select","required":false,"default":1.2,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"katch_mcardle"}],"info":"Sedenter 1,2 · Ringan 1,375 · Moderat 1,55 · Sangat aktif 1,725 · Ekstra-aktif 1,9.","options":[
      {"label":"Sedenter 1,2","value":1.2},
      {"label":"Ringan 1,375","value":1.375},
      {"label":"Moderat 1,55","value":1.55},
      {"label":"Sangat aktif 1,725","value":1.725},
      {"label":"Ekstra-aktif 1,9","value":1.9}
    ]},
    {"name":"stress_factor","label":"Faktor stres","type":"select","required":false,"default":1.0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"katch_mcardle"},{"method":"pnpk_dm","pnpk_formula":"hb"},{"method":"kalorimetri"}],"info":"Tanpa stres 1,0 · Ringan 1,1 · Infeksi/pasca-bedah 1,2 · Sedang/bedah mayor 1,3 · Sepsis/trauma 1,4 · Luka bakar 1,5.","options":[
      {"label":"Tanpa stres 1,0","value":1.0},
      {"label":"Ringan 1,1","value":1.1},
      {"label":"Infeksi / pasca-bedah 1,2","value":1.2},
      {"label":"Sedang / bedah mayor 1,3","value":1.3},
      {"label":"Sepsis / trauma 1,4","value":1.4},
      {"label":"Luka bakar 1,5","value":1.5}
    ]},
    {"name":"target_kcal","label":"Target","type":"select","required":false,"default":0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"katch_mcardle"}],"options":[
      {"label":"Mempertahankan","value":0},
      {"label":"Surplus +300 kkal","value":300},
      {"label":"Surplus +500 kkal","value":500},
      {"label":"Defisit −300 kkal","value":-300},
      {"label":"Defisit −500 kkal","value":-500}
    ]},

    {"name":"perkeni_act_pct","label":"Aktivitas","type":"select","required":false,"default":0.10,"show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Istirahat +10%","value":0.10},
      {"label":"Ringan +20%","value":0.20},
      {"label":"Sedang +30%","value":0.30},
      {"label":"Berat +40%","value":0.40},
      {"label":"Sangat berat +50%","value":0.50}
    ]},
    {"name":"perkeni_stress_pct","label":"Stres metabolik","type":"select","required":false,"default":0,"show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Tidak ada","value":0},
      {"label":"+10%","value":0.10},
      {"label":"+20%","value":0.20},
      {"label":"+30%","value":0.30}
    ]},
    {"name":"perkeni_bb_corr","label":"Koreksi berat badan","type":"select","required":false,"default":"auto","show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Otomatis (% BBI)","value":"auto"},
      {"label":"Kurus +30%","value":"0.30"},
      {"label":"Kurus +25%","value":"0.25"},
      {"label":"Kurus +20%","value":"0.20"},
      {"label":"Normal","value":"0"},
      {"label":"Gemuk −20%","value":"-0.20"},
      {"label":"Gemuk −25%","value":"-0.25"},
      {"label":"Gemuk −30%","value":"-0.30"}
    ]},

    {"name":"pnpk_formula","label":"Rumus PNPK 2026","type":"segmented","required":false,"default":"hb","show_if":{"method":"pnpk_dm"},"options":[
      {"label":"Harris-Benedict × FA × FS","value":"hb"},
      {"label":"Rumus praktis kkal/kg","value":"praktis"}
    ]},
    {"name":"pnpk_act_hb","label":"Aktivitas","type":"segmented","required":false,"default":1.3,"show_if":{"method":"pnpk_dm","pnpk_formula":"hb"},"options":[
      {"label":"Ringan 1,3","value":1.3},
      {"label":"Sedang 1,5","value":1.5},
      {"label":"Berat 1,7","value":1.7}
    ]},
    {"name":"pnpk_act_praktis","label":"Aktivitas","type":"segmented","required":false,"default":25,"show_if":{"method":"pnpk_dm","pnpk_formula":"praktis"},"options":[
      {"label":"Ringan 25–30","value":25},
      {"label":"Sedang 30–35","value":30},
      {"label":"Berat 35–40","value":35}
    ]},
    {"name":"pnpk_kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg (kosongkan = batas bawah) opsional","required":false,"min":15,"max":50,"step":1,"show_if":{"method":"pnpk_dm","pnpk_formula":"praktis"}},
    {"name":"pnpk_weight_loss","label":"Program penurunan BB","type":"segmented","required":false,"default":0,"show_if":{"method":"pnpk_dm"},"options":[
      {"label":"Tidak","value":0},
      {"label":"−500 kkal","value":-500},
      {"label":"−750 kkal","value":-750}
    ]},

    {"name":"nephropathy","label":"Nefropati diabetik","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},
    {"name":"hemodialysis","label":"Hemodialisis","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},

    {"name":"kdoqi_kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg (25–35)","required":true,"default":30,"min":15,"max":50,"step":1,"show_if":{"method":"kdoqi"}},
    {"name":"kdoqi_dialysis","label":"Dialisis","type":"segmented","required":false,"default":"no","show_if":{"method":"kdoqi"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"kdoqi_dm","label":"Dengan diabetes melitus","type":"segmented","required":false,"default":"no","show_if":{"method":"kdoqi"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"kdoqi_egfr","label":"Kategori eGFR","type":"segmented","required":false,"default":"g3_g5","show_if":{"method":"kdoqi"},"options":[{"label":"G3–G5","value":"g3_g5"},{"label":"G1–G2","value":"g1_g2"}]},

    {"name":"ve_l_min","label":"Ventilasi semenit (Ve)","type":"number","unit":"L/menit","required":true,"min":1,"max":35,"step":0.1,"show_if":{"method":"penn_state"}},
    {"name":"tmax_c","label":"Suhu maksimal 24 jam","type":"number","unit":"°C","required":true,"min":32,"max":43,"step":0.1,"show_if":{"method":"penn_state"}},

    {"name":"ij_breathing","label":"Pernapasan","type":"segmented","required":false,"default":"spontan","show_if":{"method":"ireton_jones"},"options":[
      {"label":"Spontan","value":"spontan"},
      {"label":"Ventilator","value":"ventilator"}
    ]},
    {"name":"ij_trauma","label":"Trauma","type":"segmented","required":false,"default":"no","show_if":{"method":"ireton_jones","ij_breathing":"ventilator"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"ij_burn","label":"Luka bakar","type":"segmented","required":false,"default":"no","show_if":{"method":"ireton_jones","ij_breathing":"ventilator"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},

    {"name":"ree_kcal","label":"Hasil kalorimetri indirek","type":"number","unit":"kkal/hari","required":true,"min":400,"max":6000,"step":10,"show_if":{"method":"kalorimetri"}},
    {"name":"ic_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"1,0","show_if":{"method":"kalorimetri"}},

    {"name":"kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg","required":true,"min":10,"max":60,"step":1,"show_if":{"method":"per_kg"}},
    {"name":"per_kg_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"mis. 1,2","show_if":{"method":"per_kg"}},
    {"name":"per_kg_sf","label":"Faktor stres","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. 1,3","show_if":{"method":"per_kg"}},

    {"name":"protein_mode","label":"Protein","type":"segmented","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"% energi","value":"pct"},
      {"label":"g/kg BB","value":"g_per_kg"}
    ]},
    {"name":"protein_value","label":"Nilai protein","type":"number","required":false,"min":0.4,"max":40,"step":0.1,"show_if":[{"protein_mode":"pct"},{"protein_mode":"g_per_kg"}]},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"% energi opsional","required":false,"min":10,"max":50,"step":1,"placeholder":"25"},
    {"name":"fluid_mode","label":"Cairan","type":"segmented","required":false,"default":"none","options":[
      {"label":"Tidak dihitung","value":"none"},
      {"label":"ml/kg BB","value":"ml_per_kg"},
      {"label":"1 ml/kkal","value":"ml_per_kcal"}
    ]}
  ]',
  references_json = '[
    {"title":"Mifflin-St Jeor (1990) & Harris-Benedict (1919)","note":"Energi = basal × faktor aktivitas × faktor stres ± target."},
    {"title":"Katch-McArdle","note":"Massa bebas lemak = BB × (1 − % lemak); Basal = 370 + (21,6 × LBM)."},
    {"title":"PERKENI 2024","note":"Basal 30 (L) / 25 (P) kkal/kg BBI + % aktivitas + % stres − koreksi usia ± koreksi BB (min 1200 L / 1000 P)."},
    {"title":"PNPK DM 2026 (Kepmenkes HK.01.07/MENKES/302/2026)","note":"Harris-Benedict × FA × FS atau rumus praktis 25–40 kkal/kg BB."},
    {"title":"KDOQI 2020 (PGK)","note":"25–35 kkal/kg; protein dialisis 1,2 g/kg, G1–G2/DM 0,8 g/kg, G3–G5 non-DM 0,6 g/kg."},
    {"title":"Penn State & Ireton-Jones","note":"Persamaan energi ICU/ventilator & napas spontan."},
    {"title":"IOM DRI (2005)","note":"Distribusi makronutrien protein, lemak, dan karbohidrat."}
  ]'
WHERE slug = 'keb-dewasa';

-- ====================================================================
-- SOURCE: 022_update_keb_anak_remaja.sql
-- ====================================================================
-- 022_update_keb_anak_remaja.sql
-- Samakan 9 metode & seluruh field kondisional Kebutuhan Gizi Anak & Remaja dengan nutritools.id

UPDATE calculators
SET
  short_desc = '5–18 tahun: EER, RDA usia tinggi, WHO, Schofield, anak obesitas, kondisi kronis',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":8,"max":250,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":80,"max":220,"step":0.1},
    {"name":"method","label":"Metode","type":"select","required":true,"default":"eer","options":[
      {"label":"EER (PERSAGI & ASDI 2025)","value":"eer"},
      {"label":"RDA usia tinggi","value":"rda_ha"},
      {"label":"WHO (sakit akut)","value":"who_akut"},
      {"label":"Schofield (sakit akut)","value":"schofield"},
      {"label":"Anak obesitas (TEE)","value":"obesitas_tee"},
      {"label":"Kondisi kronis (kkal/cm)","value":"kronis_cm"},
      {"label":"Gizi buruk","value":"gizi_buruk"},
      {"label":"Kalorimetri indirek","value":"kalorimetri"},
      {"label":"kkal/kg berat badan","value":"per_kg"}
    ]},

    {"name":"gagal_tumbuh","label":"Gagal tumbuh: pakai usia tinggi & BB ideal","type":"segmented","required":false,"default":"no","show_if":{"method":"eer"},"options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},
    {"name":"disease_factor","label":"Faktor penyakit","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. fibrosis kistik 1.3–1.5","show_if":{"method":"eer"}},
    {"name":"rda_kcal_per_kg","label":"kkal/kg BB ideal","type":"number","unit":"kosongkan = sesuai usia tinggi opsional","required":false,"min":20,"max":150,"step":1,"show_if":{"method":"rda_ha"}},

    {"name":"activity_factor","label":"Faktor aktivitas","type":"segmented","required":false,"default":1.0,"show_if":[{"method":"who_akut"},{"method":"schofield"}],"info":"1,0: tirah baring total | 1,1: tirah baring tetapi bisa bergerak di tempat tidur | 1,2: bisa berjalan (rawat inap) | 1,3: aktivitas normal","options":[
      {"label":"1,0","value":1.0},
      {"label":"1,1","value":1.1},
      {"label":"1,2","value":1.2},
      {"label":"1,3","value":1.3}
    ]},
    {"name":"stress_factor","label":"Faktor stres","type":"select","required":false,"default":1.0,"show_if":[{"method":"who_akut"},{"method":"schofield"},{"method":"kalorimetri"}],"options":[
      {"label":"Tanpa stres 1,0","value":1.0},
      {"label":"Starvasi 0,7–0,85 (0,8)","value":0.8},
      {"label":"Operasi 1,05–1,5 (1,2)","value":1.2},
      {"label":"Sepsis 1,2–1,6 (1,4)","value":1.4},
      {"label":"Cedera kepala tertutup 1,3","value":1.3},
      {"label":"Trauma 1,1–1,8 (1,5)","value":1.5},
      {"label":"Gagal tumbuh 1,5–2,0 (1,75)","value":1.75},
      {"label":"Luka bakar 1,5–2,5 (2,0)","value":2.0}
    ]},

    {"name":"pa_level","label":"Aktivitas fisik (koefisien PA IOM 2005)","type":"segmented","required":false,"default":"sedentary","show_if":{"method":"obesitas_tee"},"options":[
      {"label":"Sangat ringan 1,00","value":"sedentary"},
      {"label":"Ringan 1,12","value":"low"},
      {"label":"Aktif 1,24","value":"active"},
      {"label":"Sangat aktif 1,45","value":"very_active"}
    ]},
    {"name":"energy_deficit","label":"Defisit energi","type":"number","unit":"kkal opsional","required":false,"default":0,"min":0,"max":1000,"step":50,"show_if":{"method":"obesitas_tee"}},

    {"name":"kcal_per_cm","label":"Kondisi","type":"select","required":false,"default":16.1,"show_if":{"method":"kronis_cm"},"options":[
      {"label":"Down syndrome, laki-laki 5–11 th · 16,1 kkal/cm","value":16.1},
      {"label":"Down syndrome, perempuan 5–11 th · 14,3 kkal/cm","value":14.3},
      {"label":"Spina bifida > 8 th, menjaga BB (9–11) · 10 kkal/cm","value":10},
      {"label":"Spina bifida > 8 th, mencegah kenaikan BB · 7 kkal/cm","value":7},
      {"label":"Prader-Willi, menjaga pertumbuhan (10–11) · 10,5 kkal/cm","value":10.5},
      {"label":"Prader-Willi, penurunan BB lambat · 8,5 kkal/cm","value":8.5},
      {"label":"Cerebral palsy ambulatori 5–12 th · 13,9 kkal/cm","value":13.9},
      {"label":"Cerebral palsy non-ambulatori 5–12 th · 11,1 kkal/cm","value":11.1},
      {"label":"Cerebral palsy, aktivitas terbatas · 10 kkal/cm","value":10},
      {"label":"Cerebral palsy, aktivitas rendah–sedang · 15 kkal/cm","value":15}
    ]},

    {"name":"gb_phase","label":"Fase","type":"segmented","required":false,"default":"stabilisasi","show_if":{"method":"gizi_buruk"},"options":[
      {"label":"Stabilisasi","value":"stabilisasi"},
      {"label":"Transisi","value":"transisi"},
      {"label":"Rehabilitasi","value":"rehabilitasi"}
    ]},
    {"name":"gb_kcal_per_kg","label":"kkal/kg","type":"number","unit":"opsional","required":false,"min":50,"max":250,"step":5,"placeholder":"otomatis","show_if":{"method":"gizi_buruk"}},

    {"name":"ree_kcal","label":"Hasil kalorimetri indirek","type":"number","unit":"kkal/hari","required":true,"min":200,"max":5000,"step":10,"show_if":{"method":"kalorimetri"}},
    {"name":"ic_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"1,0","show_if":{"method":"kalorimetri"}},

    {"name":"kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg","required":true,"min":15,"max":150,"step":1,"show_if":{"method":"per_kg"}},
    {"name":"per_kg_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"mis. 1,2","show_if":{"method":"per_kg"}},
    {"name":"per_kg_sf","label":"Faktor stres","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. 1,3","show_if":{"method":"per_kg"}},

    {"name":"protein_mode","label":"Protein","type":"segmented","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"% energi","value":"pct"},
      {"label":"g/kg BB","value":"g_per_kg"}
    ]},
    {"name":"protein_value","label":"Nilai protein","type":"number","required":false,"min":0.4,"max":40,"step":0.1,"show_if":[{"protein_mode":"pct"},{"protein_mode":"g_per_kg"}]},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"% energi opsional","required":false,"min":15,"max":50,"step":1,"placeholder":"otomatis"},
    {"name":"fluid_mode","label":"Cairan","type":"segmented","required":false,"default":"none","options":[
      {"label":"Tidak dihitung","value":"none"},
      {"label":"Hitung","value":"calc"}
    ]}
  ]',
  references_json = '[
    {"title":"PERSAGI & ASDI (2025) / IOM DRI","note":"Estimated Energy Requirement (EER) dan TEE anak obesitas."},
    {"title":"WHO/FAO/UNU (1985) & Schofield (1985)","note":"BMR anak & remaja untuk kondisi sakit akut."},
    {"title":"WHO Growth Reference 2007","note":"Usia tinggi (Height-Age) & BBI otomatis pada gagal tumbuh / RDA usia tinggi."}
  ]'
WHERE slug = 'keb-anak-remaja';

-- ====================================================================
-- SOURCE: 023_update_keb_bumil_busui.sql
-- ====================================================================
-- 023_update_keb_bumil_busui.sql
-- Samakan Kebutuhan Gizi Ibu Hamil & Menyusui (Status + 5 Metode) persis dengan nutritools.id

UPDATE calculators
SET
  short_desc = 'Kebutuhan dasar + tambahan AKG 2019 sesuai trimester atau masa menyusui',
  form_schema_json = '[
    {"name":"status","label":"Status","type":"segmented","required":true,"default":"hamil","options":[
      {"label":"Hamil","value":"hamil"},
      {"label":"Menyusui 0–6 bulan","value":"busui_0_6"},
      {"label":"Menyusui 7–12 bulan","value":"busui_7_12"}
    ]},
    {"name":"gest_age_wk","label":"Usia kehamilan","type":"number","unit":"minggu","required":true,"min":1,"max":44,"step":1,"show_if":{"status":"hamil"}},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":15,"max":55,"step":1},
    {"name":"weight_kg","label":"Berat badan sekarang","type":"number","unit":"kg","required":true,"min":25,"max":250,"step":0.1},
    {"name":"pre_weight_kg","label":"Berat badan sebelum hamil","type":"number","unit":"kg","required":true,"min":25,"max":250,"step":0.1,"show_if":{"status":"hamil"}},
    {"name":"pre_weight_kg_opt","label":"Berat badan sebelum hamil","type":"number","unit":"kg opsional","required":false,"min":25,"max":250,"step":0.1,"show_if":[{"status":"busui_0_6"},{"status":"busui_7_12"}]},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":120,"max":210,"step":0.1},

    {"name":"method","label":"Metode","type":"select","required":true,"default":"mifflin","options":[
      {"label":"Mifflin-St Jeor","value":"mifflin"},
      {"label":"Harris-Benedict","value":"harris_benedict"},
      {"label":"PERKENI (diabetes melitus)","value":"perkeni_dm"},
      {"label":"PNPK DM 2026 (diabetes melitus)","value":"pnpk_dm"},
      {"label":"kkal/kg berat badan","value":"per_kg"}
    ]},

    {"name":"activity_factor","label":"Faktor aktivitas","type":"select","required":false,"default":1.2,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"}],"info":"Sedenter 1,2 · Ringan 1,375 · Moderat 1,55 · Sangat aktif 1,725 · Ekstra-aktif 1,9.","options":[
      {"label":"Sedenter 1,2","value":1.2},
      {"label":"Ringan 1,375","value":1.375},
      {"label":"Moderat 1,55","value":1.55},
      {"label":"Sangat aktif 1,725","value":1.725},
      {"label":"Ekstra-aktif 1,9","value":1.9}
    ]},
    {"name":"stress_factor","label":"Faktor stres","type":"select","required":false,"default":1.0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"pnpk_dm","pnpk_formula":"hb"}],"info":"Tanpa stres 1,0 · Ringan 1,1 · Infeksi/pasca-bedah 1,2 · Sedang/bedah mayor 1,3 · Sepsis/trauma 1,4 · Luka bakar 1,5.","options":[
      {"label":"Tanpa stres 1,0","value":1.0},
      {"label":"Ringan 1,1","value":1.1},
      {"label":"Infeksi / pasca-bedah 1,2","value":1.2},
      {"label":"Sedang / bedah mayor 1,3","value":1.3},
      {"label":"Sepsis / trauma 1,4","value":1.4},
      {"label":"Luka bakar 1,5","value":1.5}
    ]},
    {"name":"target_kcal","label":"Target","type":"select","required":false,"default":0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"}],"options":[
      {"label":"Mempertahankan","value":0},
      {"label":"Surplus +300 kkal","value":300},
      {"label":"Surplus +500 kkal","value":500},
      {"label":"Defisit −300 kkal","value":-300},
      {"label":"Defisit −500 kkal","value":-500}
    ]},

    {"name":"perkeni_act_pct","label":"Aktivitas","type":"select","required":false,"default":0.10,"show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Istirahat +10%","value":0.10},
      {"label":"Ringan +20%","value":0.20},
      {"label":"Sedang +30%","value":0.30},
      {"label":"Berat +40%","value":0.40},
      {"label":"Sangat berat +50%","value":0.50}
    ]},
    {"name":"perkeni_stress_pct","label":"Stres metabolik","type":"select","required":false,"default":0,"show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Tidak ada","value":0},
      {"label":"+10%","value":0.10},
      {"label":"+20%","value":0.20},
      {"label":"+30%","value":0.30}
    ]},
    {"name":"perkeni_bb_corr","label":"Koreksi berat badan","type":"select","required":false,"default":"auto","show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Otomatis (% BBI)","value":"auto"},
      {"label":"Kurus +30%","value":"0.30"},
      {"label":"Kurus +25%","value":"0.25"},
      {"label":"Kurus +20%","value":"0.20"},
      {"label":"Normal","value":"0"},
      {"label":"Gemuk −20%","value":"-0.20"},
      {"label":"Gemuk −25%","value":"-0.25"},
      {"label":"Gemuk −30%","value":"-0.30"}
    ]},

    {"name":"pnpk_formula","label":"Rumus PNPK 2026","type":"segmented","required":false,"default":"hb","show_if":{"method":"pnpk_dm"},"options":[
      {"label":"Harris-Benedict × FA × FS","value":"hb"},
      {"label":"Rumus praktis kkal/kg","value":"praktis"}
    ]},
    {"name":"pnpk_act_hb","label":"Aktivitas","type":"segmented","required":false,"default":1.3,"show_if":{"method":"pnpk_dm","pnpk_formula":"hb"},"options":[
      {"label":"Ringan 1,3","value":1.3},
      {"label":"Sedang 1,5","value":1.5},
      {"label":"Berat 1,7","value":1.7}
    ]},
    {"name":"pnpk_act_praktis","label":"Aktivitas","type":"segmented","required":false,"default":25,"show_if":{"method":"pnpk_dm","pnpk_formula":"praktis"},"options":[
      {"label":"Ringan 25–30","value":25},
      {"label":"Sedang 30–35","value":30},
      {"label":"Berat 35–40","value":35}
    ]},
    {"name":"pnpk_kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg (kosongkan = batas bawah) opsional","required":false,"min":15,"max":50,"step":1,"show_if":{"method":"pnpk_dm","pnpk_formula":"praktis"}},
    {"name":"pnpk_weight_loss","label":"Program penurunan BB","type":"segmented","required":false,"default":0,"show_if":{"method":"pnpk_dm"},"options":[
      {"label":"Tidak","value":0},
      {"label":"−500 kkal","value":-500},
      {"label":"−750 kkal","value":-750}
    ]},

    {"name":"nephropathy","label":"Nefropati diabetik","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"hemodialysis","label":"Hemodialisis","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},

    {"name":"kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg","required":true,"min":10,"max":60,"step":1,"show_if":{"method":"per_kg"}},
    {"name":"per_kg_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"mis. 1,2","show_if":{"method":"per_kg"}},
    {"name":"per_kg_sf","label":"Faktor stres","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. 1,3","show_if":{"method":"per_kg"}},

    {"name":"protein_mode","label":"Protein","type":"segmented","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"% energi","value":"pct"},
      {"label":"g/kg BB","value":"g_per_kg"}
    ]},
    {"name":"protein_value","label":"Nilai protein","type":"number","required":false,"min":0.4,"max":40,"step":0.1,"show_if":[{"protein_mode":"pct"},{"protein_mode":"g_per_kg"}]},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"% energi opsional","required":false,"min":10,"max":50,"step":1,"placeholder":"25"}
  ]',
  references_json = '[
    {"title":"Hamil","note":"Berat badan dasar = BB sebelum hamil (otomatis)."},
    {"title":"Tambahan AKG 2019","note":"T1: +180 kkal, P +1 g, L +2,3 g, KH +25 g · T2: +300 kkal, P +10 g, L +2,3 g, KH +40 g · T3: +300 kkal, P +30 g, L +2,3 g, KH +40 g · Menyusui 0–6 bln: +330 kkal, P +20 g, L +2,2 g, KH +45 g · Menyusui 7–12 bln: +400 kkal, P +15 g, L +2,2 g, KH +55 g."},
    {"title":"Sumber","note":"Permenkes RI No. 28 Tahun 2019 tentang AKG; Mifflin MD dkk. (1990); PERKENI 2024."}
  ]'
WHERE slug = 'keb-bumil-busui';

-- ====================================================================
-- SOURCE: 024_update_stamp.sql
-- ====================================================================
-- 024_update_stamp.sql
-- Samakan STAMP & tampilan 3-kolom Daftar Diagnosis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'STAMP',
  short_desc = 'Skrining gizi anak 2–17 tahun',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":5,"max":200,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":60,"max":220,"step":0.1},
    {"name":"diagnosis","label":"Diagnosis: apakah ada implikasi gizi?","type":"radio_cards","required":true,"default":"none",
      "info_label":"Daftar diagnosis menurut implikasi gizi",
      "info_columns":[
        {"title":"Pasti ada implikasi gizi (3)","items":["gagal usus / diare intraktabel","luka bakar / trauma mayor","penyakit Crohn / IBD","fibrosis kistik","disfagia","penyakit hati","bedah mayor","alergi/intoleransi makanan multipel","onkologi dalam terapi aktif","penyakit/gagal ginjal","kelainan metabolik bawaan"]},
        {"title":"Kemungkinan ada (2)","items":["masalah perilaku makan","penyakit jantung","cerebral palsy","celah bibir dan langit-langit","penyakit seliak","diabetes","refluks gastroesofageal","bedah minor","gangguan neuromuskular","gangguan psikiatri","infeksi RSV / bronkiolitis","alergi/intoleransi makanan tunggal"]},
        {"title":"Tidak ada implikasi (0)","items":["bedah rawat sehari / pemeriksaan"]}
      ],
      "info_footer":"Sumber: tabel acuan diagnosis STAMP (McCarthy dkk.). Bila diagnosis tidak ada di daftar, tentukan dengan penilaian klinis.",
      "options":[
        {"label":"Tidak ada (0)","value":"none"},
        {"label":"Kemungkinan ada (2)","value":"possible"},
        {"label":"Pasti ada (3)","value":"definite"}
      ]
    },
    {"name":"intake","label":"Asupan makan","type":"radio_cards","required":true,"default":"normal","info":"Baik: pola dan jumlah makan tidak berubah. Menurun: makan berkurang dari biasanya akhir-akhir ini (mis. hanya setengah porsi). Tidak ada asupan: tidak makan sama sekali atau sedang dipuasakan.","options":[
      {"label":"Baik, tidak berubah (0)","value":"normal"},
      {"label":"Menurun (2)","value":"decreased"},
      {"label":"Tidak ada asupan (3)","value":"none"}
    ]}
  ]',
  references_json = '[
    {"title":"McCarthy H et al. (2012)","note":"STAMP: skor 0–1 risiko rendah, 2–3 risiko sedang, ≥4 risiko tinggi."},
    {"title":"Antropometri otomatis","note":"Skor antropometri (0 / 1 / 3) dihitung otomatis dari Z-Score TB/U dan IMT/U WHO."}
  ]'
WHERE slug = 'skrining-stamp';

-- ====================================================================
-- SOURCE: 025_update_pyms.sql
-- ====================================================================
-- 025_update_pyms.sql
-- Samakan PYMS persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'PYMS (Paediatric Yorkhill Malnutrition Score)',
  short_desc = 'Anak · 1–16 tahun',
  form_schema_json = '[
    {"name":"bmi","label":"IMT di bawah batas pada tabel PYMS sesuai umur?","type":"radio_cards","required":true,"default":"no","info":"Gunakan batas cut-off IMT < persentil ke-2 (sekitar Z-score < −2 SD) sesuai usia dan jenis kelamin anak.","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (2)","value":"yes"}
    ]},
    {"name":"weight_loss","label":"Berat badan turun baru-baru ini?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"intake","label":"Asupan berkurang setidaknya 1 minggu terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya, berkurang (1)","value":"reduced"},
      {"label":"Tidak ada / sangat sedikit (2)","value":"none"}
    ]},
    {"name":"acute_effect","label":"Asupan/gizi akan terpengaruh kondisi atau perawatan 1 minggu ke depan?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"mild"},
      {"label":"Ya, tidak ada / sangat sedikit asupan (2)","value":"none"}
    ]}
  ]',
  references_json = '[
    {"title":"Gerasimidis K et al. (2010)","note":"Paediatric Yorkhill Malnutrition Score (PYMS): skor 0 risiko rendah, 1 risiko sedang, ≥2 risiko tinggi."}
  ]'
WHERE slug = 'skrining-pyms';

-- ====================================================================
-- SOURCE: 026_update_strongkids.sql
-- ====================================================================
-- 026_update_strongkids.sql
-- Samakan STRONGkids persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'STRONGkids (Screening Tool for Risk on Nutritional Status and Growth)',
  short_desc = 'Anak · 1 bulan–18 tahun',
  form_schema_json = '[
    {"name":"clinical_status","label":"Penilaian klinis: status gizi buruk (lemak subkutan/massa otot berkurang, wajah cekung)?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"high_risk_disease","label":"Penyakit berisiko tinggi malnutrisi atau rencana operasi besar?","type":"radio_cards","required":true,"default":"no","info":"Termasuk: anoreksia nervosa, luka bakar, displasia bronkopulmoner (s/d 2 th), penyakit seliak, fibrosis kistik, dismaturitas/prematuritas, penyakit jantung, infeksi (AIDS), penyakit inflamasi usus, kanker, penyakit hati/ginjal kronik, pankreatitis, sindrom usus pendek, penyakit otot/metabolik, trauma, atau retardasi mental.","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (2)","value":"yes"}
    ]},
    {"name":"intake_loss","label":"Diare ≥5×/hari dan/atau muntah >3×/hari, asupan berkurang beberapa hari terakhir, intervensi gizi sebelumnya, atau tidak dapat makan cukup karena nyeri?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"weight_loss","label":"Berat badan turun atau tidak naik (bayi < 1 tahun) beberapa minggu/bulan terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]}
  ]',
  references_json = '[
    {"title":"Hulst JM et al. (2010)","note":"STRONGkids: skor 0 risiko rendah, 1–3 risiko sedang, 4–5 risiko tinggi."}
  ]'
WHERE slug = 'skrining-strongkids';

-- ====================================================================
-- SOURCE: 027_update_nrs2002.sql
-- ====================================================================
-- 027_update_nrs2002.sql
-- Samakan NRS 2002 persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'NRS 2002 (Nutritional Risk Screening 2002)',
  short_desc = 'Dewasa · dewasa',
  form_schema_json = '[
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
    {"name":"pre_bmi","label":"Skrining awal: IMT < 20,5?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"pre_wl","label":"Berat badan turun dalam 3 bulan terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"pre_intake","label":"Asupan berkurang dalam 1 minggu terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"pre_severe","label":"Sakit berat (mis. perawatan intensif)?","type":"radio_cards","required":true,"default":"no","info":"Sakit berat: pasien perawatan intensif (ICU), mis. dengan ventilator, sepsis berat, atau APACHE II > 10.","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"nutrition_status","label":"Skrining akhir: Gangguan status gizi","type":"radio_cards","required":false,"default":"normal","show_if":[{"pre_bmi":"yes"},{"pre_wl":"yes"},{"pre_intake":"yes"},{"pre_severe":"yes"}],"options":[
      {"label":"Normal (0)","value":"normal"},
      {"label":"Ringan: turun BB >5% dalam 3 bln atau asupan 50–75% (1)","value":"mild"},
      {"label":"Sedang: turun BB >5% dalam 2 bln atau IMT 18,5–20,5 + kondisi memburuk atau asupan 25–50% (2)","value":"moderate"},
      {"label":"Berat: turun BB >5% dalam 1 bln (>15%/3 bln) atau IMT <18,5 + kondisi memburuk atau asupan 0–25% (3)","value":"severe"}
    ]},
    {"name":"disease_severity","label":"Skrining akhir: Tingkat keparahan penyakit","type":"radio_cards","required":false,"default":"normal","show_if":[{"pre_bmi":"yes"},{"pre_wl":"yes"},{"pre_intake":"yes"},{"pre_severe":"yes"}],"options":[
      {"label":"Normal (0)","value":"normal"},
      {"label":"Ringan: fraktur pinggul, penyakit kronik dengan komplikasi akut (1)","value":"mild"},
      {"label":"Sedang: bedah mayor abdomen, stroke, pneumonia berat, keganasan hematologi (2)","value":"moderate"},
      {"label":"Berat: cedera kepala, transplantasi sumsum tulang, ICU APACHE II > 10 (3)","value":"severe"}
    ]}
  ]',
  references_json = '[
    {"title":"NRS 2002","note":"Skrining awal 4 pertanyaan; bila ada ''ya'': skor gangguan status gizi + keparahan penyakit (+1 bila umur ≥ 70 tahun); ≥ 3 berisiko malnutrisi."},
    {"title":"Sumber","note":"Kondrup J, dkk. Clin Nutr 2003;22(3):321–336."}
  ]'
WHERE slug = 'skrining-nrs2002';

-- ====================================================================
-- SOURCE: 028_update_mnasf.sql
-- ====================================================================
-- 028_update_mnasf.sql
-- Samakan MNA-SF persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'MNA-SF (Mini Nutritional Assessment Short Form)',
  short_desc = 'Lansia · lansia ≥ 65 tahun',
  form_schema_json = '[
    {"name":"food_intake","label":"A. Asupan menurun dalam 3 bulan terakhir (nafsu makan, pencernaan, mengunyah/menelan)?","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Sangat berkurang (0)","value":"severe"},
      {"label":"Agak berkurang (1)","value":"moderate"},
      {"label":"Tidak berkurang (2)","value":"none"}
    ]},
    {"name":"weight_loss","label":"B. Penurunan berat badan dalam 3 bulan terakhir","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"> 3 kg (0)","value":"gt_3"},
      {"label":"Tidak tahu (1)","value":"unk"},
      {"label":"1–3 kg (2)","value":"1_3"},
      {"label":"Tidak ada (3)","value":"none"}
    ]},
    {"name":"mobility","label":"C. Mobilitas","type":"radio_cards","required":true,"default":"outdoor","options":[
      {"label":"Di tempat tidur / kursi roda (0)","value":"bed_chair"},
      {"label":"Bisa bangun tetapi tidak keluar rumah (1)","value":"indoor"},
      {"label":"Bisa keluar rumah (2)","value":"outdoor"}
    ]},
    {"name":"stress_acute","label":"D. Stres psikologis atau penyakit akut dalam 3 bulan terakhir?","type":"radio_cards","required":true,"default":"no","info":"Stres psikologis: mis. kehilangan anggota keluarga, pindah tempat tinggal. Penyakit akut: mis. infeksi, rawat inap, operasi dalam 3 bulan terakhir.","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (2)","value":"no"}
    ]},
    {"name":"neuropsych","label":"E. Masalah neuropsikologis","type":"radio_cards","required":true,"default":"none","info":"Penilaian dari catatan medis, pengasuh, atau pemeriksaan (demensia/depresi).","options":[
      {"label":"Demensia/depresi berat (0)","value":"severe"},
      {"label":"Demensia ringan (1)","value":"mild"},
      {"label":"Tidak ada (2)","value":"none"}
    ]},
    {"name":"bmi","label":"F1. Indeks Massa Tubuh","type":"radio_cards","required":false,"default":"","options":[
      {"label":"< 19 (0)","value":"lt_19"},
      {"label":"19–< 21 (1)","value":"19_21"},
      {"label":"21–< 23 (2)","value":"21_23"},
      {"label":"≥ 23 (3)","value":"gte_23"}
    ]},
    {"name":"calf_circ","label":"F2. Lingkar betis (bila IMT tidak ada)","type":"radio_cards","required":false,"default":"","show_if":{"bmi":""},"options":[
      {"label":"< 31 cm (0)","value":"lt_31"},
      {"label":"≥ 31 cm (3)","value":"gte_31"}
    ]}
  ]',
  references_json = '[
    {"title":"MNA-SF","note":"Skor 12–14 normal · 8–11 berisiko malnutrisi · 0–7 malnutrisi."},
    {"title":"Sumber","note":"Kaiser MJ, dkk. J Nutr Health Aging 2009;13(9):782–788."}
  ]'
WHERE slug = 'skrining-mna-sf';

-- ====================================================================
-- SOURCE: 029_update_mna_full.sql
-- ====================================================================
-- 029_update_mna_full.sql
-- Samakan MNA Full (A-R, 18 item) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'MNA (Mini Nutritional Assessment)',
  short_desc = 'Lansia · lansia ≥ 65 tahun',
  form_schema_json = '[
    {"name":"a_food_intake","label":"A. Asupan menurun dalam 3 bulan terakhir (nafsu makan, pencernaan, mengunyah/menelan)?","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Sangat berkurang (0)","value":"severe"},
      {"label":"Agak berkurang (1)","value":"moderate"},
      {"label":"Tidak berkurang (2)","value":"none"}
    ]},
    {"name":"b_weight_loss","label":"B. Penurunan berat badan dalam 3 bulan terakhir","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"> 3 kg (0)","value":"gt_3"},
      {"label":"Tidak tahu (1)","value":"unk"},
      {"label":"1–3 kg (2)","value":"1_3"},
      {"label":"Tidak ada (3)","value":"none"}
    ]},
    {"name":"c_mobility","label":"C. Mobilitas","type":"radio_cards","required":true,"default":"outdoor","options":[
      {"label":"Di tempat tidur / kursi roda (0)","value":"bed_chair"},
      {"label":"Bisa bangun tetapi tidak keluar rumah (1)","value":"indoor"},
      {"label":"Bisa keluar rumah (2)","value":"outdoor"}
    ]},
    {"name":"d_stress_acute","label":"D. Stres psikologis atau penyakit akut dalam 3 bulan terakhir?","type":"radio_cards","required":true,"default":"no","info":"Stres psikologis: mis. kehilangan anggota keluarga, pindah tempat tinggal. Penyakit akut: mis. infeksi, rawat inap, operasi dalam 3 bulan terakhir.","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (2)","value":"no"}
    ]},
    {"name":"e_neuropsych","label":"E. Masalah neuropsikologis","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Demensia/depresi berat (0)","value":"severe"},
      {"label":"Demensia ringan (1)","value":"mild"},
      {"label":"Tidak ada (2)","value":"none"}
    ]},
    {"name":"f_bmi","label":"F1. Indeks Massa Tubuh","type":"radio_cards","required":true,"default":"gte_23","options":[
      {"label":"< 19 (0)","value":"lt_19"},
      {"label":"19–< 21 (1)","value":"19_21"},
      {"label":"21–< 23 (2)","value":"21_23"},
      {"label":"≥ 23 (3)","value":"gte_23"}
    ]},
    {"name":"g_independent","label":"G. Hidup mandiri (tidak di panti/rumah sakit)?","type":"radio_cards","required":true,"default":"yes","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"h_meds_gt3","label":"H. Minum lebih dari 3 macam obat per hari?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (1)","value":"no"}
    ]},
    {"name":"i_pressure","label":"I. Ada luka tekan / luka kulit?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (1)","value":"no"}
    ]},
    {"name":"j_full_meals","label":"J. Berapa kali makan lengkap per hari?","type":"radio_cards","required":true,"default":"3","info":"Makan lengkap = makan dengan lebih dari 2 jenis makanan (mis. makanan pokok + lauk + sayur), bukan sekadar kudapan.","options":[
      {"label":"1 kali (0)","value":"1"},
      {"label":"2 kali (1)","value":"2"},
      {"label":"3 kali (2)","value":"3"}
    ]},
    {"name":"k_protein","label":"K. Penanda asupan protein (centang yang sesuai)","type":"checkbox_group","required":false,"default":[],"options":[
      {"label":"Minimal 1 porsi susu/olahan susu per hari","value":"dairy"},
      {"label":"≥ 2 porsi kacang-kacangan atau telur per minggu","value":"legume_egg"},
      {"label":"Daging, ikan, atau unggas setiap hari","value":"meat"}
    ]},
    {"name":"l_fruit_veg","label":"L. Makan ≥ 2 porsi buah atau sayur per hari?","type":"radio_cards","required":true,"default":"yes","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"m_fluid","label":"M. Jumlah cairan per hari","type":"radio_cards","required":true,"default":"gt_5","info":"Termasuk air, jus, kopi, teh, susu (1 gelas ± 200–250 ml).","options":[
      {"label":"< 3 gelas (0)","value":"lt_3"},
      {"label":"3–5 gelas (0,5)","value":"3_5"},
      {"label":"> 5 gelas (1)","value":"gt_5"}
    ]},
    {"name":"n_feeding","label":"N. Cara makan","type":"radio_cards","required":true,"default":"self","options":[
      {"label":"Perlu dibantu (0)","value":"assisted"},
      {"label":"Sendiri dengan kesulitan (1)","value":"self_diff"},
      {"label":"Sendiri tanpa masalah (2)","value":"self"}
    ]},
    {"name":"o_self_nutr","label":"O. Pandangan pasien terhadap status gizinya","type":"radio_cards","required":true,"default":"good","options":[
      {"label":"Merasa kurang gizi (0)","value":"malnourished"},
      {"label":"Tidak yakin (1)","value":"unsure"},
      {"label":"Tidak ada masalah (2)","value":"good"}
    ]},
    {"name":"p_self_health","label":"P. Dibanding orang seusianya, kesehatannya","type":"radio_cards","required":true,"default":"better","options":[
      {"label":"Tidak sebaik (0)","value":"worse"},
      {"label":"Tidak tahu (0,5)","value":"unk"},
      {"label":"Sama baik (1)","value":"same"},
      {"label":"Lebih baik (2)","value":"better"}
    ]},
    {"name":"q_lila","label":"Q. Lingkar lengan atas","type":"radio_cards","required":true,"default":"gt_22","options":[
      {"label":"< 21 cm (0)","value":"lt_21"},
      {"label":"21–22 cm (0,5)","value":"21_22"},
      {"label":"> 22 cm (1)","value":"gt_22"}
    ]},
    {"name":"r_calf","label":"R. Lingkar betis","type":"radio_cards","required":true,"default":"gte_31","options":[
      {"label":"< 31 cm (0)","value":"lt_31"},
      {"label":"≥ 31 cm (1)","value":"gte_31"}
    ]}
  ]',
  references_json = '[
    {"title":"MNA","note":"Skor total 24–30 normal · 17–23,5 berisiko malnutrisi · < 17 malnutrisi."},
    {"title":"Sumber","note":"Guigoz Y, Vellas B. Mini Nutritional Assessment (MNA)."}
  ]'
WHERE slug = 'skrining-mna';

-- ====================================================================
-- SOURCE: 030_update_sga.sql
-- ====================================================================
-- 030_update_sga.sql
-- Samakan SGA (Subjective Global Assessment) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'SGA (Subjective Global Assessment)',
  short_desc = 'Dewasa · dewasa',
  form_schema_json = '[
    {"name":"weight_change","label":"Perubahan berat badan 6 bulan terakhir","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada / turun < 5%","value":"none"},
      {"label":"Turun 5–10%","value":"5_10"},
      {"label":"Turun > 10%","value":"gt_10"}
    ]},
    {"name":"diet_intake","label":"Perubahan asupan makan","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Padat kurang optimal","value":"suboptimal"},
      {"label":"Cair penuh / cair hipokalori","value":"liquid"},
      {"label":"Puasa / sangat sedikit","value":"fasting"}
    ]},
    {"name":"gi_symptoms","label":"Gejala saluran cerna > 2 minggu (mual, muntah, diare, anoreksia)","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Ada","value":"present"}
    ]},
    {"name":"functional_cap","label":"Kapasitas fungsional","type":"radio_cards","required":true,"default":"normal","options":[
      {"label":"Normal","value":"normal"},
      {"label":"Kurang optimal / rawat jalan","value":"suboptimal"},
      {"label":"Di tempat tidur","value":"bedridden"}
    ]},
    {"name":"disease_stress","label":"Penyakit dan kebutuhan metabolik","type":"radio_cards","required":true,"default":"none","info":"Stres metabolik akibat penyakit:\\n• Rendah: infeksi ringan, keganasan terkontrol, penyakit kronik stabil\\n• Sedang: pneumonia, penyakit radang usus aktif, bedah mayor\\n• Tinggi: sepsis, luka bakar luas, trauma multipel, kolitis berat, keganasan progresif","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Rendah","value":"low"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Tinggi","value":"high"}
    ]},
    {"name":"subcutaneous_fat","label":"Kehilangan lemak subkutan","type":"radio_cards","required":true,"default":"normal","info":"Periksa di bawah mata, trisep, dan iga bawah.","options":[
      {"label":"Normal","value":"normal"},
      {"label":"Ringan","value":"mild"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Berat","value":"severe"}
    ]},
    {"name":"muscle_mass","label":"Kehilangan massa otot","type":"radio_cards","required":true,"default":"normal","info":"Periksa pelipis, klavikula, bahu, interoseus tangan, skapula, paha, dan betis.","options":[
      {"label":"Normal","value":"normal"},
      {"label":"Ringan","value":"mild"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Berat","value":"severe"}
    ]},
    {"name":"edema_ascites","label":"Edema / asites","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Ringan","value":"mild"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Berat","value":"severe"}
    ]},
    {"name":"final_rating","label":"Penilaian akhir SGA","type":"radio_cards","required":true,"default":"A","options":[
      {"label":"A: gizi baik","value":"A"},
      {"label":"B: malnutrisi sedang / dicurigai","value":"B"},
      {"label":"C: malnutrisi berat","value":"C"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Penilaian subjektif global: A gizi baik · B malnutrisi sedang · C malnutrisi berat"},{"title":"Sumber","note":"Detsky AS, dkk. JPEN 1987;11(1):8–13"}]'
WHERE slug = 'asesmen-sga';

-- ====================================================================
-- SOURCE: 031_update_sga7.sql
-- ====================================================================
-- 031_update_sga7.sql
-- Samakan SGA 7-poin persis dengan nutritools.id

UPDATE calculators
SET
  name = 'SGA 7-poin (Subjective Global Assessment 7-poin)',
  short_desc = 'Ginjal · dewasa PGK, terutama hemodialisis / CAPD',
  form_schema_json = '[
    {"name":"weight_change","label":"Perubahan berat badan (6 bulan & 2 minggu terakhir)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"diet_intake","label":"Asupan makan","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"gi_symptoms","label":"Gejala saluran cerna (mual, muntah, diare, anoreksia)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"functional_cap","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"disease_comorbid","label":"Penyakit & kebutuhan metabolik (komorbid)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"subcutaneous_fat","label":"Kehilangan lemak subkutan","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"muscle_mass","label":"Kehilangan massa otot","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"final_rating","label":"Nilai akhir SGA 7-poin (penilaian ahli gizi)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1","value":"1"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Nilai akhir 1–7: 6–7 gizi baik · 3–5 malnutrisi ringan–sedang · 1–2 malnutrisi berat"},{"title":"Sumber","note":"Steiber AL, dkk. J Ren Nutr 2004;14(4):191–200; KDOQI Clinical Practice Guideline for Nutrition in CKD: 2020 Update. Am J Kidney Dis 2020;76(3 Suppl 1):S1–S107"}]'
WHERE slug = 'asesmen-sga-7';

-- ====================================================================
-- SOURCE: 032_update_mis.sql
-- ====================================================================
-- 032_update_mis.sql
-- Samakan MIS (Malnutrition Inflammation Score) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'MIS (Malnutrition Inflammation Score)',
  short_desc = 'Ginjal · dewasa hemodialisis',
  form_schema_json = '[
    {"name":"dry_weight","label":"Perubahan berat badan kering pasca-HD (3–6 bulan)","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Tidak turun / turun < 0,5 kg (0)","value":"0"},
      {"label":"Turun 0,5–1 kg (1)","value":"1"},
      {"label":"Turun > 1 kg tetapi < 5% (2)","value":"2"},
      {"label":"Turun ≥ 5% (3)","value":"3"}
    ]},
    {"name":"diet","label":"Asupan makan","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Nafsu makan baik, pola asupan tidak berubah (0)","value":"0"},
      {"label":"Asupan makanan padat agak kurang (1)","value":"1"},
      {"label":"Asupan turun sedang menyeluruh / beralih ke makanan cair penuh (2)","value":"2"},
      {"label":"Cair hipokalori sampai puasa (3)","value":"3"}
    ]},
    {"name":"gi","label":"Gejala saluran cerna","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Tidak ada, nafsu makan baik (0)","value":"0"},
      {"label":"Ringan: nafsu makan kurang atau kadang mual (1)","value":"1"},
      {"label":"Kadang muntah atau gejala sedang (2)","value":"2"},
      {"label":"Sering diare / muntah atau anoreksia berat (3)","value":"3"}
    ]},
    {"name":"functional","label":"Kapasitas fungsional (terkait gizi)","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Normal sampai membaik (0)","value":"0"},
      {"label":"Kadang sulit berjalan atau sering lelah (1)","value":"1"},
      {"label":"Sulit melakukan aktivitas mandiri, mis. ke kamar mandi (2)","value":"2"},
      {"label":"Di tempat tidur / kursi, aktivitas fisik sangat sedikit (3)","value":"3"}
    ]},
    {"name":"comorb","label":"Komorbid termasuk lama dialisis","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"HD < 1 tahun, tanpa komorbid lain (0)","value":"0"},
      {"label":"HD 1–4 tahun atau komorbid ringan tanpa MCC (1)","value":"1"},
      {"label":"HD > 4 tahun atau komorbid sedang, termasuk 1 MCC (2)","value":"2"},
      {"label":"Komorbid berat, ≥ 2 MCC (3)","value":"3"}
    ]},
    {"name":"fat","label":"Cadangan lemak berkurang (bawah mata, trisep, bisep, dada)","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Normal (0)","value":"0"},
      {"label":"Ringan (1)","value":"1"},
      {"label":"Sedang (2)","value":"2"},
      {"label":"Berat (3)","value":"3"}
    ]},
    {"name":"muscle","label":"Tanda kehilangan otot (pelipis, klavikula, skapula, iga, paha, lutut, interoseus)","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Normal (0)","value":"0"},
      {"label":"Ringan (1)","value":"1"},
      {"label":"Sedang (2)","value":"2"},
      {"label":"Berat (3)","value":"3"}
    ]},
    {"name":"bmi","label":"Indeks Massa Tubuh","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"≥ 20 kg/m² (0)","value":"0"},
      {"label":"18–19,99 (1)","value":"1"},
      {"label":"16–17,99 (2)","value":"2"},
      {"label":"< 16 (3)","value":"3"}
    ]},
    {"name":"albumin","label":"Albumin serum","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"≥ 4,0 g/dL (0)","value":"0"},
      {"label":"3,5–3,9 (1)","value":"1"},
      {"label":"3,0–3,4 (2)","value":"2"},
      {"label":"< 3,0 (3)","value":"3"}
    ]},
    {"name":"tibc","label":"TIBC serum","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"≥ 250 µg/dL (0)","value":"0"},
      {"label":"200–249 (1)","value":"1"},
      {"label":"150–199 (2)","value":"2"},
      {"label":"< 150 (3)","value":"3"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Skor = jumlah 10 komponen (0–30); makin tinggi makin berat malnutrisi-inflamasi"},{"title":"Sumber","note":"Kalantar-Zadeh K, dkk. Am J Kidney Dis 2001;38(6):1251–1263"}]'
WHERE slug = 'asesmen-mis';

-- ====================================================================
-- SOURCE: 033_update_pgsga_sf.sql
-- ====================================================================
-- 033_update_pgsga_sf.sql
-- Samakan PG-SGA SF (Kotak 1-4) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'PG-SGA SF (Patient-Generated Subjective Global Assessment Short Form)',
  short_desc = 'Kanker · dewasa, terutama kanker',
  form_schema_json = '[
    {"name":"box1_1m","label":"Kotak 1. Penurunan BB dalam 1 bulan","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"0–1,9% (0)","value":"0"},
      {"label":"2–2,9% (1)","value":"1"},
      {"label":"3–4,9% (2)","value":"2"},
      {"label":"5–9,9% (3)","value":"3"},
      {"label":"≥ 10% (4)","value":"4"}
    ]},
    {"name":"box1_6m","label":"Penurunan BB dalam 6 bulan (bila data 1 bulan tidak ada)","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"0–1,9% (0)","value":"0"},
      {"label":"2–5,9% (1)","value":"1"},
      {"label":"6–9,9% (2)","value":"2"},
      {"label":"10–19,9% (3)","value":"3"},
      {"label":"≥ 20% (4)","value":"4"}
    ]},
    {"name":"box1_2w","label":"Berat badan turun dalam 2 minggu terakhir?","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Tidak (0)","value":"0"},
      {"label":"Ya (1)","value":"1"}
    ]},
    {"name":"box2_intake","label":"Kotak 2. Asupan makan (pilih semua yang sesuai; diambil skor tertinggi)","type":"checkbox_group","required":false,"options":[
      {"label":"Sama seperti biasa / lebih banyak (0)","value":"same"},
      {"label":"Lebih sedikit dari biasa (1)","value":"less"},
      {"label":"Makanan biasa tetapi porsi kurang (1)","value":"less_portion"},
      {"label":"Sedikit makanan padat (2)","value":"little_solid"},
      {"label":"Hanya makanan cair (3)","value":"liquid_only"},
      {"label":"Hanya suplemen gizi (3)","value":"supplement_only"},
      {"label":"Sangat sedikit apa pun (4)","value":"very_little"},
      {"label":"Hanya makanan selang / infus (0)","value":"tube_iv"}
    ]},
    {"name":"box3_symptoms","label":"Kotak 3. Gejala yang mengganggu makan 2 minggu terakhir (jumlahkan)","type":"checkbox_group","required":false,"options":[
      {"label":"Tidak ada masalah (0)","value":"none"},
      {"label":"Tidak nafsu makan (3)","value":"no_appetite"},
      {"label":"Mual (1)","value":"nausea"},
      {"label":"Muntah (3)","value":"vomiting"},
      {"label":"Sembelit (1)","value":"constipation"},
      {"label":"Diare (3)","value":"diarrhea"},
      {"label":"Sariawan (2)","value":"mouth_sores"},
      {"label":"Mulut kering (1)","value":"dry_mouth"},
      {"label":"Perubahan rasa / tidak berasa (1)","value":"taste_change"},
      {"label":"Terganggu bau (1)","value":"smell_bother"},
      {"label":"Sulit menelan (2)","value":"swallow_diff"},
      {"label":"Cepat kenyang (1)","value":"early_satiety"},
      {"label":"Nyeri (3)","value":"pain"},
      {"label":"Lelah (1)","value":"fatigue"},
      {"label":"Lainnya: depresi, masalah gigi, biaya (1)","value":"other"}
    ]},
    {"name":"box4_activity","label":"Kotak 4. Aktivitas dan fungsi bulan terakhir","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Normal tanpa keterbatasan (0)","value":"0"},
      {"label":"Tidak seperti biasa tetapi bisa beraktivitas (1)","value":"1"},
      {"label":"Kurang mampu, di tempat tidur/kursi < setengah hari (2)","value":"2"},
      {"label":"Aktivitas sedikit, sebagian besar hari di tempat tidur/kursi (3)","value":"3a"},
      {"label":"Hampir selalu di tempat tidur (3)","value":"3b"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Skor kotak 1–4: 0–1 belum perlu intervensi · 2–3 edukasi oleh ahli gizi · 4–8 intervensi ahli gizi · ≥ 9 kebutuhan intervensi kritis"},{"title":"Sumber","note":"Ottery FD. Nutrition 1996;12(1 Suppl):S15–S19"}]'
WHERE slug = 'skrining-pg-sga-sf';

-- ====================================================================
-- SOURCE: 034_update_pgsga_full.sql
-- ====================================================================
-- 034_update_pgsga_full.sql
-- Samakan PG-SGA Full (Kotak 1-4 + Lembar 2-4 + Penilaian Global) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'PG-SGA (Patient-Generated Subjective Global Assessment)',
  short_desc = 'Kanker · dewasa, terutama kanker',
  form_schema_json = '[
    {"name":"box1_1m","label":"Kotak 1. Penurunan BB dalam 1 bulan","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"0–1,9% (0)","value":"0"},
      {"label":"2–2,9% (1)","value":"1"},
      {"label":"3–4,9% (2)","value":"2"},
      {"label":"5–9,9% (3)","value":"3"},
      {"label":"≥ 10% (4)","value":"4"}
    ]},
    {"name":"box1_6m","label":"Penurunan BB dalam 6 bulan (bila data 1 bulan tidak ada)","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"0–1,9% (0)","value":"0"},
      {"label":"2–5,9% (1)","value":"1"},
      {"label":"6–9,9% (2)","value":"2"},
      {"label":"10–19,9% (3)","value":"3"},
      {"label":"≥ 20% (4)","value":"4"}
    ]},
    {"name":"box1_2w","label":"Berat badan turun dalam 2 minggu terakhir?","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Tidak (0)","value":"0"},
      {"label":"Ya (1)","value":"1"}
    ]},
    {"name":"box2_intake","label":"Kotak 2. Asupan makan (pilih semua yang sesuai; diambil skor tertinggi)","type":"checkbox_group","required":false,"options":[
      {"label":"Sama seperti biasa / lebih banyak (0)","value":"same"},
      {"label":"Lebih sedikit dari biasa (1)","value":"less"},
      {"label":"Makanan biasa tetapi porsi kurang (1)","value":"less_portion"},
      {"label":"Sedikit makanan padat (2)","value":"little_solid"},
      {"label":"Hanya makanan cair (3)","value":"liquid_only"},
      {"label":"Hanya suplemen gizi (3)","value":"supplement_only"},
      {"label":"Sangat sedikit apa pun (4)","value":"very_little"},
      {"label":"Hanya makanan selang / infus (0)","value":"tube_iv"}
    ]},
    {"name":"box3_symptoms","label":"Kotak 3. Gejala yang mengganggu makan 2 minggu terakhir (jumlahkan)","type":"checkbox_group","required":false,"options":[
      {"label":"Tidak ada masalah (0)","value":"none"},
      {"label":"Tidak nafsu makan (3)","value":"no_appetite"},
      {"label":"Mual (1)","value":"nausea"},
      {"label":"Muntah (3)","value":"vomiting"},
      {"label":"Sembelit (1)","value":"constipation"},
      {"label":"Diare (3)","value":"diarrhea"},
      {"label":"Sariawan (2)","value":"mouth_sores"},
      {"label":"Mulut kering (1)","value":"dry_mouth"},
      {"label":"Perubahan rasa / tidak berasa (1)","value":"taste_change"},
      {"label":"Terganggu bau (1)","value":"smell_bother"},
      {"label":"Sulit menelan (2)","value":"swallow_diff"},
      {"label":"Cepat kenyang (1)","value":"early_satiety"},
      {"label":"Nyeri (3)","value":"pain"},
      {"label":"Lelah (1)","value":"fatigue"},
      {"label":"Lainnya: depresi, masalah gigi, biaya (1)","value":"other"}
    ]},
    {"name":"box4_activity","label":"Kotak 4. Aktivitas dan fungsi bulan terakhir","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Normal tanpa keterbatasan (0)","value":"0"},
      {"label":"Tidak seperti biasa tetapi bisa beraktivitas (1)","value":"1"},
      {"label":"Kurang mampu, di tempat tidur/kursi < setengah hari (2)","value":"2"},
      {"label":"Aktivitas sedikit, sebagian besar hari di tempat tidur/kursi (3)","value":"3a"},
      {"label":"Hampir selalu di tempat tidur (3)","value":"3b"}
    ]},
    {"name":"ws2_disease","label":"Lembar 2. Penyakit & usia (masing-masing 1)","type":"checkbox_group","required":false,"info":"Centang semua kondisi yang ada; masing-masing bernilai 1.","options":[
      {"label":"Kanker (1)","value":"cancer"},
      {"label":"AIDS (1)","value":"aids"},
      {"label":"Kaheksia paru/jantung (1)","value":"cachexia"},
      {"label":"Luka terbuka / fistula / luka tekan (1)","value":"open_wound"},
      {"label":"Trauma (1)","value":"trauma"},
      {"label":"Usia > 65 tahun (1)","value":"age_gt65"}
    ]},
    {"name":"ws3_fever","label":"Lembar 3. Demam","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Tidak ada (0)","value":"0"},
      {"label":"37,2–38,3 °C (1)","value":"1"},
      {"label":"38,3–38,8 °C (2)","value":"2"},
      {"label":"> 38,8 °C (3)","value":"3"}
    ]},
    {"name":"ws3_fever_dur","label":"Lama demam","type":"radio_cards","required":true,"default":"0","options":[
      {"label":"Tidak ada (0)","value":"0"},
      {"label":"< 72 jam (1)","value":"1"},
      {"label":"72 jam (2)","value":"2"},
      {"label":"> 72 jam (3)","value":"3"}
    ]},
    {"name":"ws3_steroid","label":"Kortikosteroid","type":"radio_cards","required":true,"default":"0","info":"Dosis setara prednison per hari.","options":[
      {"label":"Tidak ada (0)","value":"0"},
      {"label":"Dosis rendah, < 10 mg prednison/hari (1)","value":"1"},
      {"label":"Dosis sedang, 10–30 mg/hari (2)","value":"2"},
      {"label":"Dosis tinggi, ≥ 30 mg/hari (3)","value":"3"}
    ]},
    {"name":"ws4_physical","label":"Lembar 4. Pemeriksaan fisik (penilaian keseluruhan defisit)","type":"radio_cards","required":true,"default":"0","info":"Nilai keseluruhan dari pemeriksaan lemak (bawah mata, trisep), otot (pelipis, klavikula, bahu, paha, betis), dan cairan (edema, asites).","options":[
      {"label":"Tidak ada defisit (0)","value":"0"},
      {"label":"Defisit ringan (1)","value":"1"},
      {"label":"Defisit sedang (2)","value":"2"},
      {"label":"Defisit berat (3)","value":"3"}
    ]},
    {"name":"global_rating","label":"Penilaian global PG-SGA","type":"radio_cards","required":true,"default":"A","options":[
      {"label":"A: gizi baik (0)","value":"A"},
      {"label":"B: malnutrisi sedang / dicurigai (0)","value":"B"},
      {"label":"C: malnutrisi berat (0)","value":"C"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Skor total: 0–1 · 2–3 · 4–8 · ≥ 9 seperti PG-SGA SF; kategori global A/B/C"},{"title":"Sumber","note":"Ottery FD. Nutrition 1996;12(1 Suppl):S15–S19"}]'
WHERE slug = 'asesmen-pg-sga';

-- ====================================================================
-- SOURCE: 035_update_nri.sql
-- ====================================================================
-- 035_update_nri.sql
-- Samakan NRI (Nutritional Risk Index) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'NRI (Nutritional Risk Index)',
  short_desc = 'Dewasa · dewasa',
  form_schema_json = '[
    {"name":"current_weight_kg","label":"Berat badan sekarang","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"albumin_g_dl","label":"Albumin","type":"number","unit":"g/dL","required":true,"min":0.5,"max":6.5,"step":0.01},
    {"name":"usual_weight_kg","label":"Berat badan biasa (sebelum sakit)","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1}
  ]',
  references_json = '[{"title":"Rumus","note":"NRI = (1,519 × albumin g/L) + 41,7 × (BB sekarang / BB biasa) · > 100 tidak berisiko · 97,5–100 ringan · 83,5–97,4 sedang · < 83,5 berat"},{"title":"Sumber","note":"Buzby GP, dkk. Am J Clin Nutr 1988;47(2 Suppl):366–381"}]'
WHERE slug = 'skrining-nri';

-- ====================================================================
-- SOURCE: 036_update_glim.sql
-- ====================================================================
-- 036_update_glim.sql
-- Samakan GLIM (Global Leadership Initiative on Malnutrition) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'GLIM (Global Leadership Initiative on Malnutrition)',
  short_desc = 'Dewasa · dewasa (diagnosis malnutrisi setelah skrining)',
  form_schema_json = '[
    {"name":"phenotypic","label":"Kriteria fenotipik","type":"checkbox_group","required":false,"info":"Minimal 1 kriteria fenotipik diperlukan untuk diagnosis malnutrisi. IMT rendah Asia: < 18,5 (usia < 70 tahun) atau < 20 (usia ≥ 70 tahun).","options":[
      {"label":"Penurunan BB > 5% dalam 6 bulan atau > 10% lebih dari 6 bulan","value":"weight_loss"},
      {"label":"IMT rendah (Asia: < 18,5 bila < 70 tahun; < 20 bila ≥ 70 tahun)","value":"low_bmi"},
      {"label":"Massa otot berkurang","value":"low_muscle"}
    ]},
    {"name":"etiologic","label":"Kriteria etiologi","type":"checkbox_group","required":false,"info":"Minimal 1 kriteria etiologi diperlukan bersama kriteria fenotipik: asupan makan berkurang/gangguan absorpsi atau adanya beban inflamasi akut/kronik.","options":[
      {"label":"Asupan ≤ 50% kebutuhan > 1 minggu, berkurang > 2 minggu, atau gangguan absorpsi","value":"low_intake"},
      {"label":"Inflamasi / beban penyakit (akut atau kronik)","value":"inflammation"}
    ]},
    {"name":"severity","label":"Derajat (bila memenuhi)","type":"radio_cards","required":true,"default":"stage1","options":[
      {"label":"Tahap 1: malnutrisi sedang","value":"stage1"},
      {"label":"Tahap 2: malnutrisi berat (BB turun > 10% dalam 6 bulan atau > 20% lebih dari 6 bulan, IMT sangat rendah, atau massa otot sangat berkurang)","value":"stage2"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Malnutrisi bila ≥ 1 kriteria fenotipik dan ≥ 1 kriteria etiologi; derajat tahap 1 (sedang) atau tahap 2 (berat)"},{"title":"Sumber","note":"Cederholm T, dkk. Clin Nutr 2019;38(1):1–9"}]'
WHERE slug = 'asesmen-glim';

-- ====================================================================
-- SOURCE: 037_update_meal_plan.sql
-- ====================================================================
-- 037_update_meal_plan.sql
-- Samakan Meal Plan (Susun Menu Otomatis) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'Meal Plan (Susun Menu Otomatis)',
  short_desc = 'Menu 1 hari sampai siklus 10 hari dan 10+1 dari diet, energi, protein, lemak, dan karbohidrat; pilih masakan Nusantara, Korea, Jepang, Chinese, Western, dan lainnya',
  form_schema_json = '[
    {"name":"diet_type","label":"Diet","type":"select","required":true,"default":"normal","options":[
      {"label":"Diet biasa (tanpa pantangan)","value":"normal"},
      {"label":"Diet Diabetes Melitus","value":"dm"},
      {"label":"Diet Rendah Garam","value":"rendah_garam"},
      {"label":"Diet Jantung","value":"jantung"},
      {"label":"Diet Rendah Lemak","value":"rendah_lemak"},
      {"label":"Diet Rendah Kolesterol","value":"rendah_kolesterol"},
      {"label":"Diet DASH","value":"dash"},
      {"label":"Diet Mediterania","value":"mediterania"},
      {"label":"Diet Tinggi Kalori Tinggi Protein","value":"tktp"},
      {"label":"Diet Tinggi Protein","value":"tinggi_protein"},
      {"label":"Diet Rendah Protein","value":"rendah_protein"},
      {"label":"Diet Ginjal Hemodialisis","value":"ginjal_hd"},
      {"label":"Diet Rendah Kalium","value":"rendah_kalium"},
      {"label":"Diet Rendah Purin","value":"rendah_purin"},
      {"label":"Diet Lambung","value":"lambung"},
      {"label":"Diet Hati","value":"hati"},
      {"label":"Diet Rendah Serat","value":"rendah_serat"},
      {"label":"Diet Tinggi Serat","value":"tinggi_serat"},
      {"label":"Diet Rendah Kalori (LCD)","value":"lcd"},
      {"label":"Diet Turun Massa Lemak","value":"fat_loss"},
      {"label":"Diet Naik Massa Otot","value":"muscle_gain"},
      {"label":"Diet Naik Berat Badan","value":"weight_gain"},
      {"label":"Diet Berbasis Nabati (Plant-Based)","value":"plant_based"},
      {"label":"Diet Ibu Hamil","value":"ibu_hamil"},
      {"label":"Diet Ibu Menyusui","value":"ibu_menyusui"}
    ]},
    {"name":"target_kcal","label":"Energi","type":"number","unit":"kkal","required":true,"min":600,"max":6000,"step":50},
    {"name":"protein_g","label":"Protein (opsional)","type":"number","unit":"gram","required":false,"min":0,"max":500,"step":1,"hint":"Dalam gram, bukan persen. Kosongkan = 15% energi."},
    {"name":"fat_g","label":"Lemak (opsional)","type":"number","unit":"gram","required":false,"min":0,"max":300,"step":1,"hint":"Dalam gram, bukan persen. Kosongkan = 25% energi."},
    {"name":"carb_g","label":"Karbohidrat (opsional)","type":"number","unit":"gram","required":false,"min":0,"max":1000,"step":1,"hint":"Dalam gram, bukan persen. Kosongkan = sisa energi."},
    {"name":"cycle","label":"Jumlah hari / siklus","type":"segmented","required":true,"default":"1","hint":"Siklus 5+1 dan 10+1: menu hari terakhir khusus untuk tanggal 31.","options":[
      {"label":"1 hari","value":"1"},
      {"label":"3 hari","value":"3"},
      {"label":"7 hari","value":"7"},
      {"label":"Siklus 5+1","value":"5+1"},
      {"label":"Siklus 10 hari","value":"10"},
      {"label":"Siklus 10+1","value":"10+1"}
    ]},
    {"name":"cuisines","label":"Preferensi masakan (boleh pilih lebih dari satu; bila tidak dipilih = Nusantara)","type":"checkbox_group","required":false,"options":[
      {"label":"Nusantara","value":"nusantara"},
      {"label":"Asia Tenggara","value":"asia_tenggara"},
      {"label":"Jepang","value":"jepang"},
      {"label":"Korea","value":"korea"},
      {"label":"Chinese","value":"chinese"},
      {"label":"Western","value":"western"},
      {"label":"India","value":"india"},
      {"label":"Timur Tengah","value":"timur_tengah"},
      {"label":"Mediterania","value":"mediterania"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Distribusi harian standar: Pagi 20%, Selingan Pagi 10%, Siang 30%, Selingan Sore 10%, Malam 30%. Makro default menyesuaikan jenis diet bila gram dikosongkan."},{"title":"Sumber","note":"Pedoman Gizi Seimbang & Penuntun Diet Rumah Sakit (Kemenkes RI / PERSAGI)"}]'
WHERE slug = 'meal-plan-otomatis';

-- ====================================================================
-- SOURCE: 038_update_dbmp.sql
-- ====================================================================
-- 038_update_dbmp.sql
-- Samakan Pembagian Porsi Penukar (DBMP) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'Pembagian Porsi Penukar (DBMP)',
  short_desc = 'Jumlah penukar sehari per golongan dan pembagian per waktu makan',
  form_schema_json = '[
    {"name":"target_kcal","label":"Energi","type":"number","unit":"kkal","required":true,"full":true,"min":600,"max":6000,"step":50},
    {"name":"protein_g","label":"Protein (opsional)","type":"number","unit":"gram","required":false,"placeholder":"otomatis","min":0,"max":500,"step":1,"hint":"Dalam gram, bukan persen. Kosongkan = 15% energi."},
    {"name":"fat_g","label":"Lemak (opsional)","type":"number","unit":"gram","required":false,"placeholder":"otomatis","min":0,"max":300,"step":1,"hint":"Dalam gram, bukan persen. Kosongkan = 25% energi."}
  ]',
  references_json = '[{"title":"Nilai 1 Penukar","note":"Nilai 1 penukar (energi/protein/lemak/KH): makanan pokok 175/4/0/40 · lauk hewani lemak sedang 75/7/5/0 · lauk nabati 75/5/3/7 · sayur B 25/1/0/5 · buah 50/0/0/12 · susu rendah lemak 125/7/6/10 · minyak 50/0/5/0"},{"title":"Aturan Pembagian","note":"Sayur, buah, susu, dan lauk nabati ditetapkan dulu; makanan pokok dari sisa karbohidrat ÷ 40, lauk hewani dari sisa protein ÷ 7, minyak dari sisa lemak ÷ 5 (dibulatkan 0,5 penukar). Protein bawaan 15% energi; lemak 25% energi; karbohidrat = sisa."},{"title":"Sumber","note":"Kementerian Kesehatan RI. Daftar Bahan Makanan Penukar. 2014"}]'
WHERE slug = 'porsi-penukar-dbmp';


-- ====================================================================
-- DEFAULT ADMIN ACCOUNT
-- ====================================================================
INSERT INTO users (email, password_hash, full_name, role, is_active)
VALUES ('admin@gmail.com', '$2a$10$ledlzdRFE94yVKwrHEo9gem3YEh1ZWX7TsINFjRKQcCf10KyELzpa', 'Administrator', 'admin', TRUE)
ON DUPLICATE KEY UPDATE
  password_hash = VALUES(password_hash),
  role = 'admin',
  is_active = TRUE;
