-- 008_seed_fase7.sql
-- Seeder Fase 7: keb-balita, keb-anak-remaja (AKG 2019), resep-enteral-blender (total 40/44)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'keb-balita',
  'Kebutuhan Gizi Balita',
  'kebutuhan',
  'Kebutuhan energi, makro, dan cairan bayi & balita (AKG 2019)',
  'baby', TRUE, 2,
  '[
    {"name":"age_group","label":"Kelompok umur","type":"select","required":true,"default":"1_3_thn","options":[
      {"label":"0–5 bulan (ASI eksklusif)","value":"0_5_bln"},
      {"label":"6–11 bulan","value":"6_11_bln"},
      {"label":"1–3 tahun","value":"1_3_thn"},
      {"label":"4–6 tahun","value":"4_6_thn"}
    ]},
    {"name":"calc_mode","label":"Dasar perhitungan","type":"segmented","required":true,"default":"akg","options":[
      {"label":"AKG 2019 standar","value":"akg"},
      {"label":"Disesuaikan BB aktual","value":"by_weight"}
    ]},
    {"name":"weight_kg","label":"Berat badan aktual","type":"number","unit":"kg","required":true,"min":1,"max":50,"step":0.1,"show_if":{"calc_mode":"by_weight"},"hint":"Kebutuhan diskalakan proporsional terhadap BB standar AKG 2019."}
  ]',
  '[{"title":"AKG 2019 (Permenkes RI No. 28 Tahun 2019)","note":"Angka Kecukupan Gizi bayi dan balita Indonesia (0–6 tahun)."}]'
),
(
  'keb-anak-remaja',
  'Kebutuhan Gizi Anak & Remaja',
  'kebutuhan',
  'Kebutuhan energi, makro, dan cairan anak & remaja (AKG 2019)',
  'users', TRUE, 3,
  '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"age_group","label":"Kelompok umur","type":"select","required":true,"default":"10_12_thn","options":[
      {"label":"4–6 tahun","value":"4_6_thn"},
      {"label":"7–9 tahun","value":"7_9_thn"},
      {"label":"10–12 tahun","value":"10_12_thn"},
      {"label":"13–15 tahun","value":"13_15_thn"},
      {"label":"16–18 tahun","value":"16_18_thn"}
    ]},
    {"name":"calc_mode","label":"Dasar perhitungan","type":"segmented","required":true,"default":"akg","options":[
      {"label":"AKG 2019 standar","value":"akg"},
      {"label":"Disesuaikan BB aktual","value":"by_weight"}
    ]},
    {"name":"weight_kg","label":"Berat badan aktual","type":"number","unit":"kg","required":true,"min":10,"max":150,"step":0.1,"show_if":{"calc_mode":"by_weight"},"hint":"Kebutuhan diskalakan proporsional terhadap BB standar AKG 2019."}
  ]',
  '[{"title":"AKG 2019 (Permenkes RI No. 28 Tahun 2019)","note":"Angka Kecukupan Gizi anak dan remaja (dibedakan jenis kelamin mulai usia 10 tahun)."}]'
),
(
  'resep-enteral-blender',
  'Resep Formula Enteral (Blender)',
  'menu',
  'Susun resep bahan segar formula enteral blenderized otomatis',
  'blend', TRUE, 2,
  '[
    {"name":"profile","label":"Profil formula","type":"segmented","required":true,"default":"standar","options":[
      {"label":"Standar","value":"standar"},
      {"label":"Tinggi Protein","value":"tinggi_protein"},
      {"label":"Rendah Lemak","value":"rendah_lemak"}
    ]},
    {"name":"target_kcal","label":"Target energi total","type":"number","unit":"kkal","required":true,"default":1500,"min":300,"max":4000,"step":50},
    {"name":"total_volume_ml","label":"Total volume cairan","type":"number","unit":"mL","required":true,"default":1500,"min":200,"max":4000,"step":50},
    {"name":"feeds_per_day","label":"Frekuensi pemberian","type":"number","unit":"×/hari","required":false,"default":6,"min":1,"max":24,"step":1}
  ]',
  '[{"title":"Formulasi Makanan Cair Rumah Sakit","note":"Komposisi bahan segar blenderized enteral disesuaikan proporsional terhadap target kalori & volume."}]'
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
