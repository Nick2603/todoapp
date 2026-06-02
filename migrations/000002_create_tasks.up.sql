CREATE TABLE IF NOT EXISTS tasks (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title        VARCHAR(100) NOT NULL,
    description  VARCHAR(1000),
    completed    BOOLEAN NOT NULL DEFAULT false,
    completed_at TIMESTAMPTZ,
    version      INT NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Constraint: title at least 1 character
ALTER TABLE tasks ADD CONSTRAINT chk_tasks_title_min_length
    CHECK (char_length(title) >= 1);

-- Constraint: description at least 1 character if provided
ALTER TABLE tasks ADD CONSTRAINT chk_tasks_description_min_length
    CHECK (description IS NULL OR char_length(description) >= 1);

-- Business rule: completed_at consistency
--   completed = true  -> completed_at IS NOT NULL AND completed_at >= created_at
--   completed = false -> completed_at IS NULL
ALTER TABLE tasks ADD CONSTRAINT chk_tasks_completed_at_consistency
    CHECK (
        (completed = true AND completed_at IS NOT NULL AND completed_at >= created_at)
        OR
        (completed = false AND completed_at IS NULL)
    );

CREATE INDEX idx_tasks_user_id ON tasks (user_id);
CREATE INDEX idx_tasks_completed ON tasks (completed);
CREATE INDEX idx_tasks_created_at ON tasks (created_at);
