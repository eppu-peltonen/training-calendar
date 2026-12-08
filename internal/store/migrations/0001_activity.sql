CREATE TABLE activity (
    garmin_id          INTEGER PRIMARY KEY,
    sport              TEXT    NOT NULL,
    name               TEXT    NOT NULL,
    start_local        TEXT    NOT NULL, -- wall-clock start where it happened, YYYY-MM-DDTHH:MM:SS
    utc_offset_seconds INTEGER NOT NULL,
    local_date         TEXT    NOT NULL, -- YYYY-MM-DD, the date the activity is filed under
    duration_seconds   REAL    NOT NULL,
    distance_meters    REAL    NOT NULL,
    calories           REAL    NOT NULL,
    avg_hr             REAL,
    max_hr             REAL,
    aerobic_effect     REAL,
    anaerobic_effect   REAL,
    training_load      REAL,
    raw                TEXT    NOT NULL  -- the activity as Garmin sent it
) STRICT;

CREATE INDEX activity_local_date ON activity (local_date, start_local);
