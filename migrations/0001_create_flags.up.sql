CREATE TABLE flags (
    id              BIGSERIAL PRIMARY KEY,
    key             TEXT        NOT NULL UNIQUE,
    description     TEXT        NOT NULL DEFAULT '',
    default_enabled BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE flag_environments (
    id          BIGSERIAL PRIMARY KEY,
    flag_id     BIGINT      NOT NULL REFERENCES flags(id) ON DELETE CASCADE,
    environment TEXT        NOT NULL,
    enabled     BOOLEAN     NOT NULL DEFAULT FALSE,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (flag_id, environment)
);

CREATE INDEX idx_flag_environments_flag_id ON flag_environments (flag_id);
