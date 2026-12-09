-- Who decides which activity completed a plan: 'auto' leaves it to the matching rule, which
-- the app runs as it reads; 'chosen' is the user's pick, kept in matched_activity_id; 'none' is
-- the user's word that no activity did. A sync never writes these.
ALTER TABLE planned_session
    ADD COLUMN match_kind TEXT NOT NULL DEFAULT 'auto' CHECK (match_kind IN ('auto', 'chosen', 'none'));
