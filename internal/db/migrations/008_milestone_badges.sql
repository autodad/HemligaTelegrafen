-- Upprepningsmärkena görs om (008): i stället för nivå 4 ×10 till ×50 finns
-- nu märken på nivå 4 till 7. Den som redan klarat en nivå tillräckligt många
-- gånger får märket direkt. De gamla raderna (lvl4_m10 och uppåt) ligger kvar
-- i tabellen men visas inte längre.
INSERT OR IGNORE INTO badges (user_id, badge_key)
    SELECT p.user_id, m.badge_key
    FROM (SELECT user_id, level_id, SUM(completions) AS done
          FROM level_progress GROUP BY user_id, difficulty, level_id) p
    JOIN (SELECT 4 AS level_id, 5 AS n, 'lvl4_m5' AS badge_key
          UNION ALL SELECT 5, 5, 'lvl5_m5'
          UNION ALL SELECT 6, 5, 'lvl6_m5'
          UNION ALL SELECT 6, 10, 'lvl6_m10'
          UNION ALL SELECT 7, 10, 'lvl7_m10'
          UNION ALL SELECT 7, 50, 'lvl7_m50') m
      ON m.level_id = p.level_id AND p.done >= m.n;

-- Har man fått gamla ×10 har man också klarat nivå 4 minst fem gånger.
INSERT OR IGNORE INTO badges (user_id, badge_key, earned_at)
    SELECT user_id, 'lvl4_m5', earned_at FROM badges WHERE badge_key = 'lvl4_m10';
