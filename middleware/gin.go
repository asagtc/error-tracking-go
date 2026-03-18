package middleware

import (
	"fmt"
	"net/http"

	oncall "github.com/asagtc/error-tracking-go"
)

// GinContext is a minimal interface matching gin.Context to avoid importing gin.
type GinContext interface {
	Next()
	Request() *http.Request
	AbortWithStatus(code int)
}

// OnCallGinRecovery returns a Gin middleware function that recovers from panics
// and captures them with OnCall Error Tracking.
//
// Usage:
//
//	r := gin.New()
//	r.Use(func(c *gin.Context) {
//	    middleware.GinRecover(c)
//	})
//
// Or use the raw handler directly with gin's Use():
//
//	r.Use(middleware.GinRecoverHandler())
func GinRecoverHandler() interface{} {
	// Returns an interface{} that is a func(*gin.Context) when type-asserted.
	// This avoids importing gin as a dependency.
	// Users should cast or use GinRecover directly.
	return func(c interface{}) {
		if gc, ok := c.(interface {
			Next()
			GetRequest() *http.Request
			AbortWithStatus(int)
		}); ok {
			defer func() {
				if err := recover(); err != nil {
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
					gc.AbortWithStatus(http.StatusInternalServerError)
				}
			}()
			gc.Next()
		}
	}
}

// GinRecoverMiddleware is a ready-to-use function matching gin.HandlerFunc signature.
// Import this package and use:
//
//	import ginmw "github.com/asagtc/error-tracking-go/middleware"
//
//	// In your gin setup, wrap as a gin.HandlerFunc:
//	r.Use(func(c *gin.Context) {
//	    ginmw.GinRecover(c.Writer, c.Request, c)
//	})
func GinRecover(w http.ResponseWriter, r *http.Request, next func()) {
	defer func() {
		if err := recover(); err != nil {
			oncall.AddBreadcrumb("http", fmt.Sprintf("%s %s", r.Method, r.URL.Path), "error", map[string]interface{}{
				"method": r.Method,
				"url":    r.URL.String(),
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

	next()
}
