// Package `models` handles DB interactions and interfaces with its tables.
package models

import (
  "errors"
  "os"
  "strings"

  "github.com/jmoiron/sqlx"
  _ "modernc.org/sqlite"

  cfg "github.com/ajderniz/firmas/internal/config"
  "github.com/ajderniz/firmas/static"
)

var _DB *sqlx.DB

/*
Opens the SQLite3 database file assumed to live at [cfg.K_DBPATH].
If no DB is found, creates it.
*/
func OpenDB() error {
  path := cfg.Get(cfg.K_DBPATH).(string)

  var err error

  db, err := sqlx.Open("sqlite", path)
  if err != nil { return err }
  _DB = db

  _, err = os.Stat(path)
  if err != nil {
    if !errors.Is(err, os.ErrNotExist) { return err }

    // If the DB file does not exist at `path`...,

    // ..., load the embedded schema file.
    schemaStr, err := static.EFS.ReadFile(static.DB_SCHEMA)
    if err != nil { return err }

    tx, err := _DB.Beginx()
    if err != nil { return err }

    // Split the SQL script into a slice of instuctions.
    for s := range strings.SplitSeq(string(schemaStr), ";") {
      if s == "" { continue }
      _, err = tx.Exec(s)
      if err != nil { tx.Rollback(); return err }
    }

    // On any errors, rollback.
    err = tx.Commit()
    if err != nil { tx.Rollback(); return err }
  }

  return nil
}
