-- +goose Up
CREATE SEQUENCE IF NOT EXISTS accounts_id;
CREATE SEQUENCE IF NOT EXISTS chats_id;
CREATE SEQUENCE IF NOT EXISTS messages_id;
CREATE SEQUENCE IF NOT EXISTS media_files;

CREATE TABLE IF NOT EXISTS accounts
(
    id            BIGINT PRIMARY KEY DEFAULT nextval('accounts_id'),
    phone         TEXT NOT NULL UNIQUE,
    phone_hash    TEXT NOT NULL,
    status        TEXT NOT NULL      DEFAULT 'pending',
    first_name    TEXT,
    last_name     TEXT,
    username      TEXT,
    telegram_id   BIGINT,
    created_at    DATETIME           DEFAULT CURRENT_TIMESTAMP,
    authorized_at DATETIME
);

CREATE TABLE IF NOT EXISTS chats
(
    id                BIGINT PRIMARY KEY DEFAULT nextval('chats_id'),
    account_id        BIGINT NOT NULL,
    telegram_chat_id  BIGINT NOT NULL,
    chat_type         TEXT   NOT NULL,
    title             TEXT   NOT NULL,
    username          TEXT,
    members_count     BIGINT,
    access_hash       BIGINT,
    is_backup_enabled BIGINT             DEFAULT 0,
    last_synced_at    DATETIME,
    created_at        DATETIME           DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (account_id, telegram_chat_id)
);

CREATE INDEX IF NOT EXISTS idx_chats_backup_enabled ON chats (account_id, is_backup_enabled);

CREATE TABLE IF NOT EXISTS messages
(
    id                  BIGINT PRIMARY KEY DEFAULT nextval('messages_id'),
    chat_id             BIGINT   NOT NULL,
    telegram_message_id BIGINT   NOT NULL,
    raw_json            TEXT     NOT NULL,
    message_date        DATETIME NOT NULL,
    has_media           BIGINT             DEFAULT 0,
    media_downloaded    BIGINT             DEFAULT 0,
    created_at          DATETIME           DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (chat_id, telegram_message_id)
);

CREATE INDEX IF NOT EXISTS idx_messages_chat_date ON messages (chat_id, message_date DESC);
CREATE INDEX IF NOT EXISTS idx_messages_chat_tg_id ON messages (chat_id, telegram_message_id);
CREATE INDEX IF NOT EXISTS idx_messages_chat_telegram_id_desc ON messages (chat_id, telegram_message_id DESC);

CREATE TABLE IF NOT EXISTS media_files
(
    id               BIGINT PRIMARY KEY DEFAULT nextval('media_files'),
    message_id       BIGINT NOT NULL,
    file_type        TEXT   NOT NULL,
    file_name        TEXT   NOT NULL,
    file_path        TEXT   NOT NULL,
    file_size        BIGINT,
    mime_type        TEXT,
    telegram_file_id TEXT,
    file_reference   BLOB,
    width            BIGINT,
    height           BIGINT,
    duration         BIGINT,
    created_at       DATETIME           DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP INDEX IF EXISTS idx_messages_chat_telegram_id_desc;
DROP INDEX IF EXISTS idx_messages_chat_tg_id;
DROP INDEX IF EXISTS idx_messages_chat_date;
DROP TABLE IF EXISTS media_files;
DROP TABLE IF EXISTS messages;
DROP INDEX IF EXISTS idx_chats_backup_enabled;
DROP TABLE IF EXISTS chats;
DROP TABLE IF EXISTS accounts;