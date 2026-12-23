-- 030_update_sga.sql
-- Samakan SGA (Subjective Global Assessment) persis dengan nutritools.id

UPDATE calculators
SET
  name = 'SGA (Subjective Global Assessment)',
  short_desc = 'Dewasa · dewasa',
  form_schema_json = '[
    {"name":"weight_change","label":"Perubahan berat badan 6 bulan terakhir","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada / turun < 5%","value":"none"},
      {"label":"Turun 5–10%","value":"5_10"},
      {"label":"Turun > 10%","value":"gt_10"}
    ]},
    {"name":"diet_intake","label":"Perubahan asupan makan","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Padat kurang optimal","value":"suboptimal"},
      {"label":"Cair penuh / cair hipokalori","value":"liquid"},
      {"label":"Puasa / sangat sedikit","value":"fasting"}
    ]},
    {"name":"gi_symptoms","label":"Gejala saluran cerna > 2 minggu (mual, muntah, diare, anoreksia)","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Ada","value":"present"}
    ]},
    {"name":"functional_cap","label":"Kapasitas fungsional","type":"radio_cards","required":true,"default":"normal","options":[
      {"label":"Normal","value":"normal"},
      {"label":"Kurang optimal / rawat jalan","value":"suboptimal"},
      {"label":"Di tempat tidur","value":"bedridden"}
    ]},
    {"name":"disease_stress","label":"Penyakit dan kebutuhan metabolik","type":"radio_cards","required":true,"default":"none","info":"Stres metabolik akibat penyakit:\\n• Rendah: infeksi ringan, keganasan terkontrol, penyakit kronik stabil\\n• Sedang: pneumonia, penyakit radang usus aktif, bedah mayor\\n• Tinggi: sepsis, luka bakar luas, trauma multipel, kolitis berat, keganasan progresif","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Rendah","value":"low"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Tinggi","value":"high"}
    ]},
    {"name":"subcutaneous_fat","label":"Kehilangan lemak subkutan","type":"radio_cards","required":true,"default":"normal","info":"Periksa di bawah mata, trisep, dan iga bawah.","options":[
      {"label":"Normal","value":"normal"},
      {"label":"Ringan","value":"mild"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Berat","value":"severe"}
    ]},
    {"name":"muscle_mass","label":"Kehilangan massa otot","type":"radio_cards","required":true,"default":"normal","info":"Periksa pelipis, klavikula, bahu, interoseus tangan, skapula, paha, dan betis.","options":[
      {"label":"Normal","value":"normal"},
      {"label":"Ringan","value":"mild"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Berat","value":"severe"}
    ]},
    {"name":"edema_ascites","label":"Edema / asites","type":"radio_cards","required":true,"default":"none","options":[
      {"label":"Tidak ada","value":"none"},
      {"label":"Ringan","value":"mild"},
      {"label":"Sedang","value":"moderate"},
      {"label":"Berat","value":"severe"}
    ]},
    {"name":"final_rating","label":"Penilaian akhir SGA","type":"radio_cards","required":true,"default":"A","options":[
      {"label":"A: gizi baik","value":"A"},
      {"label":"B: malnutrisi sedang / dicurigai","value":"B"},
      {"label":"C: malnutrisi berat","value":"C"}
    ]}
  ]',
  references_json = '[{"title":"Rumus","note":"Penilaian subjektif global: A gizi baik · B malnutrisi sedang · C malnutrisi berat"},{"title":"Sumber","note":"Detsky AS, dkk. JPEN 1987;11(1):8–13"}]'
WHERE slug = 'asesmen-sga';
