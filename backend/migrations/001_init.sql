-- 001_init.sql
-- Skema awal Hitung Gizi (100% gratis, login berbasis role)

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    email         VARCHAR(191) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(150) NOT NULL,
    role          ENUM('user', 'admin') NOT NULL DEFAULT 'user',
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS calculators (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    slug             VARCHAR(80) NOT NULL UNIQUE,
    name             VARCHAR(150) NOT NULL,
    category         VARCHAR(80) NOT NULL,
    short_desc       VARCHAR(255) NOT NULL,
    icon_name        VARCHAR(50) NOT NULL DEFAULT 'calculator',
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order       SMALLINT UNSIGNED NOT NULL DEFAULT 0,
    form_schema_json JSON NOT NULL,
    references_json  JSON NOT NULL,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_calc_cat_order (category, is_active, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS food_items (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    code        VARCHAR(30) NULL UNIQUE,
    name        VARCHAR(200) NOT NULL,
    source      VARCHAR(50) NOT NULL DEFAULT 'TKPI',
    bdd_pct     DECIMAL(5,2) NOT NULL DEFAULT 100.00,
    energy_kcal DECIMAL(8,2) NOT NULL DEFAULT 0,
    protein_g   DECIMAL(8,2) NOT NULL DEFAULT 0,
    fat_g       DECIMAL(8,2) NOT NULL DEFAULT 0,
    carbs_g     DECIMAL(8,2) NOT NULL DEFAULT 0,
    fiber_g     DECIMAL(8,2) NOT NULL DEFAULT 0,
    FULLTEXT KEY ft_food_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
