-- Nivå 5 delas i två (007): 13 nya bokstäver på en gång var för mycket.
--   nivå 5: + B, F, G, H, J, P, V
--   nivå 6: + C, Q, W, X, Y, Z (hela A–Z)
--   nivå 7: korta meningar (låg på nivå 6)
-- Ordningen spelar roll: meningarna måste flyttas undan först.
UPDATE wordlists SET level = 7 WHERE level = 6;
UPDATE wordlists SET level = 6 WHERE level = 5 AND text GLOB '*[CQWXYZ]*';

INSERT OR IGNORE INTO wordlists (language, level, text, kind) VALUES
    ('sv', 5, 'PAPPA', 'word'),
    ('sv', 5, 'BADA', 'word'),
    ('sv', 5, 'BULLAR', 'word'),
    ('sv', 5, 'BANJO', 'word'),
    ('sv', 5, 'HIMMEL', 'word'),
    ('sv', 5, 'VANTAR', 'word'),
    ('sv', 5, 'GUBBE', 'word'),
    ('sv', 5, 'JULGRAN', 'word'),
    ('sv', 5, 'BOKSTAV', 'word'),
    ('sv', 5, 'FOTO', 'word'),
    ('sv', 5, 'GIRAFF', 'word'),
    ('sv', 5, 'HUMLA', 'word');

INSERT OR IGNORE INTO wordlists (language, level, text, kind) VALUES
    ('sv', 6, 'CHIPS', 'word'),
    ('sv', 6, 'BACKE', 'word'),
    ('sv', 6, 'LYCKA', 'word'),
    ('sv', 6, 'LYKTA', 'word'),
    ('sv', 6, 'NYCKEL', 'word'),
    ('sv', 6, 'KYCKLING', 'word'),
    ('sv', 6, 'KLOCKA', 'word'),
    ('sv', 6, 'DOCKA', 'word'),
    ('sv', 6, 'SOCKER', 'word'),
    ('sv', 6, 'MACKA', 'word'),
    ('sv', 6, 'FLYGA', 'word'),
    ('sv', 6, 'FLYGPLAN', 'word'),
    ('sv', 6, 'GYMPA', 'word'),
    ('sv', 6, 'HYLLA', 'word'),
    ('sv', 6, 'PYJAMAS', 'word'),
    ('sv', 6, 'PYSSEL', 'word'),
    ('sv', 6, 'MYRA', 'word'),
    ('sv', 6, 'MYGGA', 'word'),
    ('sv', 6, 'YOGA', 'word'),
    ('sv', 6, 'HOCKEY', 'word'),
    ('sv', 6, 'COWBOY', 'word'),
    ('sv', 6, 'LEXIKON', 'word'),
    ('sv', 6, 'KEX', 'word'),
    ('sv', 6, 'JAZZ', 'word'),
    ('sv', 6, 'SQUASH', 'word'),
    ('sv', 6, 'KIWI', 'word'),
    ('sv', 6, 'SHOW', 'word'),
    ('sv', 6, 'BACON', 'word');

-- Framsteg: meningsstjärnorna följer med till nivå 7. Den som klarat gamla
-- nivå 5 kunde hela alfabetet och får därför både nya nivå 5 och 6.
UPDATE level_progress SET level_id = 7 WHERE level_id = 6;
INSERT INTO level_progress
    (user_id, difficulty, level_id, mode, completions, best_stars, best_accuracy, updated_at)
    SELECT user_id, difficulty, 6, mode, completions, best_stars, best_accuracy, updated_at
    FROM level_progress WHERE level_id = 5;

-- Märkena likaså.
UPDATE badges SET badge_key = 'level7' WHERE badge_key = 'level6';
INSERT INTO badges (user_id, badge_key, earned_at)
    SELECT user_id, 'level6', earned_at FROM badges WHERE badge_key = 'level5';
