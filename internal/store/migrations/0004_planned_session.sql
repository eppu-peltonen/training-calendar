-- Sessions the user planned. They are the user's own and exist nowhere else; sync never
-- writes them.
CREATE TABLE planned_session (
    id                  INTEGER PRIMARY KEY,
    date                TEXT    NOT NULL, -- YYYY-MM-DD
    sport               TEXT    NOT NULL, -- a Garmin sport key
    title               TEXT    NOT NULL,
    duration_seconds    INTEGER NOT NULL CHECK (duration_seconds > 0),
    distance_meters     REAL,             -- NULL when no distance is planned
    notes               TEXT    NOT NULL DEFAULT '',
    -- The activity that completed the plan; NULL until one is matched.
    matched_activity_id INTEGER REFERENCES activity (garmin_id) ON DELETE SET NULL
) STRICT;

CREATE INDEX planned_session_date ON planned_session (date, id);
