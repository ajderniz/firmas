package models

// Handles DB operations relating to the `Fingerprint`-`fingerprints` struct
// interface.

import "database/sql"

// Struct interface with the `fingerprints` table.
type Fingerprint struct {
  ID      string `db:"id"`
  Expires int64  `db:"expires"`
}

const (
  _FINGERPRINTS = "fingerprints" // Name of the table

  // Table field names

  _FP_ID  = "id"
  _FP_EXP = "expires"
)

/*
Attempts to delete from the `fingerprints` table all rows whose `expires` fields
is older than now.
*/
func PurgeExpiredFingerprints(now int64) error {
  _, err := _DB.Exec(
    "DELETE FROM "+_FINGERPRINTS+" WHERE "+_FP_EXP+" <= ?", now,
  )
  return err
}

/*
Attempts to insert a new `Fingerprint` row into the `fingerprints` table.
If one exists already, updates the `expires` field.
*/
func InsertFingerprint(fp Fingerprint) error {
  _, err := _DB.NamedExec(
    "INSERT INTO "+_FINGERPRINTS+" ("+_FP_ID+","+_FP_EXP+") "+
    "VALUES (:"+_FP_ID+",:"+_FP_EXP+") "+
    "ON CONFLICT ("+_FP_ID+") DO UPDATE SET "+_FP_EXP+"=excluded."+_FP_EXP,
    &fp,
  )
  return err
}

/*
Checks if there is a non-expired row in the `fingerprints` table. Returns
`false` if the requested `id` does not exist. Returns an error on any other
error.
*/
func FingerprintExists(id string, now int64) (bool, error) {
  fp := Fingerprint{}
  err := _DB.Get(&fp,
    "SELECT * FROM "+_FINGERPRINTS+" "+
    "WHERE "+_FP_ID+" = ? AND ? < "+_FP_EXP,
    id, now,
  )
  if err != nil {
    if err == sql.ErrNoRows { return false, nil }
    return false, err
  }
  return true, nil
}
