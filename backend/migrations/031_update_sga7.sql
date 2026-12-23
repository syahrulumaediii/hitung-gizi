-- 031_update_sga7.sql
-- Samakan SGA 7-poin persis dengan nutritools.id

UPDATE calculators
SET
  name = 'SGA 7-poin (Subjective Global Assessment 7-poin)',
  short_desc = 'Ginjal · dewasa PGK, terutama hemodialisis / CAPD',
  form_schema_json = '[
    {"name":"weight_change","label":"Perubahan berat badan (6 bulan & 2 minggu terakhir)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"diet_intake","label":"Asupan makan","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"gi_symptoms","label":"Gejala saluran cerna (mual, muntah, diare, anoreksia)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"functional_cap","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"disease_comorbid","label":"Penyakit & kebutuhan metabolik (komorbid)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"subcutaneous_fat","label":"Kehilangan lemak subkutan","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"muscle_mass","label":"Kehilangan massa otot","type":"segmented","required":true,"default":"7","options":[
      {"label":"7 · normal","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1 · sangat berat","value":"1"}
    ]},
    {"name":"final_rating","label":"Nilai akhir SGA 7-poin (penilaian ahli gizi)","type":"segmented","required":true,"default":"7","options":[
      {"label":"7","value":"7"},{"label":"6","value":"6"},{"label":"5","value":"5"},{"label":"4","value":"4"},{"label":"3","value":"3"},{"label":"2","value":"2"},{"label":"1","value":"1"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Nilai akhir 1–7: 6–7 gizi baik · 3–5 malnutrisi ringan–sedang · 1–2 malnutrisi berat"},{"title":"Sumber","note":"Steiber AL, dkk. J Ren Nutr 2004;14(4):191–200; KDOQI Clinical Practice Guideline for Nutrition in CKD: 2020 Update. Am J Kidney Dis 2020;76(3 Suppl 1):S1–S107"}]'
WHERE slug = 'asesmen-sga-7';
