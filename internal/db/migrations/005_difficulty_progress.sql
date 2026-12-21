-- Framsteg per svårighetsgrad (005): stjärnorna på uppdragskartan räknas
-- separat för Nybörjare, Aspirant och Agent/Spökjägare-spåret, så ett barn
-- kan jobba upp sig i flera spår parallellt. Befintliga rader bärs över
-- till agentens NUVARANDE svårighetsgrad – ingen tappar framsteg.
-- (SQLite kan inte ändra en primärnyckel: tabellen byggs om och kopieras.)
CREATE TABLE level_progress_new (
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    difficulty    TEXT    NOT NULL DEFAULT 'nyborjare'
                  CHECK (difficulty IN ('nyborjare','aspirant','agent')),
    level_id      INTEGER NOT NULL,
    mode          TEXT    NOT NULL CHECK (mode IN ('send','listen')),
    completions   INTEGER NOT NULL DEFAULT 0,
    best_stars    INTEGER NOT NULL DEFAULT 0 CHECK (best_stars BETWEEN 0 AND 3),
    best_accuracy INTEGER NOT NULL DEFAULT 0 CHECK (best_accuracy BETWEEN 0 AND 100),
    updated_at    TEXT    NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (user_id, difficulty, level_id, mode)
);
INSERT INTO level_progress_new
    (user_id, difficulty, level_id, mode, completions, best_stars, best_accuracy, updated_at)
    SELECT p.user_id, COALESCE(u.difficulty, 'nyborjare'),
           p.level_id, p.mode, p.completions, p.best_stars, p.best_accuracy, p.updated_at
    FROM level_progress p
    LEFT JOIN users u ON u.id = p.user_id;
DROP TABLE level_progress;
ALTER TABLE level_progress_new RENAME TO level_progress;

