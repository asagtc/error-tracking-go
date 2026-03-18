package oncall

import "sync"

// Scope holds contextual data (user, tags, extra) that is applied to events.
type Scope struct {
	mu    sync.RWMutex
	user  *User
	tags  map[string]string
	extra map[string]interface{}
}

// newScope creates a new empty Scope.
func newScope() *Scope {
	return &Scope{
		tags:  make(map[string]string),
		extra: make(map[string]interface{}),
	}
}

// SetUser sets user context.
func (s *Scope) SetUser(id, email, username string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := &User{}
	hasData := false
	if id != "" {
		user.ID = id
		hasData = true
	}
	if email != "" {
		user.Email = email
		hasData = true
	}
	if username != "" {
		user.Username = username
		hasData = true
	}
	if hasData {
		s.user = user
	} else {
		s.user = nil
	}
}

// SetTag sets a tag key-value pair.
func (s *Scope) SetTag(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tags[key] = value
}

// SetExtra sets an extra key-value pair.
func (s *Scope) SetExtra(key string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.extra[key] = value
}

// ApplyToEvent applies all scope data to an event.
func (s *Scope) ApplyToEvent(event *Event) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.user != nil {
		event.User = &User{
			ID:       s.user.ID,
			Email:    s.user.Email,
			Username: s.user.Username,
		}
	}

	for k, v := range s.tags {
		event.Tags[k] = v
	}

	for k, v := range s.extra {
		event.Extra[k] = v
	}
}

// Clear resets all scope data.
func (s *Scope) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.user = nil
	s.tags = make(map[string]string)
	s.extra = make(map[string]interface{})
}
