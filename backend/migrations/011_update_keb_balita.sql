-- 011_update_keb_balita.sql
-- Samakan 10 metode & field dinamis (show_if) Kebutuhan Gizi Balita persis dengan nutritools.id

UPDATE calculators
SET
  short_desc = '0–59 bulan: EER, RDA usia tinggi, WHO, Schofield, anak obesitas (≥ 3 tahun), gizi buruk, prematur',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":0.5,"max":45,"step":0.1},
    {"name":"height_cm","label":"Panjang/tinggi badan","type":"number","unit":"cm","required":true,"min":35,"max":130,"step":0.1},
    {"name":"method","label":"Metode","type":"select","required":true,"default":"eer","options":[
      {"label":"EER (PERSAGI & ASDI 2025)","value":"eer"},
      {"label":"RDA usia tinggi","value":"rda_ha"},
      {"label":"WHO (sakit akut)","value":"who_akut"},
      {"label":"Schofield (sakit akut)","value":"schofield"},
      {"label":"Anak obesitas (TEE)","value":"obesitas_tee"},
      {"label":"Kondisi kronis (kkal/cm)","value":"kronis_cm"},
      {"label":"Gizi buruk","value":"gizi_buruk"},
      {"label":"Bayi prematur","value":"prematur"},
      {"label":"Kalorimetri indirek","value":"kalorimetri"},
      {"label":"kkal/kg berat badan","value":"per_kg"}
    ]},

    {"name":"gagal_tumbuh","label":"Gagal tumbuh: pakai usia tinggi & BB ideal","type":"segmented","required":false,"default":"no","show_if":{"method":"eer"},"options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},
    {"name":"disease_factor","label":"Faktor penyakit","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. fibrosis kistik 1.3–1.5","show_if":{"method":"eer"}},
    {"name":"rda_kcal_per_kg","label":"kkal/kg BB ideal","type":"number","unit":"kosongkan = sesuai usia tinggi opsional","required":false,"min":20,"max":160,"step":1,"show_if":{"method":"rda_ha"}},

    {"name":"activity_factor","label":"Faktor aktivitas","type":"segmented","required":false,"default":1.0,"show_if":[{"method":"who_akut"},{"method":"schofield"}],"info":"1,0: tirah baring total | 1,1: tirah baring tetapi bisa bergerak di tempat tidur | 1,2: bisa berjalan (rawat inap) | 1,3: aktivitas normal","options":[
      {"label":"1,0","value":1.0},
      {"label":"1,1","value":1.1},
      {"label":"1,2","value":1.2},
      {"label":"1,3","value":1.3}
    ]},
    {"name":"stress_factor","label":"Faktor stres","type":"select","required":false,"default":1.0,"show_if":[{"method":"who_akut"},{"method":"schofield"},{"method":"kalorimetri"}],"options":[
      {"label":"Tanpa stres 1,0","value":1.0},
      {"label":"Starvasi 0,7–0,85 (0,8)","value":0.8},
      {"label":"Operasi 1,05–1,5 (1,2)","value":1.2},
      {"label":"Sepsis 1,2–1,6 (1,4)","value":1.4},
      {"label":"Cedera kepala tertutup 1,3","value":1.3},
      {"label":"Trauma 1,1–1,8 (1,5)","value":1.5},
      {"label":"Gagal tumbuh 1,5–2,0 (1,75)","value":1.75},
      {"label":"Luka bakar 1,5–2,5 (2,0)","value":2.0}
    ]},

    {"name":"pa_level","label":"Aktivitas fisik (koefisien PA IOM 2005)","type":"segmented","required":false,"default":"sedentary","show_if":{"method":"obesitas_tee"},"options":[
      {"label":"Sangat ringan 1,00","value":"sedentary"},
      {"label":"Ringan 1,12","value":"low"},
      {"label":"Aktif 1,24","value":"active"},
      {"label":"Sangat aktif 1,45","value":"very_active"}
    ]},
    {"name":"energy_deficit","label":"Defisit energi","type":"number","unit":"kkal opsional","required":false,"default":0,"min":0,"max":1000,"step":50,"show_if":{"method":"obesitas_tee"}},

    {"name":"kcal_per_cm","label":"Kondisi","type":"select","required":false,"default":16.1,"show_if":{"method":"kronis_cm"},"options":[
      {"label":"Down syndrome, laki-laki 5–11 th · 16,1 kkal/cm","value":16.1},
      {"label":"Down syndrome, perempuan 5–11 th · 14,3 kkal/cm","value":14.3},
      {"label":"Spina bifida > 8 th, menjaga BB (9–11) · 10 kkal/cm","value":10},
      {"label":"Spina bifida > 8 th, mencegah kenaikan BB · 7 kkal/cm","value":7},
      {"label":"Prader-Willi, menjaga pertumbuhan (10–11) · 10,5 kkal/cm","value":10.5},
      {"label":"Prader-Willi, penurunan BB lambat · 8,5 kkal/cm","value":8.5},
      {"label":"Cerebral palsy ambulatori 5–12 th · 13,9 kkal/cm","value":13.9},
      {"label":"Cerebral palsy non-ambulatori 5–12 th · 11,1 kkal/cm","value":11.1},
      {"label":"Cerebral palsy, aktivitas terbatas · 10 kkal/cm","value":10},
      {"label":"Cerebral palsy, aktivitas rendah–sedang · 15 kkal/cm","value":15}
    ]},

    {"name":"gb_phase","label":"Fase","type":"segmented","required":false,"default":"stabilisasi","show_if":{"method":"gizi_buruk"},"options":[
      {"label":"Stabilisasi","value":"stabilisasi"},
      {"label":"Transisi","value":"transisi"},
      {"label":"Rehabilitasi","value":"rehabilitasi"}
    ]},
    {"name":"gb_kcal_per_kg","label":"kkal/kg","type":"number","unit":"opsional","required":false,"min":50,"max":250,"step":5,"placeholder":"otomatis","show_if":{"method":"gizi_buruk"}},

    {"name":"prematur_route","label":"Nutrisi","type":"segmented","required":false,"default":"enteral","show_if":{"method":"prematur"},"options":[
      {"label":"Parenteral","value":"parenteral"},
      {"label":"Enteral","value":"enteral"}
    ]},
    {"name":"prematur_kcal_per_kg","label":"kkal/kg","type":"number","required":false,"min":60,"max":160,"step":5,"placeholder":"110–135","show_if":{"method":"prematur"}},

    {"name":"ree_kcal","label":"Hasil kalorimetri indirek","type":"number","unit":"kkal/hari","required":true,"min":100,"max":4000,"step":10,"show_if":{"method":"kalorimetri"}},
    {"name":"ic_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"1,0","show_if":{"method":"kalorimetri"}},

    {"name":"kcal_per_kg","label":"Energi","type":"number","unit":"kkal/kg","required":true,"min":30,"max":250,"step":5,"show_if":{"method":"per_kg"}},
    {"name":"per_kg_af","label":"Faktor aktivitas","type":"number","unit":"opsional","required":false,"min":0.8,"max":2.5,"step":0.05,"placeholder":"mis. 1,2","show_if":{"method":"per_kg"}},
    {"name":"per_kg_sf","label":"Faktor stres","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. 1,3","show_if":{"method":"per_kg"}},

    {"name":"protein_mode","label":"Protein","type":"segmented","required":false,"default":"auto","options":[
      {"label":"Otomatis","value":"auto"},
      {"label":"% energi","value":"pct"},
      {"label":"g/kg BB","value":"g_per_kg"}
    ]},
    {"name":"protein_value","label":"Nilai protein","type":"number","required":false,"min":0.4,"max":40,"step":0.1,"show_if":[{"protein_mode":"pct"},{"protein_mode":"g_per_kg"}]},
    {"name":"fat_pct","label":"Lemak","type":"number","unit":"% energi opsional","required":false,"min":15,"max":55,"step":1,"placeholder":"otomatis"},
    {"name":"fluid_mode","label":"Cairan","type":"segmented","required":false,"default":"none","options":[
      {"label":"Tidak dihitung","value":"none"},
      {"label":"Hitung","value":"calc"}
    ]}
  ]',
  references_json = '[
    {"title":"PERSAGI & ASDI (2025) / IOM DRI","note":"Estimated Energy Requirement (EER) dan TEE anak obesitas (≥3 tahun)."},
    {"title":"WHO/FAO/UNU (1985) & Schofield (1985)","note":"BMR balita untuk kondisi sakit akut."},
    {"title":"WHO Child Growth Standards 2006","note":"Usia tinggi (Height-Age) & BBI otomatis pada gagal tumbuh / RDA usia tinggi."},
    {"title":"Kemenkes RI / WHO","note":"Tata laksana gizi buruk fase stabilisasi, transisi, dan rehabilitasi."}
  ]'
WHERE slug = 'keb-balita';
