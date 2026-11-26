package models

import "database/sql"

type Fingerprint struct {
	ID      string `db:"id"`
	Expires int64  `db:"expires"`
}

const (
	_FINGERPRINTS = "fingerprints"
	_FP_ID  = "id"
	_FP_EXP = "expires"
)

func PurgeExpiredFingerprints(now int64) error {
	_, err := _DB.Exec(
		"DELETE FROM "+_FINGERPRINTS+" WHERE "+_FP_EXP+" <= ?", now,
	)
	return err
}

func InsertFingerprint(fp Fingerprint) error {
	_, err := _DB.NamedExec(
		"INSERT INTO "+_FINGERPRINTS+" ("+_FP_ID+","+_FP_EXP+") "+
		"VALUES (:"+_FP_ID+",:"+_FP_EXP+") "+
		"ON CONFLICT ("+_FP_ID+") DO UPDATE SET "+_FP_EXP+"=excluded."+_FP_EXP,
		&fp,
	)
	return err
}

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
