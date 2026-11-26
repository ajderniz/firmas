package reqlog

import (
	"log/slog"
	"net/http"

	req "github.com/ajderniz/firmas/internal/request"
)

func Error(r *http.Request, err error) {
	if err == nil { return }
	args := []any{"method", r.Method, "path", r.URL.Path}
	if info, ok := r.Context().Value(req.REQ_INFO).(*req.Info); ok {
		args = append(args, "req", info.Id, "src", info.IPAddr)
	}
	slog.ErrorContext(r.Context(), err.Error(), args...)
}
