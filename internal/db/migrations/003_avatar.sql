-- Agentens valda avatar: nyckel till web/static/img/avatar/<avatar>.png.
-- Tomt värde = ingen avatar vald ännu (fallback: förstabokstavsmärke).
ALTER TABLE users ADD COLUMN avatar TEXT NOT NULL DEFAULT '';
