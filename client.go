// Package oncall provides error tracking for Go applications.
//
// Usage:
//
//	import oncall "github.com/asagtc/error-tracking-go"
//
//	func main() {
//	    oncall.Init("https://<publicKey>@errors.oncallteams.com/api/<projectId>/store",
//	        oncall.WithEnvironment("production"),
//	        oncall.WithRelease("v1.0.0"),
//	    )
//	    defer oncall.Flush(5 * time.Second)
//
//	    oncall.CaptureMessage("Hello from Go!", "info")
//	}
package oncall

import (
	"crypto/rand"
	"fmt"
	"runtime"
	"sync"
	"time"
)

var (
	globalClient *Client
	globalMu     sync.RWMutex
)

// Client is the main error tracking client.
type Client struct {
	dsn         *DSN
	environment string
	release     string
	debug       bool
	scope       *Scope
	breadcrumbs *BreadcrumbBuffer
	transport   *Transport
}

// Option configures the client.
type Option func(*Client)

// WithEnvironment sets the environment tag (e.g., "production", "staging").
func WithEnvironment(env string) Option {
	return func(c *Client) {
		c.environment = env
	}
}

// WithRelease sets the release version.
func WithRelease(release string) Option {
	return func(c *Client) {
		c.release = release
	}
}

// WithDebug enables debug logging to stdout.
func WithDebug(debug bool) Option {
	return func(c *Client) {
		c.debug = debug
	}
}

// Init initializes the global client with the given DSN and options.
func Init(dsn string, opts ...Option) error {
	parsedDSN, err := ParseDSN(dsn)
	if err != nil {
		return err
	}

	client := &Client{
		dsn:         parsedDSN,
		scope:       newScope(),
		breadcrumbs: NewBreadcrumbBuffer(100),
	}

	for _, opt := range opts {
		opt(client)
	}

	client.transport = newTransport(parsedDSN.Endpoint, parsedDSN.PublicKey, client.debug)

	globalMu.Lock()
	globalClient = client
	globalMu.Unlock()

	return nil
}

// CaptureException captures an error with a stack trace.
func CaptureException(err error) string {
	globalMu.RLock()
	c := globalClient
	globalMu.RUnlock()
	if c == nil {
		return ""
	}
	return c.CaptureException(err)
}

// CaptureMessage captures a message event.
func CaptureMessage(message, level string) string {
	globalMu.RLock()
	c := globalClient
	globalMu.RUnlock()
	if c == nil {
		return ""
	}
	return c.CaptureMessage(message, level)
}

// SetUser sets user context on the global client.
func SetUser(id, email, username string) {
	globalMu.RLock()
	c := globalClient
	globalMu.RUnlock()
	if c != nil {
		c.SetUser(id, email, username)
	}
}

// SetTag sets a tag on the global client.
func SetTag(key, value string) {
	globalMu.RLock()
	c := globalClient
	globalMu.RUnlock()
	if c != nil {
		c.SetTag(key, value)
	}
}

// AddBreadcrumb adds a breadcrumb to the global client.
func AddBreadcrumb(category, message, level string, data map[string]interface{}) {
	globalMu.RLock()
	c := globalClient
	globalMu.RUnlock()
	if c != nil {
		c.AddBreadcrumb(category, message, level, data)
	}
}

// Flush waits for all pending events to be sent, up to the given timeout.
func Flush(timeout time.Duration) {
	globalMu.RLock()
	c := globalClient
	globalMu.RUnlock()
	if c != nil {
		c.Flush(timeout)
	}
}

// CaptureException captures an error with a stack trace on this client.
func (c *Client) CaptureException(err error) string {
	if err == nil {
		return ""
	}

	event := newEvent(c.environment, c.release)
	event.Level = "error"
	event.Exception = &ExceptionData{
		Type:       fmt.Sprintf("%T", err),
		Value:      err.Error(),
		Stacktrace: captureStacktrace(2),
	}

	return c.sendEvent(event)
}

// CaptureMessage captures a message event on this client.
func (c *Client) CaptureMessage(message, level string) string {
	if level == "" {
		level = "info"
	}

	event := newEvent(c.environment, c.release)
	event.Level = level
	event.Message = message
	event.Stacktrace = captureStacktrace(2)

	return c.sendEvent(event)
}

// SetUser sets user context.
func (c *Client) SetUser(id, email, username string) {
	c.scope.SetUser(id, email, username)
}

// SetTag sets a tag.
func (c *Client) SetTag(key, value string) {
	c.scope.SetTag(key, value)
}

// AddBreadcrumb adds a breadcrumb.
func (c *Client) AddBreadcrumb(category, message, level string, data map[string]interface{}) {
	c.breadcrumbs.Add(category, message, level, data)
}

// Flush waits for pending events.
func (c *Client) Flush(timeout time.Duration) {
	c.transport.Flush(timeout)
}

func (c *Client) sendEvent(event *Event) string {
	c.scope.ApplyToEvent(event)

	crumbs := c.breadcrumbs.GetAll()
	if len(crumbs) > 0 {
		event.Breadcrumbs = crumbs
	}

	if c.debug {
		fmt.Printf("[oncall] Captured event %s\n", event.EventID)
	}

	c.transport.Send(event)
	return event.EventID
}

// generateEventID creates a random 32-character hex event ID.
func generateEventID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// goVersion returns the Go runtime version.
func goVersion() string {
	return runtime.Version()
}
