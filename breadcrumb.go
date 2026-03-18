package oncall

import (
	"sync"
	"time"
)

// Breadcrumb represents a single breadcrumb entry.
type Breadcrumb struct {
	Timestamp float64
	Category  string
	Message   string
	Level     string
	Data      map[string]interface{}
}

// BreadcrumbBuffer is a thread-safe ring buffer for breadcrumbs.
type BreadcrumbBuffer struct {
	mu      sync.Mutex
	buffer  []Breadcrumb
	maxSize int
}

// NewBreadcrumbBuffer creates a new ring buffer with the given capacity.
func NewBreadcrumbBuffer(maxSize int) *BreadcrumbBuffer {
	return &BreadcrumbBuffer{
		buffer:  make([]Breadcrumb, 0, maxSize),
		maxSize: maxSize,
	}
}

// Add appends a breadcrumb to the buffer, evicting the oldest if full.
func (b *BreadcrumbBuffer) Add(category, message, level string, data map[string]interface{}) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if level == "" {
		level = "info"
	}

	crumb := Breadcrumb{
		Timestamp: float64(time.Now().UnixMilli()) / 1000.0,
		Category:  category,
		Message:   message,
		Level:     level,
		Data:      data,
	}

	if len(b.buffer) >= b.maxSize {
		// Shift left by one
		copy(b.buffer, b.buffer[1:])
		b.buffer[len(b.buffer)-1] = crumb
	} else {
		b.buffer = append(b.buffer, crumb)
	}
}

// GetAll returns a copy of all breadcrumbs as serializable entries.
func (b *BreadcrumbBuffer) GetAll() []BreadcrumbEntry {
	b.mu.Lock()
	defer b.mu.Unlock()

	entries := make([]BreadcrumbEntry, len(b.buffer))
	for i, crumb := range b.buffer {
		entries[i] = BreadcrumbEntry{
			Timestamp: crumb.Timestamp,
			Category:  crumb.Category,
			Message:   crumb.Message,
			Level:     crumb.Level,
			Data:      crumb.Data,
		}
	}
	return entries
}

// Clear removes all breadcrumbs.
func (b *BreadcrumbBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buffer = b.buffer[:0]
}
