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
