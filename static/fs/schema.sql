CREATE TABLE IF NOT EXISTS "fingerprints" (
  "id"       TEXT,
  "blocked"  INTEGER NOT NULL DEFAULT 0 CHECK("blocked" IN (0, 1)),
  "expires"  INTEGER NOT NULL DEFAULT 0 CHECK(0 <= "expires"),
  PRIMARY KEY("id")
);
CREATE TABLE IF NOT EXISTS "entries" (
  "id"      INTEGER,
  "time"    INTEGER  NOT NULL DEFAULT 0  CHECK(0 <= "time"),
  "name"    TEXT     NOT NULL DEFAULT "" CHECK(4 <= LENGTH("name") AND LENGTH("name") <= 32),
  "email"   TEXT                         CHECK(LENGTH("email") <= 64),
  "website" TEXT                         CHECK(LENGTH("website") <= 64),
  "comment" TEXT     NOT NULL DEFAULT "" CHECK(0 < LENGTH("comment")),
  PRIMARY KEY("id")
);
