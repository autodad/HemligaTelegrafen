-- Borttagna telegram (015): tidigare byttes texten mot en notis som låg kvar
-- hos mottagaren. Nu försvinner telegrammen helt, så gamla notiser städas bort.
DELETE FROM messages WHERE body_text = '[Meddelandet borttaget av radiooperatören]';
