-- Medaljer (012): den som redan klarat alla uppdrag i en svårighetsgrad
-- (Skicka och Lyssna på nivå 1–8) får medaljen direkt.
INSERT OR IGNORE INTO badges (user_id, badge_key)
    SELECT user_id, 'medal_' || difficulty
    FROM level_progress
    WHERE best_stars >= 1 AND level_id BETWEEN 1 AND 8
    GROUP BY user_id, difficulty
    HAVING COUNT(*) = 16;
