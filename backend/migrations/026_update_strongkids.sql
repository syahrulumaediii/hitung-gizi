-- 026_update_strongkids.sql
-- Samakan STRONGkids persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'STRONGkids (Screening Tool for Risk on Nutritional Status and Growth)',
  short_desc = 'Anak · 1 bulan–18 tahun',
  form_schema_json = '[
    {"name":"clinical_status","label":"Penilaian klinis: status gizi buruk (lemak subkutan/massa otot berkurang, wajah cekung)?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"high_risk_disease","label":"Penyakit berisiko tinggi malnutrisi atau rencana operasi besar?","type":"radio_cards","required":true,"default":"no","info":"Termasuk: anoreksia nervosa, luka bakar, displasia bronkopulmoner (s/d 2 th), penyakit seliak, fibrosis kistik, dismaturitas/prematuritas, penyakit jantung, infeksi (AIDS), penyakit inflamasi usus, kanker, penyakit hati/ginjal kronik, pankreatitis, sindrom usus pendek, penyakit otot/metabolik, trauma, atau retardasi mental.","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (2)","value":"yes"}
    ]},
    {"name":"intake_loss","label":"Diare ≥5×/hari dan/atau muntah >3×/hari, asupan berkurang beberapa hari terakhir, intervensi gizi sebelumnya, atau tidak dapat makan cukup karena nyeri?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"weight_loss","label":"Berat badan turun atau tidak naik (bayi < 1 tahun) beberapa minggu/bulan terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]}
  ]',
  references_json = '[
    {"title":"Hulst JM et al. (2010)","note":"STRONGkids: skor 0 risiko rendah, 1–3 risiko sedang, 4–5 risiko tinggi."}
  ]'
WHERE slug = 'skrining-strongkids';
