package middlewares

import (
	"log"
	"net/http"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		loggedWriter := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(loggedWriter, r)
		log.Printf("request method=%s path=%s status=%d duration=%s", r.Method, r.URL.Path, loggedWriter.status, time.Since(started).Round(time.Millisecond))
	})
}
