-- 025_update_pyms.sql
-- Samakan PYMS persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'PYMS (Paediatric Yorkhill Malnutrition Score)',
  short_desc = 'Anak · 1–16 tahun',
  form_schema_json = '[
    {"name":"bmi","label":"IMT di bawah batas pada tabel PYMS sesuai umur?","type":"radio_cards","required":true,"default":"no","info":"Gunakan batas cut-off IMT < persentil ke-2 (sekitar Z-score < −2 SD) sesuai usia dan jenis kelamin anak.","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (2)","value":"yes"}
    ]},
    {"name":"weight_loss","label":"Berat badan turun baru-baru ini?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"intake","label":"Asupan berkurang setidaknya 1 minggu terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya, berkurang (1)","value":"reduced"},
      {"label":"Tidak ada / sangat sedikit (2)","value":"none"}
    ]},
    {"name":"acute_effect","label":"Asupan/gizi akan terpengaruh kondisi atau perawatan 1 minggu ke depan?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"mild"},
      {"label":"Ya, tidak ada / sangat sedikit asupan (2)","value":"none"}
    ]}
  ]',
  references_json = '[
    {"title":"Gerasimidis K et al. (2010)","note":"Paediatric Yorkhill Malnutrition Score (PYMS): skor 0 risiko rendah, 1 risiko sedang, ≥2 risiko tinggi."}
  ]'
WHERE slug = 'skrining-pyms';
