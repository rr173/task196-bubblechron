package httpapi

import (
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"task196-bubblechron/internal/model"
)

// domainErrorInternal panic 兜底错误。
var domainErrorInternal = model.DomainError{Code: "INTERNAL", Message: "内部服务错误"}

// loggingMiddleware 请求日志：方法、路径、状态、耗时。
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("httpapi: %s %s -> %d (%s)", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Microsecond))
	})
}

// recoverMiddleware panic 恢复：避免单个请求崩溃整个服务。
func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("httpapi: panic 恢复: %v\n%s", rec, debug.Stack())
				writeJSON(w, http.StatusInternalServerError, errorBodyFor(&domainErrorInternal))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// statusWriter 记录响应状态码。
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// corsMiddleware 允许跨域（评测脚本直接调用场景）。
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
