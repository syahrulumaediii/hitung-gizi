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
