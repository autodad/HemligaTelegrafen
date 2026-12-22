-- Visningsnamn (009): det namn andra ser, med stora bokstäver, å/ä/ö och
-- mellanslag. Inloggningen sker fortfarande med username. Tomt = username
-- visas. Sätts bara av en vuxen i /admin.
ALTER TABLE users ADD COLUMN display_name TEXT NOT NULL DEFAULT '';
