/*
Package `handlers` handles HTTP requests sent to the server.
*/
package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	tpl "html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	fpath "path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/schema"

	cfg "github.com/ajderniz/firmas/internal/config"
	"github.com/ajderniz/firmas/internal/models"
	req "github.com/ajderniz/firmas/internal/request"
	reqlog "github.com/ajderniz/firmas/internal/request/log"
	"github.com/ajderniz/firmas/pkg/crypt"
	"github.com/ajderniz/firmas/static"
)

const (
  // These two are keys used for passing values between handler calls through
  // [r.Contex].

  _RESP_STATUS     = "response-status"
  _RESP_INV_FIELDS = "invalid-fields" // 'INV' stands for 'invalid'

  _FK_TS = "t"  // Timestamp form key

  _TOKEN_LENGTH = 32
  _MIN_FORM_TIME = 3
)

var (
  // Loaded from a file or generated and then stored for later usage. It serves
  // to generate a timestamp token inscribed within served pages as a means to
  // verify the integrity of the timesamp itself.
  _Secret = ""

  _Decoder  = schema.NewDecoder()
  _Validate = validator.New(validator.WithRequiredStructEnabled())

  _Tpl *tpl.Template

  // This slice contains all valid form keys. Every other key is treated as a
  // honeypot field.
  _FormKeys = []string{ _FK_TS, "f1", "f2", "f3", "f4" }

  // These errors are used more than once.

  _ErrReqInfo  = errors.New("Could not get request info")
  _ErrTooFast  = errors.New("Form was submitted too fast")
)

// An additional step is required to set up the schema decoder.
func init() { _Decoder.IgnoreUnknownKeys(true) }

// Serves a plain text page to `w` with a `status` and a message from `err`.
func serveErr(w http.ResponseWriter, status int, err error) {
  w.WriteHeader(status)
  fmt.Fprint(w, err.Error())
}

// This is a shortcut to serve [http.InternalServerError].
func errInternal(w http.ResponseWriter, r *http.Request, err error) {
  reqlog.Error(r, err)
  serveErr(w, http.StatusInternalServerError, errors.New(
    "Something went wrong",
  ))
}

// This is another shortcut like [errInternal]. It doesn't even take an `err`.
func errBlocked(w http.ResponseWriter, r *http.Request) {
  reqlog.Error(r, errors.New("Client fingerprint is blocked"))
  // We respond with a 404 so as to not outright indicate that this request
  // caused a block
  serveErr(w, http.StatusNotFound, errors.New("Not found"))
}

// Yet another shortcut! This one inserts a client fingerprint into the database
// and blocks it for a month.
func blockClient(id string) error {
  return models.InsertFingerprint(models.Fingerprint{
    ID:      id,
    Blocked: true,
    Expires: time.Now().Add(30*24*time.Hour).Unix(),
  })
}

/*
Loads and parses a Go template file, and delimiters, assuming that `config` has
already loaded and the appropriate values ([cfg.K_TPLPATH], [cfg.K_DELIML], and
[cfg.K_DELIMR]) are set.

Empty delimiters are interpreted as default, and a failed read of the file at
[cfg.K_TPLPAHT] results in loading the embedded Go template (see: package
[static]).
*/
func InitTemplate() error {
  base := tpl.New("base").Funcs(tpl.FuncMap{
    "add":            add,
    "subClamp":       subClamp,
    "unixToTime":     unixToTime,
    "trimHTTPPrefix": trimHTTPPrefix,
    "joinPath":       fpath.Join,
    "itoa":           strconv.Itoa,
  })

  // If loading the file at `path` fails, we parse [static.TEMPLATE].
  path := cfg.Get(cfg.K_TPLPATH).(string)
  var err error

  if _Tpl, err = base.Clone(); err != nil { return err }
  _Tpl.Delims(
    cfg.Get(cfg.K_DELIML).(string),
    cfg.Get(cfg.K_DELIMR).(string),
  )

  if _, err := _Tpl.ParseFiles(path); err != nil {
    if _, ok := err.(*fs.PathError); !ok { return err }
    slog.Warn("Provided template path points to nonexistent file", "path", path)
    if _Tpl, err = base.Clone(); err != nil { return err }
    tpl.Must(_Tpl.ParseFS(static.EFS, static.TEMPLATE))
  }

  return nil
}

/*
Writes a page to `w`, containing a list of [cfg.K_PAGEN] entries, starting at
URL param `page` * [cfg.K_PAGEN].
*/
func GetEntries(w http.ResponseWriter, r *http.Request) {
  route := cfg.Get(cfg.K_ROUTE).(string)

  // If `page` is not provided by the URL, or it is below zero, default to zero.
  page, err := strconv.Atoi(chi.URLParam(r, "page"))
  if err != nil || page < 0 {
    http.Redirect(w, r,
      fpath.Join(r.URL.Host, route, "0"),
      http.StatusMovedPermanently,
    )
    return
  }

  nowUnix := time.Now().Unix()

  // We check the fingerprint passed in the request context to determine whether
  // to block the request and then whether to render the POST form.
  info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
  if !ok { errInternal(w, r, _ErrReqInfo); return }

  canComment := true

  fp, err := models.GetFingerprintNotExp(info.FpID, nowUnix)
  if err != nil { errInternal(w, r, err); return }
  if fp != nil {
    if fp.Blocked { errBlocked(w, r); return }
    canComment = fp.Expired(nowUnix)
  }

  pageSize := cfg.Get(cfg.K_PAGEN).(int)
  entries, hasNext, err := models.GetEntries(pageSize*page, pageSize)
  if err != nil { errInternal(w, r, err); return }

  // If `GetEntries` has been called after a failed POST request, the context
  // value at [_RESP_INV_FIELDS] will hold a slice of all field strings that
  // caused such an error.
  var invFields []string
  invFields = nil
  if e, ok := r.Context().Value(_RESP_INV_FIELDS).([]string); ok {invFields = e}

  time := strconv.FormatInt(nowUnix, 10)

  // If `_Secret` has not yet been set...,
  if _Secret == "" {
    // ..., we attempt to load it from a file at [cfg.K_SECRETF].
    sPath := cfg.Get(cfg.K_SECRETF).(string)

    sData, err := os.ReadFile(sPath)
    if err == nil { _Secret = string(sData) }

    // But even then, the file may be empty...,
    if _Secret == "" {
      // .., or reading it may have caused errors...,
      if !errors.Is(err, os.ErrNotExist) { errInternal(w, r, err); return }
      // ..., or it may not exist at all!

      // So we generate the secret...,
      _Secret, err = crypt.GenToken(_TOKEN_LENGTH)
      if err != nil { errInternal(w, r, err); return }

      // ..., and then we save it for later.
      err = os.WriteFile(sPath, []byte(_Secret), 0644)
      if err != nil { errInternal(w, r, err); return }
    }
  }

  // This here is one of the two times [_Secret] is used.
  token := time+"."+crypt.GenHash(time, _Secret)

  // The execution of the Go template may fail, so instead of writing straight
  // to `w`, we store the output to a buffer.
  var buf bytes.Buffer
  err = _Tpl.Execute(&buf, map[string]any{
    "CanComment":    canComment,
    "InvalidFields": invFields,
    "Route":         route,
    "Token":         token,
    "Page":          page,
    "HasNext":       hasNext,
    "Entries":       entries,
  })
  if err != nil { errInternal(w, r, err); return }

  // If the template was executed without errors, we can serve it.
  w.Header().Set("Content-Type", "text/html; charset=utf=8")
  if status, ok := r.Context().Value(_RESP_STATUS).(int); ok {
    w.WriteHeader(status)
  }
  buf.WriteTo(w)
}

// Responds to a POST request to post a new entry.
func PostEntry(w http.ResponseWriter, r *http.Request) {
  now     := time.Now()
  nowUnix := now.Unix()

  // We will forbid the client from posting if their exact fingerprint is found
  // in the database and it hasn't expired.
  info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
  if !ok { errInternal(w, r, _ErrReqInfo); return }

  // If the client is blocked, the response will be different.
  fp, err := models.GetFingerprintNotExp(info.FpID, nowUnix)
  if err != nil { errInternal(w, r, err); return }
  if fp != nil {
    if fp.Blocked { errBlocked(w, r); return }
    reqlog.Error(r, errors.New("Fingerprint has not expired"))
    serveErr(w, http.StatusTooManyRequests, errors.New(
      "Clients can comment once a day only",
    ))
    return
  }

  // We may not proceed without a timestamp.
  tsStr, sig, ok := strings.Cut(r.FormValue(_FK_TS), ".")
  if !ok {
    errInternal(w, r, errors.New("Couldn't retrieve timestamp token from form"))
    return
  }
  // This is the second time [_Secret] is used.
  err = crypt.CheckHash(tsStr, sig, _Secret)
  if err != nil {
    reqlog.Error(r, err)
    serveErr(w, http.StatusBadRequest, errors.New("Timestamp hash was altered"))
    return
  }
  tsUnix, err := strconv.ParseInt(tsStr, 10, 64)
  if err != nil {
    reqlog.Error(r, err)
    serveErr(w, http.StatusBadRequest, errors.New("Invalid timestamp"))
    return
  }
  // If not enough seconds have passed since the form was served,
  // the request is denied.
  if nowUnix - tsUnix < _MIN_FORM_TIME {
    reqlog.Error(r, _ErrTooFast)
    serveErr(w, http.StatusTooManyRequests, _ErrTooFast)
    return
  }

  err = r.ParseForm()
  if err != nil { errInternal(w, r, err); return }

  // Scan for unexpected form keys. If any, we block the client fingerprint for
  // a month.
  for key, values := range r.PostForm {
    if slices.Contains(_FormKeys, key) { continue }
    if 0 < len(values) && values[0] != "" {
      reqlog.Error(r, errors.New("Unexpected form key. Client will be blocked"))
      err = blockClient(info.FpID)
      if err != nil { reqlog.Error(r, err) }
      errBlocked(w, r)
      return
    }
  }

  entry := models.Entry{}

  err = _Decoder.Decode(&entry, r.PostForm)
  if err != nil { errInternal(w, r, err); return }

  // Validation errors are all used to serve the [GetEntries] page with added
  // error information.
  err = _Validate.Struct(&entry)
  if err != nil {
    reqlog.Error(r, err)
    invFields := []string{}
    for _, e := range err.(validator.ValidationErrors) {
      invFields = append(invFields, e.Field())
    }
    ctx := context.WithValue(r.Context(), _RESP_STATUS, http.StatusBadRequest)
    ctx =  context.WithValue(ctx,         _RESP_INV_FIELDS,   invFields)
    GetEntries(w, r.WithContext(ctx))
    return
  }

  entry.Time = nowUnix

  err = models.InsertEntry(entry)
  if err != nil { errInternal(w, r, err); return }

  // If the entry was properly inserted into the database, we block them from
  // commenting further today.
  err = models.InsertFingerprint(models.Fingerprint{
    ID:      info.FpID,
    Expires: now.Add(24*time.Hour).Unix(),
  })
  if err != nil { reqlog.Error(r, err) }

  // Finally, we redirect to the main route to avoid enabling another POST
  // request.
  http.Redirect(w, r, cfg.Get(cfg.K_ROUTE).(string), http.StatusSeeOther)
}

// Responds to any request that uses an unexpected method (e.g. CONNECT),
// blocking the client
func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
  reqlog.Error(r, errors.New("Method not allowed. Client will be blocked"))

  info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
  if !ok { w.WriteHeader(http.StatusNotFound); return }

  err := blockClient(info.FpID)
  if err != nil { reqlog.Error(r, err) }

  w.WriteHeader(http.StatusNotFound)
}
