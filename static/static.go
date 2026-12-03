// Package `static` embeds all files found within the `fs` directory next to it.
package static

import "embed"

const (
  _PREFIX = "fs"

  DB_SCHEMA = _PREFIX+"/schema.sql"
  TEMPLATE  = _PREFIX+"/base.tmpl"
)

//go:embed fs/*
var EFS embed.FS
