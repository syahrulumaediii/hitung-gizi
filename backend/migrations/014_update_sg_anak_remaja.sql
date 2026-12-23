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
