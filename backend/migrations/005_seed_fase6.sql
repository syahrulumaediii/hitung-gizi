-- 005_seed_fase6.sql
-- Seeder Fase 6: 15 kalkulator baru (total 37 dari 44)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'lila-persen-lemak', 'LILA & Persen Lemak Tubuh', 'antropometri',
  'Hitung % LILA dan estimasi % lemak tubuh (Durnin-Womersley 4 lipatan + Siri).', 'ruler', TRUE, 6,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":17,"max":100,"step":1},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm","required":true,"min":10,"max":70,"step":0.1},
    {"name":"biceps_mm","label":"Lipatan Biseps (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5},
    {"name":"triceps_mm","label":"Lipatan Triseps (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5},
    {"name":"subscap_mm","label":"Lipatan Subskapula (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5},
    {"name":"suprailiac_mm","label":"Lipatan Suprailiaka (opsional)","type":"number","unit":"mm","required":false,"min":0,"max":80,"step":0.5}
  ]',
  '[{"title":"Durnin & Womersley (1974) + Siri (1956)","note":"Estimasi % lemak tubuh dari 4 lipatan kulit."}]'
),
(
  'estimasi-bb', 'Estimasi Berat Badan', 'antropometri',
  'Estimasi berat badan pasien bedridden dari tinggi lutut & LiLA (Chumlea 1988).', 'scale', TRUE, 7,
  '[
    {"name":"gender","label":"Jenis Kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"knee_height_cm","label":"Tinggi Lutut","type":"number","unit":"cm","required":true,"min":30,"max":80,"step":0.1},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm","required":true,"min":10,"max":70,"step":0.1}
  ]',
  '[{"title":"Chumlea WC et al. (1988)","note":"Estimasi BB dewasa/lansia non-ambulatory."}]'
),
(
  'sg-ibu-hamil', 'Status Gizi Ibu Hamil', 'antropometri',
  'Evaluasi IMT pra-hamil, risiko KEK (LiLA <23.5 cm), dan target kenaikan BB IOM 2009.', 'heart', TRUE, 8,
  '[
    {"name":"pre_weight_kg","label":"BB Pra-hamil","type":"number","unit":"kg","required":true,"min":25,"max":250,"step":0.1},
    {"name":"current_weight_kg","label":"BB Saat Ini","type":"number","unit":"kg","required":true,"min":25,"max":280,"step":0.1},
    {"name":"height_cm","label":"Tinggi Badan","type":"number","unit":"cm","required":true,"min":120,"max":220,"step":0.1},
    {"name":"gest_age_wk","label":"Usia Kehamilan","type":"number","unit":"minggu","required":true,"min":1,"max":44,"step":1},
    {"name":"lila_cm","label":"LiLA","type":"number","unit":"cm","required":true,"min":12,"max":60,"step":0.1}
  ]',
  '[{"title":"IOM (2009) & Kemenkes RI","note":"Batas LiLA KEK <23.5 cm dan kurva kenaikan BB kehamilan."}]'
),
(
  'keb-bumil-busui', 'Kebutuhan Gizi Ibu Hamil & Menyusui', 'kebutuhan',
  'Hitung kebutuhan energi, makro, dan cairan bumil/busui sesuai tambahan AKG 2019.', 'heart', TRUE, 3,
  '[
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":15,"max":55,"step":1},
    {"name":"weight_kg","label":"BB Pra-hamil / Saat Ini","type":"number","unit":"kg","required":true,"min":30,"max":200,"step":0.1},
    {"name":"height_cm","label":"Tinggi Badan","type":"number","unit":"cm","required":true,"min":120,"max":210,"step":0.1},
    {"name":"activity_factor","label":"Faktor Aktivitas","type":"select","required":false,"default":1.375,"options":[{"label":"Sedenter (1.2)","value":1.2},{"label":"Ringan (1.375)","value":1.375},{"label":"Sedang (1.55)","value":1.55},{"label":"Berat (1.725)","value":1.725}]},
    {"name":"phase","label":"Fase","type":"select","required":true,"default":"hamil_t1","options":[{"label":"Hamil Trimester 1 (+180 kkal)","value":"hamil_t1"},{"label":"Hamil Trimester 2 (+300 kkal)","value":"hamil_t2"},{"label":"Hamil Trimester 3 (+300 kkal)","value":"hamil_t3"},{"label":"Menyusui 0–6 bln (+330 kkal)","value":"busui_0_6"},{"label":"Menyusui 7–12 bln (+400 kkal)","value":"busui_7_12"}]}
  ]',
  '[{"title":"AKG 2019 (Permenkes No. 28/2019)","note":"Tambahan energi, protein, dan cairan bumil/busui."}]'
),
(
  'skrining-pnrs', 'PNRS (Anak)', 'skrining',
  'Pediatric Nutritional Risk Score berdasarkan asupan, nyeri, dan patologi.', 'baby', TRUE, 11,
  '[
    {"name":"food_intake","label":"Asupan makan <50% kebutuhan?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"pain","label":"Adanya nyeri bermakna?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"pathology","label":"Tingkat keparahan patologi","type":"select","required":true,"default":"mild","options":[{"label":"Ringan (0)","value":"mild"},{"label":"Sedang (1)","value":"moderate"},{"label":"Berat (3)","value":"severe"}]}
  ]',
  '[{"title":"Sermet-Gaudelus I et al. (2000)","note":"Skor 0 rendah, 1–2 sedang, ≥3 risiko tinggi."}]'
),
(
  'skrining-scan', 'SCAN (Anak Onkologi)', 'skrining',
  'Screening Tool for Childhood Cancer untuk pasien onkologi pediatrik.', 'shield', TRUE, 12,
  '[
    {"name":"high_risk_cancer","label":"Jenis kanker berisiko tinggi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"intensive_tx","label":"Sedang terapi intensif?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"gi_symptoms","label":"Ada gejala GI (mual/muntah/diare)?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"poor_intake","label":"Asupan makan turun 1 minggu terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"weight_loss","label":"Penurunan BB 1 bulan terakhir?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]},
    {"name":"undernutrition_signs","label":"Tampak tanda fisik kurang gizi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (2)","value":"yes"}]}
  ]',
  '[{"title":"Murphy AJ et al. (2016)","note":"Skor ≥3 perlu rujukan dietisien onkologi."}]'
),
(
  'skrining-nrs2002', 'NRS 2002 (Dewasa)', 'skrining',
  'ESPEN Nutritional Risk Screening 2002 termasuk penyesuaian usia ≥70 tahun.', 'clipboard-check', TRUE, 13,
  '[
    {"name":"nutrition_status","label":"Gangguan status gizi","type":"select","required":true,"default":"normal","options":[{"label":"Normal (0)","value":"normal"},{"label":"Ringan: turun >5%/3 bln atau asupan 50–75% (1)","value":"mild"},{"label":"Sedang: turun >5%/2 bln atau IMT 18.5–20.5 (2)","value":"moderate"},{"label":"Berat: turun >5%/1 bln atau IMT <18.5 (3)","value":"severe"}]},
    {"name":"disease_severity","label":"Tingkat keparahan penyakit","type":"select","required":true,"default":"normal","options":[{"label":"Normal (0)","value":"normal"},{"label":"Ringan: kronik stabil/fraktur pinggul (1)","value":"mild"},{"label":"Sedang: bedah mayor/stroke/pneumonia berat (2)","value":"moderate"},{"label":"Berat: cedera kepala/ICU APACHE >10 (3)","value":"severe"}]},
    {"name":"age_70_plus","label":"Usia ≥70 tahun?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (+1)","value":"yes"}]}
  ]',
  '[{"title":"Kondrup J et al. (2003)","note":"Skor ≥3 menandakan berisiko malnutrisi."}]'
),
(
  'skrining-mna', 'MNA Full (Lansia)', 'skrining',
  'Mini Nutritional Assessment lengkap (skor 0–30) untuk asesmen gizi lansia.', 'heart-pulse', TRUE, 14,
  '[
    {"name":"mna_sf_score","label":"Skor MNA-SF","type":"select","required":true,"default":"12_14","options":[{"label":"0–7 (Malnutrisi)","value":"0_7"},{"label":"8–11 (Risiko)","value":"8_11"},{"label":"12–14 (Normal)","value":"12_14"}]},
    {"name":"independent","label":"Tinggal mandiri?","type":"segmented","required":true,"default":"yes","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"meds_gt3","label":"Konsumsi >3 obat resep/hari?","type":"segmented","required":true,"default":"no","options":[{"label":"Ya (0)","value":"yes"},{"label":"Tidak (1)","value":"no"}]},
    {"name":"pressure_sore","label":"Ada luka tekan/ulkus kulit?","type":"segmented","required":true,"default":"no","options":[{"label":"Ya (0)","value":"yes"},{"label":"Tidak (1)","value":"no"}]},
    {"name":"full_meals","label":"Makan lengkap/hari","type":"segmented","required":true,"default":"3","options":[{"label":"1x (0)","value":"1"},{"label":"2x (1)","value":"2"},{"label":"3x (2)","value":"3"}]},
    {"name":"protein_intake","label":"Asupan protein harian","type":"segmented","required":true,"default":"high","options":[{"label":"Rendah (0)","value":"low"},{"label":"Sedang (1)","value":"mid"},{"label":"Tinggi (2)","value":"high"}]},
    {"name":"fruit_veg","label":"≥2 porsi buah/sayur per hari?","type":"segmented","required":true,"default":"yes","options":[{"label":"Tidak (0)","value":"no"},{"label":"Ya (1)","value":"yes"}]},
    {"name":"fluid","label":"Asupan cairan harian","type":"segmented","required":true,"default":"gt_5","options":[{"label":"<3 gelas (0)","value":"lt_3"},{"label":"3–5 gelas (1)","value":"3_5"},{"label":">5 gelas (2)","value":"gt_5"}]},
    {"name":"feeding_mode","label":"Cara makan","type":"segmented","required":true,"default":"self","options":[{"label":"Dibantu (0)","value":"assisted"},{"label":"Sendiri sulit (1)","value":"self_diff"},{"label":"Mandiri (2)","value":"self"}]},
    {"name":"self_nutrition","label":"Persepsi status gizi","type":"segmented","required":true,"default":"good","options":[{"label":"Kurang (0)","value":"malnourished"},{"label":"Tidak tahu (1)","value":"unsure"},{"label":"Baik (2)","value":"good"}]},
    {"name":"self_health","label":"Kesehatan dibanding sebaya","type":"segmented","required":true,"default":"better","options":[{"label":"Lebih buruk (0)","value":"worse"},{"label":"Sama (1)","value":"same"},{"label":"Lebih baik (2)","value":"better"}]}
  ]',
  '[{"title":"Guigoz Y et al. (1994)","note":"Skor ≥24 normal, 17–23 risiko, <17 malnutrisi."}]'
),
(
  'asesmen-sga', 'SGA (Dewasa)', 'skrining',
  'Subjective Global Assessment (rating A, B, C) berdasarkan riwayat & pemeriksaan fisik.', 'clipboard-list', TRUE, 15,
  '[
    {"name":"weight_change","label":"Perubahan BB","type":"segmented","required":true,"default":"A","options":[{"label":"A (Stabil)","value":"A"},{"label":"B (Sedang)","value":"B"},{"label":"C (Berat)","value":"C"}]},
    {"name":"diet_intake","label":"Asupan makan","type":"segmented","required":true,"default":"A","options":[{"label":"A (Normal)","value":"A"},{"label":"B (Kurang)","value":"B"},{"label":"C (Sangat kurang)","value":"C"}]},
    {"name":"gi_symptoms","label":"Gejala GI >2 minggu","type":"segmented","required":true,"default":"A","options":[{"label":"A (Tidak ada)","value":"A"},{"label":"B (Ringan/sedang)","value":"B"},{"label":"C (Berat)","value":"C"}]},
    {"name":"functional_cap","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"A","options":[{"label":"A (Normal)","value":"A"},{"label":"B (Menurun)","value":"B"},{"label":"C (Bedridden)","value":"C"}]},
    {"name":"physical_exam","label":"Pemeriksaan fisik","type":"segmented","required":true,"default":"A","options":[{"label":"A (Normal)","value":"A"},{"label":"B (Defisit ringan)","value":"B"},{"label":"C (Wasting berat)","value":"C"}]}
  ]',
  '[{"title":"Detsky AS et al. (1987)","note":"Asesmen global subjektif dewasa."}]'
),
(
  'asesmen-sga-7', 'SGA 7-Poin (Ginjal)', 'skrining',
  'Asesmen SGA 7-poin khusus pasien penyakit ginjal kronik (CKD/HD).', 'activity', TRUE, 16,
  '[
    {"name":"weight","label":"Riwayat BB","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"intake","label":"Asupan makan","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"gi","label":"Gejala GI","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"func","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"fat","label":"Cadangan lemak","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]},
    {"name":"muscle","label":"Massa otot","type":"segmented","required":true,"default":"7","options":[{"label":"1","value":"1"},{"label":"3","value":"3"},{"label":"5","value":"5"},{"label":"7","value":"7"}]}
  ]',
  '[{"title":"CANUSA / Steiber AL et al. (2007)","note":"Skor 6–17 berat, 18–32 ringan-sedang, 33–42 baik."}]'
),
(
  'asesmen-mis', 'MIS (Ginjal/HD)', 'skrining',
  'Malnutrition-Inflammation Score (0–30) khusus pasien hemodialisis.', 'activity', TRUE, 17,
  '[
    {"name":"dry_weight","label":"Perubahan BB kering","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"diet","label":"Asupan makan","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"gi","label":"Gejala GI","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"functional","label":"Kapasitas fungsional","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"comorb","label":"Komorbiditas & lama HD","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"fat","label":"Cadangan lemak","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"muscle","label":"Wasting otot","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"bmi","label":"IMT","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"albumin","label":"Albumin serum","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"tibc","label":"TIBC","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]}
  ]',
  '[{"title":"Kalantar-Zadeh K et al. (2001)","note":"Skor 0–5 normal, 6–10 sedang, ≥11 risiko tinggi."}]'
),
(
  'skrining-pg-sga-sf', 'PG-SGA SF (Kanker)', 'skrining',
  'Patient-Generated SGA Short Form (Box 1–4) untuk pasien onkologi.', 'clipboard-check', TRUE, 18,
  '[
    {"name":"box1_weight","label":"Kotak 1: Penurunan BB","type":"select","required":true,"default":"0","options":[{"label":"0 poin","value":"0"},{"label":"1 poin","value":"1"},{"label":"2 poin","value":"2"},{"label":"3 poin","value":"3"},{"label":"4 poin","value":"4"}]},
    {"name":"box2_intake","label":"Kotak 2: Asupan makan","type":"select","required":true,"default":"0","options":[{"label":"0 poin","value":"0"},{"label":"1 poin","value":"1"},{"label":"2 poin","value":"2"},{"label":"3 poin","value":"3"},{"label":"4 poin","value":"4"}]},
    {"name":"box3_symptoms","label":"Kotak 3: Gejala nutrisi","type":"select","required":true,"default":"0","options":[{"label":"Tidak ada (0)","value":"0"},{"label":"Ringan (1)","value":"1"},{"label":"Sedang (2)","value":"2"},{"label":"Banyak (3)","value":"3"},{"label":"Berat (6)","value":"6"}]},
    {"name":"box4_activity","label":"Kotak 4: Aktivitas & fungsi","type":"select","required":true,"default":"0","options":[{"label":"Normal (0)","value":"0"},{"label":"Ringan (1)","value":"1"},{"label":"Sedang (2)","value":"2"},{"label":"Berat (3)","value":"3"}]}
  ]',
  '[{"title":"Ottery FD / Pt-Global","note":"Triase intervensi gizi pasien kanker."}]'
),
(
  'asesmen-pg-sga', 'PG-SGA Full (Kanker)', 'skrining',
  'Skor lengkap PG-SGA (pasien + worksheet klinis) dan rekomendasi triase.', 'clipboard-list', TRUE, 19,
  '[
    {"name":"sf_score","label":"Total Skor Box 1–4","type":"select","required":true,"default":"0_1","options":[{"label":"0–1 poin","value":"0_1"},{"label":"2–3 poin","value":"2_3"},{"label":"4–8 poin","value":"4_8"},{"label":"≥9 poin","value":"9_plus"}]},
    {"name":"disease","label":"Worksheet 2: Penyakit & usia","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"metabolic","label":"Worksheet 3: Stres metabolik","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]},
    {"name":"physical","label":"Worksheet 4: Pemeriksaan fisik","type":"segmented","required":true,"default":"0","options":[{"label":"0","value":"0"},{"label":"1","value":"1"},{"label":"2","value":"2"},{"label":"3","value":"3"}]}
  ]',
  '[{"title":"Bauer J et al. (2002)","note":"Skor ≥9 menandakan kebutuhan kritis intervensi gizi."}]'
),
(
  'asesmen-glim', 'GLIM (Dewasa)', 'skrining',
  'Diagnosis malnutrisi dewasa berdasarkan kriteria fenotipik + etiologi GLIM 2019.', 'check-square', TRUE, 20,
  '[
    {"name":"pheno_weight","label":"Fenotipik: Penurunan BB","type":"segmented","required":true,"default":"none","options":[{"label":"Tidak","value":"none"},{"label":"Sedang","value":"moderate"},{"label":"Berat","value":"severe"}]},
    {"name":"pheno_bmi","label":"Fenotipik: IMT rendah","type":"segmented","required":true,"default":"none","options":[{"label":"Tidak","value":"none"},{"label":"Sedang","value":"moderate"},{"label":"Berat","value":"severe"}]},
    {"name":"pheno_muscle","label":"Fenotipik: Penurunan massa otot","type":"segmented","required":true,"default":"none","options":[{"label":"Tidak","value":"none"},{"label":"Sedang","value":"moderate"},{"label":"Berat","value":"severe"}]},
    {"name":"etio_intake","label":"Etiologi: Asupan makan turun / malabsorpsi?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]},
    {"name":"etio_inflam","label":"Etiologi: Inflamasi / beban penyakit?","type":"segmented","required":true,"default":"no","options":[{"label":"Tidak","value":"no"},{"label":"Ya","value":"yes"}]}
  ]',
  '[{"title":"Cederholm T et al. (2019)","note":"Diagnosis malnutrisi wajib minimal 1 kriteria fenotipik + 1 etiologi."}]'
),
(
  'porsi-penukar-dbmp', 'Porsi Penukar (DBMP)', 'asupan',
  'Hitung total energi, protein, lemak, dan KH dari satuan penukar DBMP Kemenkes.', 'utensils', TRUE, 2,
  '[
    {"name":"kh","label":"Sumber Karbohidrat (175 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"hewani_rendah","label":"Hewani Rendah Lemak (50 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"hewani_sedang","label":"Hewani Sedang Lemak (75 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"hewani_tinggi","label":"Hewani Tinggi Lemak (150 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"nabati","label":"Protein Nabati (75 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"sayur_b","label":"Sayuran Gol. B (25 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"buah","label":"Buah & Gula (50 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"susu_rendah","label":"Susu Rendah Lemak (125 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5},
    {"name":"minyak","label":"Minyak / Lemak (50 kkal)","type":"number","unit":"porsi","required":false,"default":0,"min":0,"max":30,"step":0.5}
  ]',
  '[{"title":"DBMP Kemenkes RI / AsDI","note":"Daftar Bahan Makanan Penukar standar Indonesia."}]'
)
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  category = VALUES(category),
  short_desc = VALUES(short_desc),
  icon_name = VALUES(icon_name),
  is_active = VALUES(is_active),
  sort_order = VALUES(sort_order),
  form_schema_json = VALUES(form_schema_json),
  references_json = VALUES(references_json);
