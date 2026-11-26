package static

import "embed"

const (
	DB_SCHEMA = "schema.sql"
	TEMPLATE  = "base.tmpl"
)

//go:embed *
var EFS embed.FS
