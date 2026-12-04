package models

// Handles DB operations relating to the [Entry]-`entries` struct interface.

import "database/sql"

// Struct interface with the `entries` table.
// The [Entry.Time] field is not passed by the POST form, so it is skipped.
type Entry struct {
  Time    int64   `db:"time"    schema:"-"       validate:"omitempty"`
  Name    string  `db:"name"    schema:"name"    validate:"required,alphanumspace,gte=4,lte=32"`
  Email   *string `db:"email"   schema:"email"   validate:"omitzero,email,lte=64"`
  Website *string `db:"website" schema:"website" validate:"omitzero,url,lte=64"`
  Comment string  `db:"comment" schema:"comment" validate:"required"`
}

const (
  _ENTRIES = "entries"  // Name of the table

  // Table field names

  _ENT_TIME = "time"
  _ENT_NAME = "name"
  _ENT_MAIL = "email"
  _ENT_SITE = "website"
  _ENT_COMT = "comment"
)

// Attempts to insert a new [Entry] into the `entries` table.
func InsertEntry(entry Entry) error {
  _, err := _DB.NamedExec(
    "INSERT INTO "+_ENTRIES+"("+_ENT_TIME+","+_ENT_NAME+","+_ENT_MAIL+","+
      _ENT_SITE+","+_ENT_COMT+") "+
    "VALUES (:"+_ENT_TIME+",:"+_ENT_NAME+",:"+_ENT_MAIL+",:"+_ENT_SITE+",:"+
      _ENT_COMT+")",
    &entry,
  )
  return err
}

/*
Attempts to retrieve a slice of `limit` [Entry] elements, starting at `offset`,
ordered by time in a descending fashion.

The return value `hasNext` will be true if the query detected there to be more
elements after the current selection.
*/
func GetEntries(offset, limit int) (entries []Entry, hasNext bool, err error) {
  err = _DB.Select(&entries,
    "SELECT "+_ENT_TIME+","+_ENT_NAME+","+_ENT_MAIL+","+_ENT_MAIL+","+
      _ENT_SITE+","+_ENT_COMT+" "+
    "FROM "+_ENTRIES+" "+
    "ORDER BY "+_ENT_TIME+" DESC "+
    "LIMIT ? OFFSET ?",
    limit+1, offset,
  )
  if err != nil {
    if err == sql.ErrNoRows { err = nil }
    return []Entry{}, false, err
  }
  if limit < len(entries) { return entries[:limit], true, nil }
  return entries, false, nil
}
