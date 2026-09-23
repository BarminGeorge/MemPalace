CREATE TABLE IF NOT EXISTS rounds (
  id UUID PRIMARY KEY,
  type TEXT NOT NULL CHECK (type IN ('numbers','colors','cards')),
  length INT NOT NULL CHECK (length BETWEEN 3 AND 15),
  memorize_sec INT NOT NULL CHECK (memorize_sec BETWEEN 3 AND 120),
  expected JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  checked_at TIMESTAMPTZ NULL
);
CREATE INDEX IF NOT EXISTS idx_rounds_created_at ON rounds (created_at);
