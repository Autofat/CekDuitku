CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TEXT NOT NULL
);

CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL
);

CREATE TABLE expenses (
    id          INTEGER PRIMARY KEY,
    amount_idr  INTEGER NOT NULL CHECK (amount_idr > 0),
    direction   TEXT NOT NULL CHECK (direction IN ('out', 'in')),
    category    TEXT NOT NULL,
    merchant    TEXT NOT NULL DEFAULT '',
    note        TEXT NOT NULL DEFAULT '',
    occurred_at TEXT NOT NULL,
    created_at  TEXT NOT NULL
);

CREATE INDEX expenses_occurred_at ON expenses (occurred_at);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

INSERT INTO settings (key, value) VALUES ('cycle_start_day', '1');
