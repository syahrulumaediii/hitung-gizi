-- 024_update_stamp.sql
-- Samakan STAMP & tampilan 3-kolom Daftar Diagnosis dengan screenshot nutritools.id

UPDATE calculators
SET
  name = 'STAMP',
  short_desc = 'Skrining gizi anak 2–17 tahun',
  form_schema_json = '[
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"birth_date","label":"Tanggal lahir","type":"date","required":true},
    {"name":"measure_date","label":"Tanggal pengukuran","type":"date","required":false,"hint":"Kosongkan untuk memakai tanggal hari ini."},
    {"name":"weight_kg","label":"Berat badan","type":"number","unit":"kg","required":true,"min":5,"max":200,"step":0.1},
    {"name":"height_cm","label":"Tinggi badan","type":"number","unit":"cm","required":true,"min":60,"max":220,"step":0.1},
    {"name":"diagnosis","label":"Diagnosis: apakah ada implikasi gizi?","type":"radio_cards","required":true,"default":"none",
      "info_label":"Daftar diagnosis menurut implikasi gizi",
      "info_columns":[
        {"title":"Pasti ada implikasi gizi (3)","items":["gagal usus / diare intraktabel","luka bakar / trauma mayor","penyakit Crohn / IBD","fibrosis kistik","disfagia","penyakit hati","bedah mayor","alergi/intoleransi makanan multipel","onkologi dalam terapi aktif","penyakit/gagal ginjal","kelainan metabolik bawaan"]},
        {"title":"Kemungkinan ada (2)","items":["masalah perilaku makan","penyakit jantung","cerebral palsy","celah bibir dan langit-langit","penyakit seliak","diabetes","refluks gastroesofageal","bedah minor","gangguan neuromuskular","gangguan psikiatri","infeksi RSV / bronkiolitis","alergi/intoleransi makanan tunggal"]},
        {"title":"Tidak ada implikasi (0)","items":["bedah rawat sehari / pemeriksaan"]}
      ],
      "info_footer":"Sumber: tabel acuan diagnosis STAMP (McCarthy dkk.). Bila diagnosis tidak ada di daftar, tentukan dengan penilaian klinis.",
      "options":[
        {"label":"Tidak ada (0)","value":"none"},
        {"label":"Kemungkinan ada (2)","value":"possible"},
        {"label":"Pasti ada (3)","value":"definite"}
      ]
    },
    {"name":"intake","label":"Asupan makan","type":"radio_cards","required":true,"default":"normal","info":"Baik: pola dan jumlah makan tidak berubah. Menurun: makan berkurang dari biasanya akhir-akhir ini (mis. hanya setengah porsi). Tidak ada asupan: tidak makan sama sekali atau sedang dipuasakan.","options":[
      {"label":"Baik, tidak berubah (0)","value":"normal"},
      {"label":"Menurun (2)","value":"decreased"},
      {"label":"Tidak ada asupan (3)","value":"none"}
    ]}
  ]',
  references_json = '[
    {"title":"McCarthy H et al. (2012)","note":"STAMP: skor 0–1 risiko rendah, 2–3 risiko sedang, ≥4 risiko tinggi."},
    {"title":"Antropometri otomatis","note":"Skor antropometri (0 / 1 / 3) dihitung otomatis dari Z-Score TB/U dan IMT/U WHO."}
  ]'
WHERE slug = 'skrining-stamp';
