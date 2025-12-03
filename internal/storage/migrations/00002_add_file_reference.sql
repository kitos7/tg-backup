-- +goose Up
-- Note: file_reference column already added in 00001_create_tables.sql
-- This migration is kept for compatibility but does nothing

-- +goose Down
-- Note: file_reference column will be dropped when tables are recreated