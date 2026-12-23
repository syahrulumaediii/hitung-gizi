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
