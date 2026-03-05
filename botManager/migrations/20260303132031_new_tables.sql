-- +goose Up
CREATE TABLE IF NOT EXISTS registration_states (
    user_id BIGINT PRIMARY KEY NOT NULL,
    state INT NOT NULL DEFAULT 0,
    username TEXT NOT NULL,
    temp_name TEXT,
    temp_company TEXT,
    temp_position TEXT,
    temp_phone TEXT
);

CREATE TABLE IF NOT EXISTS context_bot (
    chat_id BIGINT PRIMARY KEY NOT NULL,
    message_id INTEGER NOT NULL,
);

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY NOT NULL,
    user_id BIGINT UNIQUE NOT NULL,
    username TEXT NOT NULL,
    full_name TEXT NOT NULL,
    company TEXT NOT NULL,
    position TEXT NOT NULL,
    phone TEXT NOT NULL,
    registered_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' -- pending, approved, rejected
);

CREATE TABLE IF NOT EXISTS managers (
    id SERIAL PRIMARY KEY NOT NULL,
    user_id BIGINT UNIQUE NOT NULL,
    username TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    --is_available BOOLEAN NOT NULL DEFAULT TRUE,   
    added_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS notifications_log (
    id SERIAL PRIMARY KEY NOT NULL,
    user_id INTEGER UNIQUE NOT NULL REFERENCES users(id),
    manager_id INTEGER NOT NULL REFERENCES managers(id),
    status BOOLEAN NOT NULL DEFAULT FALSE, -- false - отказ true- подтверждение
    sent_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_registered_at ON users(registered_at DESC);
CREATE INDEX idx_users_telegram_id ON users(user_id);
CREATE INDEX idx_managers_active ON managers(is_active);
CREATE INDEX idx_managers_telegram_id ON managers(user_id);
CREATE INDEX idx_states_user ON registration_states(user_id);

CREATE VIEW pending_users AS
SELECT 
    u.id,
    u.user_id,
    u.username,
    u.full_name,
    u.company,
    u.position,
    u.phone,
    u.registered_at
FROM users u
LEFT JOIN notifications_log nl ON u.id = nl.user_id
WHERE u.status = 'pending' AND nl.id IS NULL    
ORDER BY u.registered_at ASC;

-- +goose Down
DROP VIEW IF EXISTS pending_users;

DROP INDEX IF EXISTS idx_states_user;
DROP INDEX IF EXISTS idx_managers_telegram_id;
DROP INDEX IF EXISTS idx_managers_active;
DROP INDEX IF EXISTS idx_users_telegram_id;
DROP INDEX IF EXISTS idx_users_registered_at;
DROP INDEX IF EXISTS idx_users_status;

DROP TABLE IF EXISTS notifications_log;
DROP TABLE IF EXISTS managers;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS registration_states;
