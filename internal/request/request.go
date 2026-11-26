package request

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/anhnmt/go-fingerprint"
	"github.com/go-chi/httplog/v3"
)

const REQ_INFO = "request-info"

type Info struct {
	Id     uint64
	FpID   string
	IPAddr string
}

var nextID atomic.Uint64


func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fp := fingerprint.NewFingerprint(r)
		info := &Info{
			Id:     nextID.Add(1),
			FpID:   fp.ID,
			IPAddr: fp.IpAddress.Value,
		}
		ctx := context.WithValue(r.Context(), REQ_INFO, info)
		httplog.SetAttrs(ctx,
			slog.Uint64("req", info.Id), slog.String("src", info.IPAddr),
		)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
