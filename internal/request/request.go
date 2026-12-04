/*
Package `request` provides a middleware function to store request-related
information.
*/
package request

import (
  "context"
  "log/slog"
  "net/http"
  "sync/atomic"

  "github.com/anhnmt/go-fingerprint"
  "github.com/go-chi/httplog/v3"
)

// Request context tag to retrieve [Info] from a [context.Context].
const REQ_INFO = "request-info"

// Request-related information.
type Info struct {
  ID     uint64 // Request ID
  FpID   string // Fingerprint Id
  IPAddr string // Remote IP address
}

var nextID atomic.Uint64


/*
Retrieves a fingerprint using the [fingerprint] package. Stores useful
information into an [Info] struct and appends it to the request's
[context.Context].
*/
func Middleware(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    fp := fingerprint.NewFingerprint(r)
    info := &Info{
      ID:     nextID.Add(1),
      FpID:   fp.ID,
      IPAddr: fp.IpAddress.Value,
    }
    ctx := context.WithValue(r.Context(), REQ_INFO, info)
    httplog.SetAttrs(ctx,
      slog.Uint64("req", info.ID), slog.String("src", info.IPAddr),
    )
    next.ServeHTTP(w, r.WithContext(ctx))
  })
}
