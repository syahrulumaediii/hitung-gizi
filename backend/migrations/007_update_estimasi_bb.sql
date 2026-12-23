-- 007_update_estimasi_bb.sql
-- Samakan Estimasi Berat Badan persis dengan nutritools.id (termasuk Umur opsional)

UPDATE calculators
SET
  short_desc = 'Dari LILA, tinggi badan, atau tinggi lutut',
  form_schema_json = '[
    {"name":"method","label":"Rumus","type":"select","required":true,"default":"crandall","options":[
      {"label":"Crandall dkk. (2009)","value":"crandall"},
      {"label":"Cattermole dkk. (2017)","value":"cattermole"},
      {"label":"Mulyasari dan Purbowati (2018)","value":"mulyasari"},
      {"label":"Katherina dan Sudiarti (2020)","value":"katherina"}
    ]},
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","show_if":[{"method":"crandall"},{"method":"mulyasari"},{"method":"katherina"}],"options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"lila_cm","label":"Lingkar lengan atas","type":"number","unit":"cm","required":true,"min":10,"max":70,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":100,"max":240,"step":0.1,"show_if":{"method":"crandall"}},
    {"name":"knee_height_cm","label":"Tinggi lutut","type":"number","unit":"cm","required":true,"min":30,"max":80,"step":0.1,"show_if":{"method":"katherina"}},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun opsional","required":false,"min":1,"max":120,"step":1,"hint":"Untuk mengecek apakah umur pasien sesuai populasi penelitian rumus"}
  ]',
  references_json = '[
    {"title":"Crandall dkk. (2009)","note":"Pria: −93.2 + (3.29×LiLA) + (0.43×TB); Wanita: −64.6 + (2.15×LiLA) + (0.54×TB)."},
    {"title":"Cattermole dkk. (2017)","note":"BB = (4 × LiLA) − 50."},
    {"title":"Mulyasari dan Purbowati (2018)","note":"BB = (2.863×LiLA) − (4.019×JK) − 14.533 (JK: Pria=0, Wanita=1)."},
    {"title":"Katherina dan Sudiarti (2020)","note":"BB = (2.8×LiLA) + (1.2×TL) − (1.25×Z) − 75.1 (Z: Wanita=1, Pria=2)."}
  ]'
WHERE slug = 'estimasi-bb';
