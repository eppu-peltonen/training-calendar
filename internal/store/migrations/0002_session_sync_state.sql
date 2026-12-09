CREATE TABLE session (
    id         TEXT PRIMARY KEY, -- a hash of the cookie's token, never the token itself
    expires_at TEXT NOT NULL     -- UTC, RFC 3339
) STRICT;

-- One row: how syncing with Garmin is going.
CREATE TABLE sync_state (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    last_attempt_at TEXT,              -- UTC, RFC 3339; NULL before the first sync
    last_success_at TEXT,              -- UTC, RFC 3339; NULL before the first successful sync
    last_error      TEXT NOT NULL,     -- why the latest attempt failed; '' when it succeeded
    key_expires     TEXT               -- YYYY-MM-DD, when the Garmin key expires; NULL if unknown
) STRICT;

INSERT INTO sync_state (id, last_error) VALUES (1, '');
