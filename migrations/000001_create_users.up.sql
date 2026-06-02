CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS users (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       VARCHAR(100) NOT NULL,
    phone      VARCHAR(15),
    version    INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Constraint: name length >= 3
ALTER TABLE users ADD CONSTRAINT chk_users_name_min_length CHECK (char_length(name) >= 3);

-- Constraint: phone format (starts with +, 10-15 chars, digits only after +)
ALTER TABLE users ADD CONSTRAINT chk_users_phone_format
    CHECK (phone IS NULL OR (char_length(phone) >= 10 AND char_length(phone) <= 15 AND phone ~ '^\+\d+$'));
