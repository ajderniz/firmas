package models

// Handles DB operations relating to the [Fingerprint]-`fingerprints` struct
// interface.

import "database/sql"

// Struct interface with the `fingerprints` table.
type Fingerprint struct {
  ID      string `db:"id"`
  Blocked bool   `db:"blocked"`
  Expires int64  `db:"expires"`
}
func (fp Fingerprint) Expired(now int64) bool { return fp.Expires < now }

const (
  _FINGERPRINTS = "fingerprints" // Name of the table

  // Table field names

  _FP_ID   = "id"
  _FP_BLKD = "blocked"
  _FP_EXP  = "expires"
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
Attempts to insert a new [Fingerprint] row into the `fingerprints` table.
If one exists already, updates the `expires` field.
*/
func InsertFingerprint(fp Fingerprint) error {
  _, err := _DB.NamedExec(
    "INSERT INTO "+_FINGERPRINTS+" ("+_FP_ID+","+_FP_BLKD+","+_FP_EXP+") "+
    "VALUES (:"+_FP_ID+",:"+_FP_BLKD+",:"+_FP_EXP+") "+
    "ON CONFLICT ("+_FP_ID+") DO UPDATE SET "+
    _FP_BLKD+"="+"excluded."+_FP_BLKD+","+_FP_EXP+"=excluded."+_FP_EXP,
    &fp,
  )
  return err
}

/*
Returns a pointer to a non-expired [Fingerprint] that matches `id`, or `nil`, if
none is found, or an error caused no return.
*/
func GetFingerprintNotExp(id string, now int64) (*Fingerprint, error) {
  fp := Fingerprint{}
  err := _DB.Get(&fp,
    "SELECT * FROM "+_FINGERPRINTS+" "+
    "WHERE "+_FP_ID+" = ? AND ? < "+_FP_EXP,
    id, now,
  )
  if err != nil {
    if err == sql.ErrNoRows { return nil, nil }
    return nil, err
  }
  return &fp, nil
}
