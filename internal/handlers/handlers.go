package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	tpl "html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/schema"

	"github.com/ajderniz/firmas/internal/models"
	req "github.com/ajderniz/firmas/internal/request"
	reqlog "github.com/ajderniz/firmas/internal/request/log"
	"github.com/ajderniz/firmas/static"
)

const (
	_RESP_STATUS = "response-status"
	_RESP_ERRS   = "response-errors"
)

var (
	Route = ""
	PageSize = 10

	_Decoder  = schema.NewDecoder()
	_Validate = validator.New(validator.WithRequiredStructEnabled())


	_Tpl *tpl.Template

	_ErrReqInfo  = errors.New("Could not get request info")
)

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

func serveEntriesWithCode(
	w      http.ResponseWriter,
	r      *http.Request,
	status int,
	errs   []string,
) {
	ctx := context.WithValue(r.Context(), _RESP_STATUS, status)
	if errs != nil { ctx = context.WithValue(ctx, _RESP_ERRS, errs) }
	GetEntries(w, r.WithContext(ctx))
}

func InitTemplate(path string, delimLeft string, delimRight string) {
	_Tpl = tpl.New("base").Funcs(tpl.FuncMap{
		"add":            add,
		"subClamp":       subClamp,
		"unixToTime":     unixToTime,
		"trimHTTPPrefix": trimHTTPPrefix,
	})
	if delimLeft != "" {
		_Tpl = _Tpl.Delims(delimLeft, delimRight)
	}
	if path == "" {
		tpl.Must(_Tpl.ParseFS(static.EFS, static.TEMPLATE))
	} else {
		tpl.Must(_Tpl.ParseFiles(path))
	}
}

func PostEntry(w http.ResponseWriter, r *http.Request) {
	info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
	if !ok { errInternal(w, r, _ErrReqInfo); return }

	now     := time.Now()
	nowUnix := now.Unix()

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
		serveEntriesWithCode(w, r, http.StatusBadRequest, invFields)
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

	serveEntriesWithCode(w, r, http.StatusCreated, nil)
}

func GetEntries(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(chi.URLParam(r, "page"))
	if err != nil || page < 0 { page = 0 }

	info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
	if !ok { errInternal(w, r, _ErrReqInfo); return }

	fpExists, err := models.FingerprintExists(info.FpID, time.Now().Unix())
	if err != nil { errInternal(w, r, err); return }

	entries, hasNext, err := models.GetEntries(PageSize*page, PageSize)
	if err != nil { errInternal(w, r, err); return }

	var invFields []string
	invFields = nil
	if e, ok := r.Context().Value(_RESP_ERRS).([]string); ok { invFields = e }

	var buf bytes.Buffer
	err = _Tpl.Execute(&buf, map[string]any{
		"CanComment":    !fpExists,
		"InvalidFields": invFields,
		"Route":         Route,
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
