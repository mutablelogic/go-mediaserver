-- schema.profile
CREATE TABLE IF NOT EXISTS profile (
  name        TEXT PRIMARY KEY CHECK (name <> ''),
  serial      INTEGER NOT NULL DEFAULT 1,  -- incremented each time it's updated
  meta        TEXT NOT NULL,               -- its description and settings, as JSON
  created_at  TIMESTAMP NOT NULL,
  modified_at TIMESTAMP                    -- when it was last updated, or NULL
);
