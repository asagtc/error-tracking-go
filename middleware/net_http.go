// Package middleware provides HTTP middleware integrations for OnCall Error Tracking.
package middleware

import (
	"fmt"
	"net/http"

	oncall "github.com/asagtc/error-tracking-go"
)

// OnCallRecover is a net/http middleware that recovers from panics,
// captures them as exceptions, and returns a 500 response.
//
// Usage:
//
//	mux := http.NewServeMux()
//	mux.HandleFunc("/", handler)
//	http.ListenAndServe(":8080", middleware.OnCallRecover(mux))
func OnCallRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				oncall.AddBreadcrumb("http", fmt.Sprintf("%s %s", r.Method, r.URL.Path), "error", map[string]interface{}{
					"method":      r.Method,
					"url":         r.URL.String(),
					"remote_addr": r.RemoteAddr,
				})

				var captureErr error
				switch v := err.(type) {
				case error:
					captureErr = v
				case string:
					captureErr = fmt.Errorf("%s", v)
				default:
					captureErr = fmt.Errorf("%v", v)
				}

				oncall.CaptureException(captureErr)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		oncall.AddBreadcrumb("http", fmt.Sprintf("%s %s", r.Method, r.URL.Path), "info", map[string]interface{}{
			"method": r.Method,
			"url":    r.URL.String(),
		})

		next.ServeHTTP(w, r)
	})
}
