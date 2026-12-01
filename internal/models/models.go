package models

import (
	"errors"
	"os"
	"strings"

	cfg "github.com/ajderniz/firmas/internal/config"
	"github.com/ajderniz/firmas/static"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

var _DB *sqlx.DB

func OpenDB() error {
	path := cfg.Get(cfg.K_DBPATH).(string)

	var err error

	db, err := sqlx.Open("sqlite", path)
	if err != nil { return err }
	_DB = db

	_, err = os.Stat(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) { return err }

		schemaStr, err := static.EFS.ReadFile(static.DB_SCHEMA)
		if err != nil { return err }

		tx, err := _DB.Beginx()
		if err != nil { return err }

		for s := range strings.SplitSeq(string(schemaStr), ";") {
			if s == "" { continue }
			_, err = tx.Exec(s)
			if err != nil { tx.Rollback(); return err }
		}

		err = tx.Commit()
		if err != nil { tx.Rollback(); return err }
	}

	return nil
}
