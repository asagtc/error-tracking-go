package middleware

import (
	"fmt"
	"net/http"

	oncall "github.com/asagtc/error-tracking-go"
)

// EchoOnCallRecover returns an Echo-compatible middleware function.
// Since we avoid importing Echo as a dependency, this returns a function
// that works with Echo's middleware signature via interface.
//
// Usage with Echo:
//
//	import (
//	    "github.com/labstack/echo/v4"
//	    mw "github.com/asagtc/error-tracking-go/middleware"
//	)
//
//	e := echo.New()
//	e.Use(mw.EchoRecover())
func EchoRecover() interface{} {
	// Returns a function matching echo.MiddlewareFunc:
	// func(next echo.HandlerFunc) echo.HandlerFunc
	// where echo.HandlerFunc is func(echo.Context) error
	//
	// We use interface{} to avoid the import dependency.
	type handlerFunc = func(interface{}) error
	type middlewareFunc = func(handlerFunc) handlerFunc

	var mw middlewareFunc = func(next handlerFunc) handlerFunc {
		return func(c interface{}) error {
			// Try to extract request info from the echo.Context
			var r *http.Request
			if ctx, ok := c.(interface{ Request() *http.Request }); ok {
				r = ctx.Request()
			}

			if r != nil {
				oncall.AddBreadcrumb("http", fmt.Sprintf("%s %s", r.Method, r.URL.Path), "info", map[string]interface{}{
					"method": r.Method,
					"url":    r.URL.String(),
				})
			}

			defer func() {
				if rec := recover(); rec != nil {
					var captureErr error
					switch v := rec.(type) {
					case error:
						captureErr = v
					case string:
						captureErr = fmt.Errorf("%s", v)
					default:
						captureErr = fmt.Errorf("%v", v)
					}
					oncall.CaptureException(captureErr)

					// Return a generic error; Echo will handle the 500 response
					panic(rec) // Re-panic to let Echo's default recovery handle the response
				}
			}()

			err := next(c)
			if err != nil {
				oncall.CaptureException(err)
			}
			return err
		}
	}

	return mw
}

// EchoRecoverHTTP provides a simpler integration using standard net/http types.
// Wraps an http.Handler with panic recovery and breadcrumb tracking.
//
// Usage:
//
//	e := echo.New()
//	e.Use(echo.WrapMiddleware(middleware.EchoRecoverHTTP))
func EchoRecoverHTTP(next http.Handler) http.Handler {
	return OnCallRecover(next)
}
