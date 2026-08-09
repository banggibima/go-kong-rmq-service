package http_delivery

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/banggibima/kong-rmq-service/app/constants"
	"github.com/banggibima/kong-rmq-service/pkg/logger"
)

// RequestIDMiddleware memastikan setiap request punya X-Request-Id.
// Kalau Kong sudah mengirim header ini (misal lewat plugin correlation-id),
// dipakai apa adanya; kalau belum ada, di-generate di sini.
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get(constants.HeaderRequestID)
		if reqID == "" {
			reqID = uuid.NewString()
		}
		w.Header().Set(constants.HeaderRequestID, reqID)

		ctx := context.WithValue(r.Context(), constants.CtxKeyRequestID, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// LoggingMiddleware mencatat setiap request masuk & durasinya dalam format
// JSON terstruktur, siap ditarik Filebeat/Logstash ke Kibana.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)

		logger.Info(r.Context(), "http request", map[string]interface{}{
			"method":      r.Method,
			"path":        r.URL.Path,
			"duration_ms": time.Since(start).Milliseconds(),
			"remote_addr": r.Header.Get(constants.HeaderForwardedFor),
		})
	})
}
