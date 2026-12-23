-- 029_update_mna_full.sql
-- Samakan MNA Full (A-R, 18 item) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'MNA (Mini Nutritional Assessment)',
  short_desc = 'Lansia · lansia ≥ 65 tahun',
  form_schema_json = '[
    {"name":"a_food_intake","label":"A. Asupan menurun dalam 3 bulan terakhir (nafsu makan, pencernaan, mengunyah/menelan)?","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Sangat berkurang (0)","value":"severe"},
      {"label":"Agak berkurang (1)","value":"moderate"},
      {"label":"Tidak berkurang (2)","value":"none"}
    ]},
    {"name":"b_weight_loss","label":"B. Penurunan berat badan dalam 3 bulan terakhir","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"> 3 kg (0)","value":"gt_3"},
      {"label":"Tidak tahu (1)","value":"unk"},
      {"label":"1–3 kg (2)","value":"1_3"},
      {"label":"Tidak ada (3)","value":"none"}
    ]},
    {"name":"c_mobility","label":"C. Mobilitas","type":"radio_cards","required":true,"default":"outdoor","options":[
      {"label":"Di tempat tidur / kursi roda (0)","value":"bed_chair"},
      {"label":"Bisa bangun tetapi tidak keluar rumah (1)","value":"indoor"},
      {"label":"Bisa keluar rumah (2)","value":"outdoor"}
    ]},
    {"name":"d_stress_acute","label":"D. Stres psikologis atau penyakit akut dalam 3 bulan terakhir?","type":"radio_cards","required":true,"default":"no","info":"Stres psikologis: mis. kehilangan anggota keluarga, pindah tempat tinggal. Penyakit akut: mis. infeksi, rawat inap, operasi dalam 3 bulan terakhir.","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (2)","value":"no"}
    ]},
    {"name":"e_neuropsych","label":"E. Masalah neuropsikologis","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Demensia/depresi berat (0)","value":"severe"},
      {"label":"Demensia ringan (1)","value":"mild"},
      {"label":"Tidak ada (2)","value":"none"}
    ]},
    {"name":"f_bmi","label":"F1. Indeks Massa Tubuh","type":"radio_cards","required":true,"default":"gte_23","options":[
      {"label":"< 19 (0)","value":"lt_19"},
      {"label":"19–< 21 (1)","value":"19_21"},
      {"label":"21–< 23 (2)","value":"21_23"},
      {"label":"≥ 23 (3)","value":"gte_23"}
    ]},
    {"name":"g_independent","label":"G. Hidup mandiri (tidak di panti/rumah sakit)?","type":"radio_cards","required":true,"default":"yes","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"h_meds_gt3","label":"H. Minum lebih dari 3 macam obat per hari?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (1)","value":"no"}
    ]},
    {"name":"i_pressure","label":"I. Ada luka tekan / luka kulit?","type":"radio_cards","required":true,"default":"no","options":[
      {"label":"Ya (0)","value":"yes"},
      {"label":"Tidak (1)","value":"no"}
    ]},
    {"name":"j_full_meals","label":"J. Berapa kali makan lengkap per hari?","type":"radio_cards","required":true,"default":"3","info":"Makan lengkap = makan dengan lebih dari 2 jenis makanan (mis. makanan pokok + lauk + sayur), bukan sekadar kudapan.","options":[
      {"label":"1 kali (0)","value":"1"},
      {"label":"2 kali (1)","value":"2"},
      {"label":"3 kali (2)","value":"3"}
    ]},
    {"name":"k_protein","label":"K. Penanda asupan protein (centang yang sesuai)","type":"checkbox_group","required":false,"default":[],"options":[
      {"label":"Minimal 1 porsi susu/olahan susu per hari","value":"dairy"},
      {"label":"≥ 2 porsi kacang-kacangan atau telur per minggu","value":"legume_egg"},
      {"label":"Daging, ikan, atau unggas setiap hari","value":"meat"}
    ]},
    {"name":"l_fruit_veg","label":"L. Makan ≥ 2 porsi buah atau sayur per hari?","type":"radio_cards","required":true,"default":"yes","options":[
      {"label":"Tidak (0)","value":"no"},
      {"label":"Ya (1)","value":"yes"}
    ]},
    {"name":"m_fluid","label":"M. Jumlah cairan per hari","type":"radio_cards","required":true,"default":"gt_5","info":"Termasuk air, jus, kopi, teh, susu (1 gelas ± 200–250 ml).","options":[
      {"label":"< 3 gelas (0)","value":"lt_3"},
      {"label":"3–5 gelas (0,5)","value":"3_5"},
      {"label":"> 5 gelas (1)","value":"gt_5"}
    ]},
    {"name":"n_feeding","label":"N. Cara makan","type":"radio_cards","required":true,"default":"self","options":[
      {"label":"Perlu dibantu (0)","value":"assisted"},
      {"label":"Sendiri dengan kesulitan (1)","value":"self_diff"},
      {"label":"Sendiri tanpa masalah (2)","value":"self"}
    ]},
    {"name":"o_self_nutr","label":"O. Pandangan pasien terhadap status gizinya","type":"radio_cards","required":true,"default":"good","options":[
      {"label":"Merasa kurang gizi (0)","value":"malnourished"},
      {"label":"Tidak yakin (1)","value":"unsure"},
      {"label":"Tidak ada masalah (2)","value":"good"}
    ]},
    {"name":"p_self_health","label":"P. Dibanding orang seusianya, kesehatannya","type":"radio_cards","required":true,"default":"better","options":[
      {"label":"Tidak sebaik (0)","value":"worse"},
      {"label":"Tidak tahu (0,5)","value":"unk"},
      {"label":"Sama baik (1)","value":"same"},
      {"label":"Lebih baik (2)","value":"better"}
    ]},
    {"name":"q_lila","label":"Q. Lingkar lengan atas","type":"radio_cards","required":true,"default":"gt_22","options":[
      {"label":"< 21 cm (0)","value":"lt_21"},
      {"label":"21–22 cm (0,5)","value":"21_22"},
      {"label":"> 22 cm (1)","value":"gt_22"}
    ]},
    {"name":"r_calf","label":"R. Lingkar betis","type":"radio_cards","required":true,"default":"gte_31","options":[
      {"label":"< 31 cm (0)","value":"lt_31"},
      {"label":"≥ 31 cm (1)","value":"gte_31"}
    ]}
  ]',
  references_json = '[
    {"title":"MNA","note":"Skor total 24–30 normal · 17–23,5 berisiko malnutrisi · < 17 malnutrisi."},
    {"title":"Sumber","note":"Guigoz Y, Vellas B. Mini Nutritional Assessment (MNA)."}
  ]'
WHERE slug = 'skrining-mna';
