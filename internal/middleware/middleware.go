// Package `middleware` provides general middleware functions
package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	cfg "github.com/ajderniz/firmas/internal/config"
	"github.com/ajderniz/firmas/internal/models"
	req "github.com/ajderniz/firmas/internal/request"
	reqlog "github.com/ajderniz/firmas/internal/request/log"
)


// Checks the request path and ensures that it begins with the server's route.
// Otherwise, blocks the client for a month
func CheckPath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, cfg.Get(cfg.K_ROUTE).(string)) {
			next.ServeHTTP(w, r)
			return
		}
		reqlog.Error(r, errors.New("Unexpected path. Client will be blocked"))

		info, ok := r.Context().Value(req.REQ_INFO).(*req.Info)
		if !ok { w.WriteHeader(http.StatusNotFound); return }

		err := models.InsertFingerprint(models.Fingerprint{
			ID:      info.FpID,
			Blocked: true,
			Expires: time.Now().Add(30*24*time.Hour).Unix(),
		})
		if err != nil { reqlog.Error(r, err) }

		w.WriteHeader(http.StatusNotFound)
	})
}
