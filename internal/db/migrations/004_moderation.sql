-- Moderatorer och barnskydd (004): vuxna kan granska telegram, stoppa
-- elaka meddelanden och vid behov tysta en agent en stund.
ALTER TABLE users ADD COLUMN is_moderator INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN muted_until TEXT;

-- Ordfilter: vuxenredigerbar lista. Orden matchas (som hela ord) mot
-- meddelandetexten innan den sparas och lagras utan å/ä/ö eftersom
-- telegrafen bara sänder A–Z.
CREATE TABLE IF NOT EXISTS filter_words (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    word       TEXT    NOT NULL COLLATE NOCASE UNIQUE,
    created_at TEXT    NOT NULL DEFAULT (datetime('now'))
);

-- Logg över stoppade försök: vad som skrevs visas bara för vuxna här,
-- aldrig för barnen (de får bara en vänlig uppmaning att skriva om).
CREATE TABLE IF NOT EXISTS moderation_events (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    agent_id     INTEGER REFERENCES users(id) ON DELETE SET NULL,
    agent_name   TEXT    NOT NULL,
    text         TEXT    NOT NULL,
    matched_word TEXT    NOT NULL,
    created_at   TEXT    NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_moderation_events_time ON moderation_events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_messages_created ON messages(created_at DESC);

-- Startlista: vanliga elaka ord i A–Z-stavning. Vuxna redigerar fritt
-- i /admin (lägg till / ta bort).
INSERT OR IGNORE INTO filter_words (word) VALUES
    ('idiot'), ('dumbom'), ('asna'), ('dum'),
    ('javla'), ('javlar'), ('skit'), ('fan'), ('helvete'),
    ('hata'), ('stupid'), ('ugly');

