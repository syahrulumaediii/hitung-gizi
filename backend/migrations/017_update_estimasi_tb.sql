-- 017_update_estimasi_tb.sql
-- Samakan 13 rumus & pengelompokan optgroup Estimasi Tinggi Badan dengan nutritools.id

UPDATE calculators
SET
  short_desc = 'Dari tinggi lutut, panjang ulna, rentang lengan, tibia, atau fibula',
  form_schema_json = '[
    {"name":"method","label":"Rumus","type":"select","required":true,"default":"chumlea","options":[
      {"group":"Tinggi lutut","label":"Chumlea dkk. (1985)","value":"chumlea"},
      {"group":"Tinggi lutut","label":"Cheng dkk. (2001)","value":"cheng"},
      {"group":"Tinggi lutut","label":"Fatmah dkk. (2008)","value":"fatmah"},
      {"group":"Panjang ulna","label":"Tarnowski dkk. (2017)","value":"tarnowski"},
      {"group":"Panjang ulna","label":"Mulyasari dan Purbowati (2018)","value":"mulyasari_ulna"},
      {"group":"Panjang ulna","label":"Madden dkk. (2020)","value":"madden"},
      {"group":"Panjang ulna","label":"Ilayperuma dkk. (2010)","value":"ilayperuma"},
      {"group":"Panjang ulna","label":"MUST (Elia dkk., 2011)","value":"must_elia"},
      {"group":"Panjang ulna","label":"Pureepatpong dkk. (2012)","value":"pureepatpong"},
      {"group":"Panjang ulna","label":"Thummar dkk. (2011)","value":"thummar"},
      {"group":"Rentang lengan","label":"Sarma dkk. (2020)","value":"sarma"},
      {"group":"Panjang tibia","label":"Banerjee dkk. (2015)","value":"banerjee"},
      {"group":"Panjang fibula","label":"Ahmad dkk. (2014)","value":"ahmad"}
    ]},
    {"name":"gender","label":"Jenis kelamin","type":"segmented","required":true,"default":"male","show_if":[{"method":"chumlea"},{"method":"cheng"},{"method":"fatmah"},{"method":"tarnowski"},{"method":"mulyasari_ulna"},{"method":"madden"},{"method":"ilayperuma"},{"method":"must_elia"},{"method":"pureepatpong"},{"method":"sarma"},{"method":"banerjee"}],"options":[
      {"label":"Laki-laki","value":"male"},
      {"label":"Perempuan","value":"female"}
    ]},
    {"name":"age_yr","label":"Umur","type":"number","unit":"tahun","required":true,"min":18,"max":120,"step":1,"show_if":[{"method":"chumlea"},{"method":"cheng"},{"method":"must_elia"}]},
    {"name":"knee_height_cm","label":"Tinggi lutut","type":"number","unit":"cm","required":true,"min":30,"max":80,"step":0.1,"show_if":[{"method":"chumlea"},{"method":"cheng"},{"method":"fatmah"}]},
    {"name":"ulna_cm","label":"Panjang ulna","type":"number","unit":"cm","required":true,"min":15,"max":45,"step":0.1,"show_if":[{"method":"tarnowski"},{"method":"mulyasari_ulna"},{"method":"madden"},{"method":"ilayperuma"},{"method":"must_elia"},{"method":"pureepatpong"},{"method":"thummar"}]},
    {"name":"armspan_cm","label":"Rentang lengan","type":"number","unit":"cm","required":true,"min":100,"max":230,"step":0.1,"show_if":{"method":"sarma"}},
    {"name":"tibia_cm","label":"Panjang tibia","type":"number","unit":"cm","required":true,"min":20,"max":60,"step":0.1,"show_if":{"method":"banerjee"}},
    {"name":"fibula_cm","label":"Panjang fibula","type":"number","unit":"cm","required":true,"min":20,"max":60,"step":0.1,"show_if":{"method":"ahmad"}}
  ]',
  references_json = '[
    {"title":"Tinggi lutut","note":"Chumlea dkk. (1985), Cheng dkk. (2001), Fatmah dkk. (2008)."},
    {"title":"Panjang ulna","note":"Tarnowski (2017), Mulyasari & Purbowati (2018), Madden (2020), Ilayperuma (2010), MUST Elia (2011), Pureepatpong (2012), Thummar (2011)."},
    {"title":"Rentang lengan, Tibia, Fibula","note":"Sarma dkk. (2020), Banerjee dkk. (2015), Ahmad dkk. (2014)."}
  ]'
WHERE slug = 'estimasi-tb';
