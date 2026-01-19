-- migrations/001_init.sql
CREATE TABLE IF NOT EXISTS numbers (
    id SERIAL PRIMARY KEY,
    value INTEGER NOT NULL
);
