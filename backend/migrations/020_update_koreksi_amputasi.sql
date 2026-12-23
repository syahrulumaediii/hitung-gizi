-- 020_update_koreksi_amputasi.sql
-- Samakan Koreksi Amputasi persis dengan screenshot nutritools.id

UPDATE calculators
SET
  short_desc = 'BB utuh estimasi, IMT terkoreksi, dan BBI disesuaikan',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"current_weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":1,"max":400,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm opsional","required":false,"min":50,"max":260,"step":0.1},
    {"name":"right_side","label":"Sisi kanan","type":"checkbox_group","required":false,"default":[],"options":[
      {"label":"Tangan (0,7%)","value":"hand"},
      {"label":"Lengan bawah + tangan (2,3%)","value":"forearm"},
      {"label":"Seluruh lengan (5%)","value":"entire_arm"},
      {"label":"Kaki (1,5%)","value":"foot"},
      {"label":"Tungkai bawah + kaki (5,9%)","value":"below_knee"},
      {"label":"Seluruh tungkai (16%)","value":"entire_leg"}
    ]},
    {"name":"left_side","label":"Sisi kiri","type":"checkbox_group","required":false,"default":[],"options":[
      {"label":"Tangan (0,7%)","value":"hand"},
      {"label":"Lengan bawah + tangan (2,3%)","value":"forearm"},
      {"label":"Seluruh lengan (5%)","value":"entire_arm"},
      {"label":"Kaki (1,5%)","value":"foot"},
      {"label":"Tungkai bawah + kaki (5,9%)","value":"below_knee"},
      {"label":"Seluruh tungkai (16%)","value":"entire_leg"}
    ]}
  ]',
  references_json = '[
    {"title":"Persentase hilang (p)","note":"p = jumlah persen bagian tubuh yang hilang (per sisi dan per anggota gerak hanya bagian terbesar)."},
    {"title":"BB utuh & BBI disesuaikan","note":"BB utuh estimasi = BB ÷ (1 − p/100) (hanya untuk IMT); BBI disesuaikan = BBI × (1 − p/100)."},
    {"title":"Sumber","note":"Osterkamp LK. J Am Diet Assoc 1995;95(2):215–218; Lahner CR. S Afr J Clin Nutr 2019;32(2):28–31."}
  ]'
WHERE slug = 'koreksi-amputasi';
