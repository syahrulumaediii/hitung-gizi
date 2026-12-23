-- 012_update_pnrs.sql
-- Samakan PNRS persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'PNRS (Pediatric Nutritional Risk Score)',
  short_desc = 'Anak · anak rawat inap',
  form_schema_json = '[
    {"name":"pathology","label":"Derajat stres penyakit","type":"radio_cards","required":true,"default":"mild","info":"Grade 0: tidak ada stres metabolik. Grade 1 (ringan): infeksi, bedah minor, gastroenteritis. Grade 2 (berat): bedah mayor, sepsis, keganasan, penyakit kronik berat.","options":[
      {"label":"Tidak ada (0)","value":"mild"},
      {"label":"Ringan (grade 1: infeksi, bedah minor, gastroenteritis) (1)","value":"moderate"},
      {"label":"Berat (grade 2: bedah mayor, sepsis, keganasan, penyakit kronik berat) (3)","value":"severe"}
    ]},
    {"name":"food_intake","label":"Asupan makan < 50% kebutuhan?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"pain","label":"Nyeri?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]}
  ]',
  references_json = '[
    {"title":"Sermet-Gaudelus I et al. (2000)","note":"Pediatric Nutritional Risk Score (PNRS): skor 0 risiko rendah, 1–2 sedang, ≥3 tinggi."}
  ]'
WHERE slug = 'skrining-pnrs';
