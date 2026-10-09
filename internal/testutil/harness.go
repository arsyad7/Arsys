package testutil

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

// Clock lets integration scenarios advance time without sleeping.
type Clock interface{ Now() time.Time }
type ManualClock struct {
	mu  sync.RWMutex
	now time.Time
}

func NewManualClock(at time.Time) *ManualClock { return &ManualClock{now: at} }
func (c *ManualClock) Now() time.Time          { c.mu.RLock(); defer c.mu.RUnlock(); return c.now }
func (c *ManualClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}
func (c *ManualClock) Set(at time.Time) { c.mu.Lock(); defer c.mu.Unlock(); c.now = at }

// Faults inject named deterministic failures at explicit boundaries.
type Faults struct {
	mu        sync.Mutex
	remaining map[string]int
}

func NewFaults() *Faults { return &Faults{remaining: map[string]int{}} }
func (f *Faults) FailNext(point string, count int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.remaining[point] = count
}
func (f *Faults) Hit(point string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.remaining[point] < 1 {
		return nil
	}
	f.remaining[point]--
	return fmt.Errorf("injected fault at %s", point)
}

// StubResponse is consumed in order; once exhausted, the stub returns 503.
type StubResponse struct {
	Status int
	Body   string
	Delay  time.Duration
}
type HTTPStub struct {
	Server    *httptest.Server
	mu        sync.Mutex
	responses []StubResponse
	requests  []RecordedRequest
}

// RecordedRequest is a lossless, immutable snapshot of a request received by the stub.
type RecordedRequest struct {
	Method string
	URL    string
	Header http.Header
	Body   []byte
}

func NewHTTPStub(responses ...StubResponse) *HTTPStub {
	s := &HTTPStub{responses: append([]StubResponse(nil), responses...)}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "could not read request body", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		s.mu.Lock()
		s.requests = append(s.requests, RecordedRequest{Method: r.Method, URL: r.URL.String(), Header: r.Header.Clone(), Body: append([]byte(nil), body...)})
		if len(s.responses) == 0 {
			s.mu.Unlock()
			http.Error(w, "stub responses exhausted", http.StatusServiceUnavailable)
			return
		}
		response := s.responses[0]
		s.responses = s.responses[1:]
		s.mu.Unlock()
		if response.Delay > 0 {
			time.Sleep(response.Delay)
		}
		status := response.Status
		if status == 0 {
			status = http.StatusOK
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response.Body))
	}))
	return s
}
func (s *HTTPStub) Close() { s.Server.Close() }

// RecordedRequests returns a deep copy; every received request is retained without a fixed cap.
func (s *HTTPStub) RecordedRequests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]RecordedRequest, len(s.requests))
	for i, request := range s.requests {
		result[i] = RecordedRequest{Method: request.Method, URL: request.URL, Header: request.Header.Clone(), Body: append([]byte(nil), request.Body...)}
	}
	return result
}

var (
	ErrUnsafeDatabase = errors.New("F0 database must be arsys_f0_test")
	ErrUnsafeEndpoint = errors.New("F0 database endpoint must be 127.0.0.1:55440 with the dedicated arsys_f0 user")
)
