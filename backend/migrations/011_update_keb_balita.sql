-- 011_update_keb_balita.sql
-- Samakan kolom & metode Kebutuhan Gizi Balita persis dengan nutritools.id

UPDATE calculators
SET
  short_desc = '0–59 bulan: EER, RDA usia tinggi, AKG, Schofield, gizi buruk, prematur',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[{"label":"Laki-laki","value":"male"},{"label":"Perempuan","value":"female"}]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":0.5,"max":45,"step":0.1},
    {"name":"height_cm","label":"Panjang/tinggi badan","type":"number","unit":"cm","required":true,"min":35,"max":130,"step":0.1},
    {"name":"method","label":"Metode","type":"select","required":true,"default":"eer","options":[
      {"label":"EER (PERSAGI & ASDI 2025)","value":"eer"},
      {"label":"RDA Usia Tinggi (Catch-up)","value":"rda_ha"},
      {"label":"AKG 2019 (Permenkes No. 28/2019)","value":"akg"},
      {"label":"Schofield (BMR × AF)","value":"schofield"},
      {"label":"Gizi Buruk (WHO / Kemenkes)","value":"gizi_buruk"},
      {"label":"Prematur / BBLR","value":"prematur"}
    ]},
    {"name":"gagal_tumbuh","label":"Gagal tumbuh: pakai usia tinggi & BB ideal","type":"segmented","required":false,"default":"no","options":[
      {"label":"Tidak","value":"no"},
      {"label":"Ya","value":"yes"}
    ]},
    {"name":"disease_factor","label":"Faktor penyakit","type":"number","unit":"opsional","required":false,"min":0.5,"max":2.5,"step":0.05,"placeholder":"mis. fibrosis kistik 1.3–1.5"},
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
    {"title":"PERSAGI & ASDI (2025) / IOM DRI","note":"Estimated Energy Requirement (EER) untuk bayi & balita."},
    {"title":"AKG 2019 (Permenkes RI No. 28/2019)","note":"Angka Kecukupan Gizi bayi dan balita Indonesia."},
    {"title":"Schofield WN (1985)","note":"Estimasi BMR anak berdasarkan berat badan."},
    {"title":"WHO Child Growth Standards 2006","note":"Digunakan otomatis untuk usia tinggi (Height-Age) & BBI pada gagal tumbuh."}
  ]'
WHERE slug = 'keb-balita';
