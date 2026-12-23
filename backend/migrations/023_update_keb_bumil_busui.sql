-- 023_update_keb_bumil_busui.sql
-- Samakan Kebutuhan Gizi Ibu Hamil & Menyusui (Status + 5 Metode) persis dengan nutritools.id

UPDATE calculators
SET
  short_desc = 'Kebutuhan dasar + tambahan AKG 2019 sesuai trimester atau masa menyusui',
  form_schema_json = '[
    {"name":"status","label":"Status","type":"segmented","required":true,"default":"hamil","options":[
      {"label":"Hamil","value":"hamil"},
      {"label":"Menyusui 0–6 bulan","value":"busui_0_6"},
      {"label":"Menyusui 7–12 bulan","value":"busui_7_12"}
    ]},
    {"name":"gest_age_wk","label":"Usia kehamilan","type":"number","unit":"minggu","required":true,"min":1,"max":44,"step":1,"show_if":{"status":"hamil"}},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":15,"max":55,"step":1},
    {"name":"weight_kg","label":"Berat badan sekarang","type":"number","unit":"kg","required":true,"min":25,"max":250,"step":0.1},
    {"name":"pre_weight_kg","label":"Berat badan sebelum hamil","type":"number","unit":"kg","required":true,"min":25,"max":250,"step":0.1,"show_if":{"status":"hamil"}},
    {"name":"pre_weight_kg_opt","label":"Berat badan sebelum hamil","type":"number","unit":"kg opsional","required":false,"min":25,"max":250,"step":0.1,"show_if":[{"status":"busui_0_6"},{"status":"busui_7_12"}]},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":120,"max":210,"step":0.1},

    {"name":"method","label":"Metode","type":"select","required":true,"default":"mifflin","options":[
      {"label":"Mifflin-St Jeor","value":"mifflin"},
      {"label":"Harris-Benedict","value":"harris_benedict"},
      {"label":"PERKENI (diabetes melitus)","value":"perkeni_dm"},
      {"label":"PNPK DM 2026 (diabetes melitus)","value":"pnpk_dm"},
      {"label":"kkal/kg berat badan","value":"per_kg"}
    ]},

    {"name":"activity_factor","label":"Faktor aktivitas","type":"select","required":false,"default":1.2,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"}],"info":"Sedenter 1,2 · Ringan 1,375 · Moderat 1,55 · Sangat aktif 1,725 · Ekstra-aktif 1,9.","options":[
      {"label":"Sedenter 1,2","value":1.2},
      {"label":"Ringan 1,375","value":1.375},
      {"label":"Moderat 1,55","value":1.55},
      {"label":"Sangat aktif 1,725","value":1.725},
      {"label":"Ekstra-aktif 1,9","value":1.9}
    ]},
    {"name":"stress_factor","label":"Faktor stres","type":"select","required":false,"default":1.0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"},{"method":"pnpk_dm","pnpk_formula":"hb"}],"info":"Tanpa stres 1,0 · Ringan 1,1 · Infeksi/pasca-bedah 1,2 · Sedang/bedah mayor 1,3 · Sepsis/trauma 1,4 · Luka bakar 1,5.","options":[
      {"label":"Tanpa stres 1,0","value":1.0},
      {"label":"Ringan 1,1","value":1.1},
      {"label":"Infeksi / pasca-bedah 1,2","value":1.2},
      {"label":"Sedang / bedah mayor 1,3","value":1.3},
      {"label":"Sepsis / trauma 1,4","value":1.4},
      {"label":"Luka bakar 1,5","value":1.5}
    ]},
    {"name":"target_kcal","label":"Target","type":"select","required":false,"default":0,"show_if":[{"method":"mifflin"},{"method":"harris_benedict"}],"options":[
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

    {"name":"nephropathy","label":"Nefropati diabetik","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"hemodialysis","label":"Hemodialisis","type":"segmented","required":false,"default":"no","show_if":[{"method":"perkeni_dm"},{"method":"pnpk_dm"}],"options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},

    {"name":"kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg","required":true,"min":10,"max":60,"step":1,"show_if":{"method":"per_kg"}},
    {"name":"per_kg_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"mis. 1,2","show_if":{"method":"per_kg"}},
    {"name":"per_kg_sf","label":"Faktor stres","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. 1,3","show_if":{"method":"per_kg"}},

    {"name":"protein_mode","label":"Protein","type":"segmented","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"% energi","value":"pct"},
      {"label":"g/kg BB","value":"g_per_kg"}
    ]},
    {"name":"protein_value","label":"Nilai protein","type":"number","required":false,"min":0.4,"max":40,"step":0.1,"show_if":[{"protein_mode":"pct"},{"protein_mode":"g_per_kg"}]},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"% energi opsional","required":false,"min":10,"max":50,"step":1,"placeholder":"25"}
  ]',
  references_json = '[
    {"title":"Hamil","note":"Berat badan dasar = BB sebelum hamil (otomatis)."},
    {"title":"Tambahan AKG 2019","note":"T1: +180 kkal, P +1 g, L +2,3 g, KH +25 g · T2: +300 kkal, P +10 g, L +2,3 g, KH +40 g · T3: +300 kkal, P +30 g, L +2,3 g, KH +40 g · Menyusui 0–6 bln: +330 kkal, P +20 g, L +2,2 g, KH +45 g · Menyusui 7–12 bln: +400 kkal, P +15 g, L +2,2 g, KH +55 g."},
    {"title":"Sumber","note":"Permenkes RI No. 28 Tahun 2019 tentang AKG; Mifflin MD dkk. (1990); PERKENI 2024."}
  ]'
WHERE slug = 'keb-bumil-busui';
