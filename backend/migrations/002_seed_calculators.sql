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
