-- 021_update_keb_dewasa.sql
-- Samakan 10 metode & seluruh field kondisional Kebutuhan Gizi Dewasa persis dengan nutritools.id

UPDATE calculators
SET
  short_desc = 'Energi, protein, lemak, karbohidrat (Mifflin, Harris-Benedict, PERKENI, PNPK DM 2026, KDOQI, Penn State, dll.)',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":20,"max":400,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":100,"max":250,"step":0.1},
    {"name":"method","label":"Metode","type":"select","required":true,"default":"mifflin","options":[
      {"label":"Mifflin-St Jeor","value":"mifflin"},
      {"label":"Harris-Benedict","value":"harris_benedict"},
      {"label":"Katch-McArdle","value":"katch_mcardle"},
      {"label":"PERKENI (diabetes melitus)","value":"perkeni_dm"},
      {"label":"PNPK DM 2026 (diabetes melitus)","value":"pnpk_dm"},
      {"label":"KDOQI (penyakit ginjal kronik)","value":"kdoqi"},
      {"label":"Penn State (ventilator)","value":"penn_state"},
      {"label":"Ireton-Jones","value":"ireton_jones"},
      {"label":"Kalorimetri indirek","value":"kalorimetri"},
      {"label":"kkal/kg berat badan","value":"per_kg"}
    ]},
    {"name":"weight_mode","label":"Berat badan yang dipakai","type":"select","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"Aktual","value":"actual"},
      {"label":"Ideal (BBI)","value":"bbi"},
      {"label":"Adjusted","value":"adjusted"}
    ]},

    {"name":"body_fat_pct","label":"Persen lemak tubuh","type":"number","unit":"%","required":true,"min":2,"max":70,"step":0.1,"show_if":{"method":"katch_mcardle"}},

    {"name":"activity_factor","label":"Faktor aktivitas","type":"select","required":false,"default":1.2,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"katch_mcardle"}],"info":"Sedenter 1,2 · Ringan 1,375 · Moderat 1,55 · Sangat aktif 1,725 · Ekstra-aktif 1,9.","options":[
      {"label":"Sedenter 1,2","value":1.2},
      {"label":"Ringan 1,375","value":1.375},
      {"label":"Moderat 1,55","value":1.55},
      {"label":"Sangat aktif 1,725","value":1.725},
      {"label":"Ekstra-aktif 1,9","value":1.9}
    ]},
    {"name":"stress_factor","label":"Faktor stres","type":"select","required":false,"default":1.0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"katch_mcardle"},{"method":"pnpk_dm","pnpk_formula":"hb"},{"method":"kalorimetri"}],"info":"Tanpa stres 1,0 · Ringan 1,1 · Infeksi/pasca-bedah 1,2 · Sedang/bedah mayor 1,3 · Sepsis/trauma 1,4 · Luka bakar 1,5.","options":[
      {"label":"Tanpa stres 1,0","value":1.0},
      {"label":"Ringan 1,1","value":1.1},
      {"label":"Infeksi / pasca-bedah 1,2","value":1.2},
      {"label":"Sedang / bedah mayor 1,3","value":1.3},
      {"label":"Sepsis / trauma 1,4","value":1.4},
      {"label":"Luka bakar 1,5","value":1.5}
    ]},
    {"name":"target_kcal","label":"Target","type":"select","required":false,"default":0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"katch_mcardle"}],"options":[
      {"label":"Mempertahankan","value":0},
      {"label":"Surplus +300 kkal","value":300},
      {"label":"Surplus +500 kkal","value":500},
      {"label":"Defisit −300 kkal","value":-300},
      {"label":"Defisit −500 kkal","value":-500}
    ]},

    {"name":"perkeni_act_pct","label":"Aktivitas","type":"select","required":false,"default":0.10,"show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Istirahat +10%","value":0.10},
      {"label":"Ringan +20%","value":0.20},
      {"label":"Sedang +30%","value":0.30},
      {"label":"Berat +40%","value":0.40},
      {"label":"Sangat berat +50%","value":0.50}
    ]},
    {"name":"perkeni_stress_pct","label":"Stres metabolik","type":"select","required":false,"default":0,"show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Tidak ada","value":0},
      {"label":"+10%","value":0.10},
      {"label":"+20%","value":0.20},
      {"label":"+30%","value":0.30}
    ]},
    {"name":"perkeni_bb_corr","label":"Koreksi berat badan","type":"select","required":false,"default":"auto","show_if":{"method":"perkeni_dm"},"options":[
      {"label":"Otomatis (% BBI)","value":"auto"},
      {"label":"Kurus +30%","value":"0.30"},
      {"label":"Kurus +25%","value":"0.25"},
      {"label":"Kurus +20%","value":"0.20"},
      {"label":"Normal","value":"0"},
      {"label":"Gemuk −20%","value":"-0.20"},
      {"label":"Gemuk −25%","value":"-0.25"},
      {"label":"Gemuk −30%","value":"-0.30"}
    ]},

    {"name":"pnpk_formula","label":"Rumus PNPK 2026","type":"segmented","required":false,"default":"hb","show_if":{"method":"pnpk_dm"},"options":[
      {"label":"Harris-Benedict × FA × FS","value":"hb"},
      {"label":"Rumus praktis kkal/kg","value":"praktis"}
    ]},
    {"name":"pnpk_act_hb","label":"Aktivitas","type":"segmented","required":false,"default":1.3,"show_if":{"method":"pnpk_dm","pnpk_formula":"hb"},"options":[
      {"label":"Ringan 1,3","value":1.3},
      {"label":"Sedang 1,5","value":1.5},
      {"label":"Berat 1,7","value":1.7}
    ]},
    {"name":"pnpk_act_praktis","label":"Aktivitas","type":"segmented","required":false,"default":25,"show_if":{"method":"pnpk_dm","pnpk_formula":"praktis"},"options":[
      {"label":"Ringan 25–30","value":25},
      {"label":"Sedang 30–35","value":30},
      {"label":"Berat 35–40","value":35}
    ]},
    {"name":"pnpk_kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg (kosongkan = batas bawah) opsional","required":false,"min":15,"max":50,"step":1,"show_if":{"method":"pnpk_dm","pnpk_formula":"praktis"}},
    {"name":"pnpk_weight_loss","label":"Program penurunan BB","type":"segmented","required":false,"default":0,"show_if":{"method":"pnpk_dm"},"options":[
      {"label":"Tidak","value":0},
      {"label":"−500 kkal","value":-500},
      {"label":"−750 kkal","value":-750}
    ]},

    {"name":"nephropathy","label":"Nefropati diabetik","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},
    {"name":"hemodialysis","label":"Hemodialisis","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},

    {"name":"kdoqi_kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg (25–35)","required":true,"default":30,"min":15,"max":50,"step":1,"show_if":{"method":"kdoqi"}},
    {"name":"kdoqi_dialysis","label":"Dialisis","type":"segmented","required":false,"default":"no","show_if":{"method":"kdoqi"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"kdoqi_dm","label":"Dengan diabetes melitus","type":"segmented","required":false,"default":"no","show_if":{"method":"kdoqi"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"kdoqi_egfr","label":"Kategori eGFR","type":"segmented","required":false,"default":"g3_g5","show_if":{"method":"kdoqi"},"options":[{"label":"G3–G5","value":"g3_g5"},{"label":"G1–G2","value":"g1_g2"}]},

    {"name":"ve_l_min","label":"Ventilasi semenit (Ve)","type":"number","unit":"L/menit","required":true,"min":1,"max":35,"step":0.1,"show_if":{"method":"penn_state"}},
    {"name":"tmax_c","label":"Suhu maksimal 24 jam","type":"number","unit":"°C","required":true,"min":32,"max":43,"step":0.1,"show_if":{"method":"penn_state"}},

    {"name":"ij_breathing","label":"Pernapasan","type":"segmented","required":false,"default":"spontan","show_if":{"method":"ireton_jones"},"options":[
      {"label":"Spontan","value":"spontan"},
      {"label":"Ventilator","value":"ventilator"}
    ]},
    {"name":"ij_trauma","label":"Trauma","type":"segmented","required":false,"default":"no","show_if":{"method":"ireton_jones","ij_breathing":"ventilator"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"ij_burn","label":"Luka bakar","type":"segmented","required":false,"default":"no","show_if":{"method":"ireton_jones","ij_breathing":"ventilator"},"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},

    {"name":"ree_kcal","label":"Hasil kalorimetri indirek","type":"number","unit":"kkal/hari","required":true,"min":400,"max":6000,"step":10,"show_if":{"method":"kalorimetri"}},
    {"name":"ic_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"1,0","show_if":{"method":"kalorimetri"}},

    {"name":"kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg","required":true,"min":10,"max":60,"step":1,"show_if":{"method":"per_kg"}},
    {"name":"per_kg_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"mis. 1,2","show_if":{"method":"per_kg"}},
    {"name":"per_kg_sf","label":"Faktor stres","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. 1,3","show_if":{"method":"per_kg"}},

    {"name":"protein_mode","label":"Protein","type":"segmented","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"% energi","value":"pct"},
      {"label":"g/kg BB","value":"g_per_kg"}
    ]},
    {"name":"protein_value","label":"Nilai protein","type":"number","required":false,"min":0.4,"max":40,"step":0.1,"show_if":[{"protein_mode":"pct"},{"protein_mode":"g_per_kg"}]},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"% energi opsional","required":false,"min":10,"max":50,"step":1,"placeholder":"25"},
    {"name":"fluid_mode","label":"Cairan","type":"segmented","required":false,"default":"none","options":[
      {"label":"Tidak dihitung","value":"none"},
      {"label":"ml/kg BB","value":"ml_per_kg"},
      {"label":"1 ml/kkal","value":"ml_per_kcal"}
    ]}
  ]',
  references_json = '[
    {"title":"Mifflin-St Jeor (1990) & Harris-Benedict (1919)","note":"Energi = basal × faktor aktivitas × faktor stres ± target."},
    {"title":"Katch-McArdle","note":"Massa bebas lemak = BB × (1 − % lemak); Basal = 370 + (21,6 × LBM)."},
    {"title":"PERKENI 2024","note":"Basal 30 (L) / 25 (P) kkal/kg BBI + % aktivitas + % stres − koreksi usia ± koreksi BB (min 1200 L / 1000 P)."},
    {"title":"PNPK DM 2026 (Kepmenkes HK.01.07/MENKES/302/2026)","note":"Harris-Benedict × FA × FS atau rumus praktis 25–40 kkal/kg BB."},
    {"title":"KDOQI 2020 (PGK)","note":"25–35 kkal/kg; protein dialisis 1,2 g/kg, G1–G2/DM 0,8 g/kg, G3–G5 non-DM 0,6 g/kg."},
    {"title":"Penn State & Ireton-Jones","note":"Persamaan energi ICU/ventilator & napas spontan."},
    {"title":"IOM DRI (2005)","note":"Distribusi makronutrien protein, lemak, dan karbohidrat."}
  ]'
WHERE slug = 'keb-dewasa';
