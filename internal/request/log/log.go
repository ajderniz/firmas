package reqlog

/*
Provides logging functions that use the [req.Info] structure for more detailed
messages.
*/

import (
  "log/slog"
  "net/http"

  req "github.com/ajderniz/firmas/internal/request"
)

/*
Logs an error message using [slog.ErrorContext]. Logs the request method and
path. The request ID and source IP address are also added if a [req.Info]
struct was added to the requests's [context.Context] at key [req.REQ_INFO]
prior to this call.
*/
func Error(r *http.Request, err error) {
  if err == nil { return }
  args := []any{"method", r.Method, "path", r.URL.Path}
  if info, ok := r.Context().Value(req.REQ_INFO).(*req.Info); ok {
    args = append(args, "req", info.ID, "src", info.IPAddr)
  }
  slog.ErrorContext(r.Context(), err.Error(), args...)
}
