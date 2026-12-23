-- 027_update_nrs2002.sql
-- Samakan NRS 2002 persis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'NRS 2002 (Nutritional Risk Screening 2002)',
  short_desc = 'Dewasa · dewasa',
  form_schema_json = '[
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
    {"name":"pre_bmi","label":"Skrining awal: IMT < 20,5?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"pre_wl","label":"Berat badan turun dalam 3 bulan terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"pre_intake","label":"Asupan berkurang dalam 1 minggu terakhir?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"pre_severe","label":"Sakit berat (mis. perawatan intensif)?","type":"radio_cards","required":true,"default":"no","info":"Sakit berat: pasien perawatan intensif (ICU), mis. dengan ventilator, sepsis berat, atau APACHE II > 10.","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (0)","value":"yes"}
    ]},
    {"name":"nutrition_status","label":"Skrining akhir: Gangguan status gizi","type":"radio_cards","required":false,"default":"normal","show_if":[{"pre_bmi":"yes"},{"pre_wl":"yes"},{"pre_intake":"yes"},{"pre_severe":"yes"}],"options":[
      {"label":"Normal (0)","value":"normal"},
      {"label":"Ringan: turun BB >5% dalam 3 bln atau asupan 50–75% (1)","value":"mild"},
      {"label":"Sedang: turun BB >5% dalam 2 bln atau IMT 18,5–20,5 + kondisi memburuk atau asupan 25–50% (2)","value":"moderate"},
      {"label":"Berat: turun BB >5% dalam 1 bln (>15%/3 bln) atau IMT <18,5 + kondisi memburuk atau asupan 0–25% (3)","value":"severe"}
    ]},
    {"name":"disease_severity","label":"Skrining akhir: Tingkat keparahan penyakit","type":"radio_cards","required":false,"default":"normal","show_if":[{"pre_bmi":"yes"},{"pre_wl":"yes"},{"pre_intake":"yes"},{"pre_severe":"yes"}],"options":[
      {"label":"Normal (0)","value":"normal"},
      {"label":"Ringan: fraktur pinggul, penyakit kronik dengan komplikasi akut (1)","value":"mild"},
      {"label":"Sedang: bedah mayor abdomen, stroke, pneumonia berat, keganasan hematologi (2)","value":"moderate"},
      {"label":"Berat: cedera kepala, transplantasi sumsum tulang, ICU APACHE II > 10 (3)","value":"severe"}
    ]}
  ]',
  references_json = '[
    {"title":"NRS 2002","note":"Skrining awal 4 pertanyaan; bila ada ''ya'': skor gangguan status gizi + keparahan penyakit (+1 bila umur ≥ 70 tahun); ≥ 3 berisiko malnutrisi."},
    {"title":"Sumber","note":"Kondrup J, dkk. Clin Nutr 2003;22(3):321–336."}
  ]'
WHERE slug = 'skrining-nrs2002';
