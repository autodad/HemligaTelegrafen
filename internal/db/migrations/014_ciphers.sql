-- Hemliga radion (014): telegram som är kodade med ett chiffer.
-- body_text är det som morsen betyder (den kodade texten). Klartexten ligger
-- för sig: vuxna ser den i /mod, mottagaren först när koden är knäckt.
ALTER TABLE messages ADD COLUMN cipher     TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN cipher_key TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN plain_text TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN solved_at  TEXT;
