CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(11) PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(160) NOT NULL,
    bio VARCHAR(500) NOT NULL DEFAULT '',
    avatar_url VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id VARCHAR(11) PRIMARY KEY,
    user_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(128) NOT NULL UNIQUE,
    user_agent VARCHAR(255) NOT NULL DEFAULT '',
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens (user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);

CREATE TABLE IF NOT EXISTS trips (
    id VARCHAR(11) PRIMARY KEY,
    name VARCHAR(180) NOT NULL,
    description VARCHAR(1000) NOT NULL DEFAULT '',
    destination VARCHAR(255) NOT NULL DEFAULT '',
    visibility VARCHAR(20) NOT NULL CHECK (visibility IN ('public', 'private')),
    invite_code VARCHAR(32) NOT NULL UNIQUE,
    owner_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_trips_owner_id ON trips (owner_id);
CREATE INDEX IF NOT EXISTS idx_trips_visibility ON trips (visibility);

CREATE TABLE IF NOT EXISTS trip_members (
    id VARCHAR(11) PRIMARY KEY,
    trip_id VARCHAR(11) NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    user_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL CHECK (role IN ('owner', 'member')),
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (trip_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_trip_members_trip_id ON trip_members (trip_id);
CREATE INDEX IF NOT EXISTS idx_trip_members_user_id ON trip_members (user_id);

CREATE TABLE IF NOT EXISTS itinerary_items (
    id VARCHAR(11) PRIMARY KEY,
    trip_id VARCHAR(11) NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    title VARCHAR(180) NOT NULL,
    description VARCHAR(1000) NOT NULL DEFAULT '',
    place_name VARCHAR(255) NOT NULL,
    address VARCHAR(500) NOT NULL DEFAULT '',
    latitude NUMERIC(10,7),
    longitude NUMERIC(10,7),
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_by_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_itinerary_items_trip_id ON itinerary_items (trip_id);
CREATE INDEX IF NOT EXISTS idx_itinerary_items_deleted_at ON itinerary_items (deleted_at);

CREATE TABLE IF NOT EXISTS expenses (
    id VARCHAR(11) PRIMARY KEY,
    trip_id VARCHAR(11) NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    paid_by_user_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    title VARCHAR(180) NOT NULL,
    description VARCHAR(1000) NOT NULL DEFAULT '',
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    currency CHAR(3) NOT NULL,
    split_mode VARCHAR(20) NOT NULL CHECK (split_mode IN ('equal', 'custom')),
    incurred_at TIMESTAMPTZ NOT NULL,
    created_by_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_expenses_trip_id ON expenses (trip_id);
CREATE INDEX IF NOT EXISTS idx_expenses_paid_by_user_id ON expenses (paid_by_user_id);

CREATE TABLE IF NOT EXISTS expense_splits (
    id VARCHAR(11) PRIMARY KEY,
    expense_id VARCHAR(11) NOT NULL REFERENCES expenses(id) ON DELETE CASCADE,
    user_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    share_amount_cents BIGINT NOT NULL CHECK (share_amount_cents >= 0),
    settled_amount_cents BIGINT NOT NULL DEFAULT 0 CHECK (settled_amount_cents >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_expense_splits_expense_id ON expense_splits (expense_id);
CREATE INDEX IF NOT EXISTS idx_expense_splits_user_id ON expense_splits (user_id);

CREATE TABLE IF NOT EXISTS settlements (
    id VARCHAR(11) PRIMARY KEY,
    trip_id VARCHAR(11) NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    from_user_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    to_user_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    currency CHAR(3) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'completed',
    settled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_settlements_trip_id ON settlements (trip_id);

CREATE TABLE IF NOT EXISTS chat_messages (
    id VARCHAR(11) PRIMARY KEY,
    trip_id VARCHAR(11) NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    sender_id VARCHAR(11) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    message_type VARCHAR(20) NOT NULL DEFAULT 'text',
    content VARCHAR(2000) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_trip_id ON chat_messages (trip_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_sender_id ON chat_messages (sender_id);