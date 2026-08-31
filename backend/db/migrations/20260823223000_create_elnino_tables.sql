-- +goose Up
-- +goose StatementBegin
-- Migration: Create El Niño Indices and News tables
CREATE TABLE IF NOT EXISTS el_nino_indices (
    id SERIAL PRIMARY KEY,
    date TIMESTAMP WITH TIME ZONE NOT NULL UNIQUE,
    nino12 NUMERIC(5,2),
    nino3 NUMERIC(5,2),
    nino34 NUMERIC(5,2),
    nino4 NUMERIC(5,2),
    oni NUMERIC(5,2),
    soi NUMERIC(5,2),
    status VARCHAR(50) NOT NULL,
    intensity VARCHAR(50),
    trend VARCHAR(50),
    summary TEXT,
    source VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS el_nino_news (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    summary TEXT NOT NULL,
    content TEXT,
    url VARCHAR(500) UNIQUE,
    source VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL,
    region VARCHAR(50) DEFAULT 'Brasil',
    image_url VARCHAR(500),
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_el_nino_news_published_at ON el_nino_news(published_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS el_nino_indices;
DROP TABLE IF EXISTS el_nino_news;
-- +goose StatementEnd