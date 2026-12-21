-- Hemliga Telegrafen: grundschema.
-- GDPR: endast agentnamn (användarnamn) och lösenordshash lagras.
-- Inga e-postadresser, inga riktiga namn, inga IP-adresser, inga loggar
-- med personuppgifter.

CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT    NOT NULL COLLATE NOCASE UNIQUE,
    password_hash TEXT    NOT NULL,
    created_at    TEXT    NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE sessions (
    token_hash BLOB    PRIMARY KEY,          -- endast SHA-256 av cookiens token
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf_token TEXT    NOT NULL,
    created_at TEXT    NOT NULL DEFAULT (datetime('now')),
    expires_at TEXT    NOT NULL
);
CREATE INDEX idx_sessions_user ON sessions(user_id);

CREATE TABLE level_progress (
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    level_id      INTEGER NOT NULL,
    mode          TEXT    NOT NULL CHECK (mode IN ('send','listen')),
    completions   INTEGER NOT NULL DEFAULT 0,
    best_stars    INTEGER NOT NULL DEFAULT 0 CHECK (best_stars BETWEEN 0 AND 3),
    best_accuracy INTEGER NOT NULL DEFAULT 0 CHECK (best_accuracy BETWEEN 0 AND 100),
    updated_at    TEXT    NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (user_id, level_id, mode)
);

CREATE TABLE badges (
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    badge_key TEXT    NOT NULL,
    earned_at TEXT    NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (user_id, badge_key)
);

CREATE TABLE messages (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    sender_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    recipient_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body_text    TEXT    NOT NULL,
    morse        TEXT    NOT NULL,
    created_at   TEXT    NOT NULL DEFAULT (datetime('now')),
    read_at      TEXT,
    decoded_at   TEXT,
    CHECK (sender_id <> recipient_id)
);
CREATE INDEX idx_messages_recipient ON messages(recipient_id, created_at DESC);
CREATE INDEX idx_messages_sender    ON messages(sender_id, created_at DESC);
