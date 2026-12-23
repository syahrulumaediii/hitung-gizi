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
