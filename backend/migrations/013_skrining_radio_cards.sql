-- 013_skrining_radio_cards.sql
-- Ubah semua pilihan di kategori Skrining & Asesmen (kecuali NRI numerik)
-- agar memakai tampilan kartu vertikal radio_cards persis seperti nutritools.id

UPDATE calculators
SET form_schema_json = CAST(
  REPLACE(
    REPLACE(CAST(form_schema_json AS CHAR), '"type":"segmented"', '"type":"radio_cards"'),
    '"type":"select"', '"type":"radio_cards"'
  ) AS JSON
)
WHERE category = 'skrining' AND slug <> 'skrining-nri';
