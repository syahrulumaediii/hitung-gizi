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
