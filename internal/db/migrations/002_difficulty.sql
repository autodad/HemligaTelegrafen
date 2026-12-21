-- Svårighetsgrad per agent: nyborjare (fusk-lappen alltid framme),
-- aspirant (fusk-lappen öppnas/stängs) eller agent (ingen fusk-lapp).
ALTER TABLE users ADD COLUMN difficulty TEXT NOT NULL DEFAULT 'nyborjare'
    CHECK (difficulty IN ('nyborjare','aspirant','agent'));
