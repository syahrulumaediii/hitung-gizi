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
