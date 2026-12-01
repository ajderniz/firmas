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
	_RESP_STATUS     = "response-status"
	_RESP_INV_FIELDS = "invalid-fields"
)

var (
	_Secret = ""

	_Decoder  = schema.NewDecoder()
	_Validate = validator.New(validator.WithRequiredStructEnabled())

	_Tpl *tpl.Template

	_ErrReqInfo = errors.New("Could not get request info")
	_ErrTooFast = errors.New("Form was submitted too fast")
)

func init() { _Decoder.IgnoreUnknownKeys(true) }

func serveErr(w http.ResponseWriter, status int, err error) {
	w.WriteHeader(status)
	fmt.Fprint(w, err.Error())
}

func errInternal(w http.ResponseWriter, r *http.Request, err error) {
	reqlog.Error(r, err)
	serveErr(w, http.StatusInternalServerError, errors.New(
		"Something went wrong",
	))
}

func InitTemplate() error {
	_Tpl = tpl.New("base").Funcs(tpl.FuncMap{
		"add":            add,
		"subClamp":       subClamp,
		"unixToTime":     unixToTime,
		"trimHTTPPrefix": trimHTTPPrefix,
		"joinPath":       fpath.Join,
		"itoa":           strconv.Itoa,
	}).Delims(
		cfg.Get(cfg.K_DELIML).(string),
		cfg.Get(cfg.K_DELIMR).(string),
	)

	path := cfg.Get(cfg.K_TPLPATH).(string)
	if _, err := _Tpl.ParseFiles(path); err != nil {
		if _, ok := err.(*fs.PathError); !ok { return err }
		slog.Warn("Provided template path points to nonexistent file", "path", path)
		tpl.Must(_Tpl.ParseFS(static.EFS, static.TEMPLATE))
	}

	return nil
}

func GetEntries(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(chi.URLParam(r, "page"))
	if err != nil || page < 0 { page = 0 }

	info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
	if !ok { errInternal(w, r, _ErrReqInfo); return }

	fpExists, err := models.FingerprintExists(info.FpID, time.Now().Unix())
	if err != nil { errInternal(w, r, err); return }

	pageSize := cfg.Get(cfg.K_PAGEN).(int)
	entries, hasNext, err := models.GetEntries(pageSize*page, pageSize)
	if err != nil { errInternal(w, r, err); return }

	var invFields []string
	invFields = nil
	if e, ok := r.Context().Value(_RESP_INV_FIELDS).([]string); ok {invFields = e}

	ts := strconv.FormatInt(time.Now().Unix(), 10)

	if _Secret == "" {
		secret := cfg.Get(cfg.K_SECRET).(string)

		if secret == "" {
			sPath := cfg.Get(cfg.K_SECRETF).(string)

			sData, err := os.ReadFile(sPath)
			if err != nil {
				if !errors.Is(err, os.ErrNotExist) { errInternal(w, r, err); return }

				secret, err = crypt.GenToken(32)
				if err != nil { errInternal(w, r, err); return }
				cfg.Set(cfg.K_SECRET, secret)

				err = os.WriteFile(sPath, []byte(secret), 0644)
				if err != nil { errInternal(w, r, err); return }
			} else {
				secret = string(sData)
			}
		}

		_Secret = secret
	}

	token := ts+"."+crypt.GenHash(ts, _Secret)

	var buf bytes.Buffer
	err = _Tpl.Execute(&buf, map[string]any{
		"CanComment":    !fpExists,
		"InvalidFields": invFields,
		"Route":         cfg.Get(cfg.K_ROUTE),
		"Token":         token,
		"Page":          page,
		"HasNext":       hasNext,
		"Entries":       entries,
	})
	if err != nil { errInternal(w, r, err); return }

	w.Header().Set("Content-Type", "text/html; charset=utf=8")
	if status, ok := r.Context().Value(_RESP_STATUS).(int); ok {
		w.WriteHeader(status)
	}
	buf.WriteTo(w)
}

func PostEntry(w http.ResponseWriter, r *http.Request) {
	now     := time.Now()
	nowUnix := now.Unix()

	tsStr, sig, ok := strings.Cut(r.FormValue("t"), ".")
	if !ok {
		errInternal(w, r, errors.New("Couldn't retrieve timestamp token from form"))
		return
	}
	err := crypt.CheckHash(tsStr, sig, _Secret)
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
	if nowUnix - tsUnix < 3 {
		reqlog.Error(r, _ErrTooFast)
		serveErr(w, http.StatusTooManyRequests, _ErrTooFast)
		return
	}

	info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
	if !ok { errInternal(w, r, _ErrReqInfo); return }

	fpExists, err := models.FingerprintExists(info.FpID, nowUnix)
	if err != nil { errInternal(w, r, err); return }
	if fpExists {
		reqlog.Error(r, errors.New("Fingerprint has not expired"))
		serveErr(w, http.StatusTooManyRequests, errors.New(
			"Clients can comment once a day only",
		))
		return
	}

	err = r.ParseForm()
	if err != nil { errInternal(w, r, err); return }

	entry := models.Entry{}

	err = _Decoder.Decode(&entry, r.PostForm)
	if err != nil { errInternal(w, r, err); return }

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

	err = models.InsertFingerprint(models.Fingerprint{
		ID:      info.FpID,
		Expires: now.Add(24*time.Hour).Unix(),
	})
	if err != nil { errInternal(w, r, err); return }

	http.Redirect(w, r, cfg.Get(cfg.K_ROUTE).(string), http.StatusSeeOther)
}
