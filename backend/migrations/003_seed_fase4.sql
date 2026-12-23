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
