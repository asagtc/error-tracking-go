package oncall

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Transport handles sending events to the OnCall API with retry and rate limiting.
type Transport struct {
	endpoint   string
	publicKey  string
	httpClient *http.Client
	debug      bool

	rateLimitedUntil time.Time
	mu               sync.Mutex

	eventCh chan *Event
	done    chan struct{}
}

// newTransport creates a new Transport and starts the background sender goroutine.
func newTransport(endpoint, publicKey string, debug bool) *Transport {
	t := &Transport{
		endpoint:  endpoint,
		publicKey: publicKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		debug:   debug,
		eventCh: make(chan *Event, 1000),
		done:    make(chan struct{}),
	}

	go t.worker()

	return t
}

// Send queues an event for background sending.
func (t *Transport) Send(event *Event) {
	select {
	case t.eventCh <- event:
	default:
		if t.debug {
			fmt.Println("[oncall] Event queue full, dropping event")
		}
	}
}

// Flush blocks until all queued events are sent or timeout is reached.
func (t *Transport) Flush(timeout time.Duration) {
	deadline := time.After(timeout)
	for {
		select {
		case <-deadline:
			return
		default:
			if len(t.eventCh) == 0 {
				// Give a small grace period for in-flight sends
				time.Sleep(100 * time.Millisecond)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func (t *Transport) worker() {
	for event := range t.eventCh {
		t.sendWithRetry(event, 3)
	}
	close(t.done)
}

func (t *Transport) sendWithRetry(event *Event, maxRetries int) {
	for attempt := 0; attempt <= maxRetries; attempt++ {
		// Check rate limiting
		t.mu.Lock()
		if time.Now().Before(t.rateLimitedUntil) {
			wait := time.Until(t.rateLimitedUntil)
			t.mu.Unlock()
			if t.debug {
				fmt.Printf("[oncall] Rate limited, waiting %v\n", wait)
			}
			time.Sleep(wait)
		} else {
			t.mu.Unlock()
		}

		err := t.doSend(event)
		if err == nil {
			return
		}

		switch e := err.(type) {
		case *rateLimitError:
			t.mu.Lock()
			t.rateLimitedUntil = time.Now().Add(e.retryAfter)
			t.mu.Unlock()
			if t.debug {
				fmt.Printf("[oncall] Rate limited for %v\n", e.retryAfter)
			}
			if attempt < maxRetries {
				time.Sleep(e.retryAfter)
			}
		case *retryableError:
			if attempt < maxRetries {
				backoff := time.Duration(1<<uint(attempt)) * 500 * time.Millisecond
				if t.debug {
					fmt.Printf("[oncall] Retrying in %v (attempt %d/%d): %v\n", backoff, attempt+1, maxRetries, e)
				}
				time.Sleep(backoff)
			} else if t.debug {
				fmt.Printf("[oncall] Failed after %d retries: %v\n", maxRetries, e)
			}
		default:
			// Non-retryable
			if t.debug {
				fmt.Printf("[oncall] Non-retryable error: %v\n", err)
			}
			return
		}
	}
}

func (t *Transport) doSend(event *Event) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("oncall: failed to marshal event: %w", err)
	}

	req, err := http.NewRequest("POST", t.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("oncall: failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+t.publicKey)
	req.Header.Set("User-Agent", "oncall-error-tracking-go/0.1.0")

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return &retryableError{msg: fmt.Sprintf("network error: %v", err)}
	}
	defer func() {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()

	if resp.StatusCode == 429 {
		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		return &rateLimitError{retryAfter: retryAfter}
	}

	if resp.StatusCode >= 500 {
		return &retryableError{msg: fmt.Sprintf("server error: %d", resp.StatusCode)}
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("client error: %d", resp.StatusCode)
	}

	return nil
}

type retryableError struct {
	msg string
}

func (e *retryableError) Error() string { return e.msg }

type rateLimitError struct {
	retryAfter time.Duration
}

func (e *rateLimitError) Error() string {
	return fmt.Sprintf("rate limited for %v", e.retryAfter)
}

func parseRetryAfter(value string) time.Duration {
	if value == "" {
		return 60 * time.Second
	}
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 60 * time.Second
	}
	return time.Duration(seconds * float64(time.Second))
}
