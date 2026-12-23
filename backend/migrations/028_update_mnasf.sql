-- 028_update_mnasf.sql
-- Samakan MNA-SF persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'MNA-SF (Mini Nutritional Assessment Short Form)',
  short_desc = 'Lansia · lansia ≥ 65 tahun',
  form_schema_json = '[
    {"name":"food_intake","label":"A. Asupan menurun dalam 3 bulan terakhir (nafsu makan, pencernaan, mengunyah/menelan)?","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Sangat berkurang (0)","value":"severe"},
      {"label":"Agak berkurang (1)","value":"moderate"},
      {"label":"Tidak berkurang (2)","value":"none"}
    ]},
    {"name":"weight_loss","label":"B. Penurunan berat badan dalam 3 bulan terakhir","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"> 3 kg (0)","value":"gt_3"},
      {"label":"Tidak tahu (1)","value":"unk"},
      {"label":"1–3 kg (2)","value":"1_3"},
      {"label":"Tidak ada (3)","value":"none"}
    ]},
    {"name":"mobility","label":"C. Mobilitas","type":"radio_cards","required":true,"default":"outdoor","options":[
      {"label":"Di tempat tidur / kursi roda (0)","value":"bed_chair"},
      {"label":"Bisa bangun tetapi tidak keluar rumah (1)","value":"indoor"},
      {"label":"Bisa keluar rumah (2)","value":"outdoor"}
    ]},
    {"name":"stress_acute","label":"D. Stres psikologis atau penyakit akut dalam 3 bulan terakhir?","type":"radio_cards","required":true,"default":"no","info":"Stres psikologis: mis. kehilangan anggota keluarga, pindah tempat tinggal. Penyakit akut: mis. infeksi, rawat inap, operasi dalam 3 bulan terakhir.","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (2)","value":"no"}
    ]},
    {"name":"neuropsych","label":"E. Masalah neuropsikologis","type":"radio_cards","required":true,"default":"none","info":"Penilaian dari catatan medis, pengasuh, atau pemeriksaan (demensia/depresi).","options":[
      {"label":"Demensia/depresi berat (0)","value":"severe"},
      {"label":"Demensia ringan (1)","value":"mild"},
      {"label":"Tidak ada (2)","value":"none"}
    ]},
    {"name":"bmi","label":"F1. Indeks Massa Tubuh","type":"radio_cards","required":false,"default":"","options":[
      {"label":"< 19 (0)","value":"lt_19"},
      {"label":"19–< 21 (1)","value":"19_21"},
      {"label":"21–< 23 (2)","value":"21_23"},
      {"label":"≥ 23 (3)","value":"gte_23"}
    ]},
    {"name":"calf_circ","label":"F2. Lingkar betis (bila IMT tidak ada)","type":"radio_cards","required":false,"default":"","show_if":{"bmi":""},"options":[
      {"label":"< 31 cm (0)","value":"lt_31"},
      {"label":"≥ 31 cm (3)","value":"gte_31"}
    ]}
  ]',
  references_json = '[
    {"title":"MNA-SF","note":"Skor 12–14 normal · 8–11 berisiko malnutrisi · 0–7 malnutrisi."},
    {"title":"Sumber","note":"Kaiser MJ, dkk. J Nutr Health Aging 2009;13(9):782–788."}
  ]'
WHERE slug = 'skrining-mna-sf';
