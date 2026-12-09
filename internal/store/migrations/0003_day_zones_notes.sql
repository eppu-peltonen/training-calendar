ALTER TABLE activity ADD COLUMN ascent_meters REAL;
-- Seconds in heart rate zones 1 to 5; all NULL when Garmin sent no zone times.
ALTER TABLE activity ADD COLUMN zone1_seconds REAL;
ALTER TABLE activity ADD COLUMN zone2_seconds REAL;
ALTER TABLE activity ADD COLUMN zone3_seconds REAL;
ALTER TABLE activity ADD COLUMN zone4_seconds REAL;
ALTER TABLE activity ADD COLUMN zone5_seconds REAL;
-- The user's own; sync never writes them.
ALTER TABLE activity ADD COLUMN note TEXT NOT NULL DEFAULT '';
ALTER TABLE activity ADD COLUMN excluded INTEGER NOT NULL DEFAULT 0 CHECK (excluded IN (0, 1));

-- One row per synced date; a figure is NULL when Garmin has none for the date.
CREATE TABLE day (
    date          TEXT PRIMARY KEY, -- YYYY-MM-DD
    sleep_seconds REAL,
    hrv_ms        REAL,             -- the night's average
    resting_hr    REAL
) STRICT;

-- One row: the heart rates where Garmin's zones 1 to 5 start, and the maximum.
CREATE TABLE hr_zones (
    id          INTEGER PRIMARY KEY CHECK (id = 1),
    zone1_floor INTEGER NOT NULL,
    zone2_floor INTEGER NOT NULL,
    zone3_floor INTEGER NOT NULL,
    zone4_floor INTEGER NOT NULL,
    zone5_floor INTEGER NOT NULL,
    max_hr      INTEGER NOT NULL
) STRICT;
