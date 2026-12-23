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
