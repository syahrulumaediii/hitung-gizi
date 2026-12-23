-- 010_seed_fase9_final.sql
-- Seeder Fase 9: nilai-gizi-bahan (GENAP 44/44 KALKULATOR!)

INSERT INTO calculators (slug, name, category, short_desc, icon_name, is_active, sort_order, form_schema_json, references_json)
VALUES
(
  'nilai-gizi-bahan',
  'Nilai Gizi Bahan Makanan',
  'asupan',
  'Cari & hitung nilai gizi bahan makanan Indonesia (TKPI Kemenkes)',
  'apple', TRUE, 3,
  '[
    {"name":"food_query","label":"Nama atau kode bahan makanan","type":"text","required":true,"placeholder":"Contoh: beras, telur ayam, tempe, atau AR001","hint":"Pencarian dari database TKPI Indonesia (embedded)."},
    {"name":"weight_g","label":"Berat bahan","type":"number","unit":"gram","required":true,"default":100,"min":1,"max":10000,"step":1},
    {"name":"bdd_pct","label":"BDD kustom","type":"number","unit":"% opsional","required":false,"min":1,"max":100,"step":1,"hint":"Kosongkan untuk memakai nilai BDD standar TKPI."}
  ]',
  '[{"title":"TKPI Kemenkes RI","note":"Tabel Komposisi Pangan Indonesia (energi, makro, serat, mineral, dan vitamin per 100 g BDD)."}]'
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
