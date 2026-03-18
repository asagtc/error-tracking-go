package oncall

import "time"

// Event represents an error or message event to send to the API.
type Event struct {
	EventID     string                 `json:"event_id"`
	Timestamp   float64                `json:"timestamp"`
	Platform    string                 `json:"platform"`
	Level       string                 `json:"level"`
	Message     string                 `json:"message,omitempty"`
	Environment string                 `json:"environment,omitempty"`
	Release     string                 `json:"release,omitempty"`
	User        *User                  `json:"user,omitempty"`
	Tags        map[string]string      `json:"tags,omitempty"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
	Exception   *ExceptionData         `json:"exception,omitempty"`
	Stacktrace  *Stacktrace            `json:"stacktrace,omitempty"`
	Breadcrumbs []BreadcrumbEntry      `json:"breadcrumbs,omitempty"`
	SDK         SDKInfo                `json:"sdk"`
	Contexts    map[string]interface{} `json:"contexts,omitempty"`
}

// ExceptionData holds exception type, value, and stack trace.
type ExceptionData struct {
	Type       string      `json:"type"`
	Value      string      `json:"value"`
	Stacktrace *Stacktrace `json:"stacktrace,omitempty"`
}

// Stacktrace holds a list of stack frames.
type Stacktrace struct {
	Frames []StackFrame `json:"frames"`
}

// StackFrame represents a single frame in a stack trace.
type StackFrame struct {
	Filename    string `json:"filename"`
	Function    string `json:"function"`
	Lineno      int    `json:"lineno"`
	ContextLine string `json:"context_line,omitempty"`
}

// User holds user context information.
type User struct {
	ID       string `json:"id,omitempty"`
	Email    string `json:"email,omitempty"`
	Username string `json:"username,omitempty"`
}

// BreadcrumbEntry is the serializable form of a breadcrumb.
type BreadcrumbEntry struct {
	Timestamp float64                `json:"timestamp"`
	Category  string                 `json:"category,omitempty"`
	Message   string                 `json:"message,omitempty"`
	Level     string                 `json:"level"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// SDKInfo identifies the SDK.
type SDKInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// newEvent creates a base event with common fields populated.
func newEvent(environment, release string) *Event {
	return &Event{
		EventID:     generateEventID(),
		Timestamp:   float64(time.Now().UnixMilli()) / 1000.0,
		Platform:    "go",
		Environment: environment,
		Release:     release,
		Tags:        make(map[string]string),
		Extra:       make(map[string]interface{}),
		SDK: SDKInfo{
			Name:    "oncall-error-tracking-go",
			Version: "0.1.0",
		},
		Contexts: map[string]interface{}{
			"runtime": map[string]string{
				"name":    "go",
				"version": goVersion(),
			},
		},
	}
}
