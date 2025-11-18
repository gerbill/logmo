package logmo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// mockHTTPServer creates a mock HTTP server that records all requests
type mockHTTPServer struct {
	server     *httptest.Server
	requests   []HttpMessage
	mu         sync.Mutex
	statusCode int
	delay      time.Duration
}

func newMockHTTPServer() *mockHTTPServer {
	m := &mockHTTPServer{
		requests:   make([]HttpMessage, 0),
		statusCode: http.StatusOK,
		delay:      0,
	}

	m.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m.delay > 0 {
			time.Sleep(m.delay)
		}

		var msg HttpMessage
		if err := json.NewDecoder(r.Body).Decode(&msg); err == nil {
			m.mu.Lock()
			m.requests = append(m.requests, msg)
			m.mu.Unlock()
		}

		w.WriteHeader(m.statusCode)
		w.Write([]byte(`{"status":"ok"}`))
	}))

	return m
}

func (m *mockHTTPServer) URL() string {
	return m.server.URL
}

func (m *mockHTTPServer) GetRequests() []HttpMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]HttpMessage, len(m.requests))
	copy(result, m.requests)
	return result
}

func (m *mockHTTPServer) RequestCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.requests)
}

func (m *mockHTTPServer) Close() {
	m.server.Close()
}

func (m *mockHTTPServer) SetStatusCode(code int) {
	m.statusCode = code
}

func (m *mockHTTPServer) SetDelay(delay time.Duration) {
	m.delay = delay
}

func TestSend(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:            mockServer.URL(),
			APIKey:         "test-api-key",
			SendTimeout:    5 * time.Second,
			SendRetries:    3,
			SendRetryDelay: 100 * time.Millisecond,
			SendWait:       50 * time.Millisecond,
			SendQueueSize:  100,
		},
	})

	// Send a message
	logger.Send("Test message")

	// Wait for message to be sent
	logger.Wait()

	// Verify request was received
	requests := mockServer.GetRequests()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}

	msg := requests[0]
	if msg.Text != "Test message" {
		t.Errorf("expected text 'Test message', got '%s'", msg.Text)
	}
	if msg.APIKey != "test-api-key" {
		t.Errorf("expected API key 'test-api-key', got '%s'", msg.APIKey)
	}
	if msg.Name != "testapp" {
		t.Errorf("expected name 'testapp', got '%s'", msg.Name)
	}
}

func TestSendWithFormatting(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			SendWait: 50 * time.Millisecond,
		},
	})

	logger.Send("Processing item %d of %d", 1, 10)
	logger.Wait()

	requests := mockServer.GetRequests()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}

	if requests[0].Text != "Processing item 1 of 10" {
		t.Errorf("expected formatted text 'Processing item 1 of 10', got '%s'", requests[0].Text)
	}
}

func TestHB(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			SendWait: 50 * time.Millisecond,
		},
	})

	// Send a heartbeat
	logger.HB(5)
	logger.Wait()

	requests := mockServer.GetRequests()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}

	msg := requests[0]
	if msg.AlertAfterMinutes != 5 {
		t.Errorf("expected AlertAfterMinutes 5, got %d", msg.AlertAfterMinutes)
	}
	if msg.Text != "" {
		t.Errorf("expected empty Text for heartbeat, got '%s'", msg.Text)
	}
	if msg.APIKey != "test-api-key" {
		t.Errorf("expected API key 'test-api-key', got '%s'", msg.APIKey)
	}
}

func TestWait(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			SendWait: 50 * time.Millisecond,
		},
	})

	// Send multiple messages
	logger.Send("Message 1")
	logger.Send("Message 2")
	logger.Send("Message 3")

	// Wait should block until all messages are sent
	start := time.Now()
	logger.Wait()
	duration := time.Since(start)

	// Verify all messages were sent
	requests := mockServer.GetRequests()
	if len(requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(requests))
	}

	// Wait should have taken some time (at least SendWait between messages)
	// Allow some margin for timing variations
	expectedMinDuration := 50 * time.Millisecond * 2 // At least 2 waits between 3 messages
	if duration < expectedMinDuration {
		t.Errorf("Wait() returned too quickly. Expected at least %v, got %v", expectedMinDuration, duration)
	}

	// Verify message order and content
	expectedTexts := []string{"Message 1", "Message 2", "Message 3"}
	for i, expected := range expectedTexts {
		if requests[i].Text != expected {
			t.Errorf("request %d: expected text '%s', got '%s'", i, expected, requests[i].Text)
		}
	}
}

func TestWaitWithEmptyQueue(t *testing.T) {
	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:    "http://example.com",
			APIKey: "test-api-key",
		},
	})

	// Wait on empty queue should return immediately
	start := time.Now()
	logger.Wait()
	duration := time.Since(start)

	if duration > 100*time.Millisecond {
		t.Errorf("Wait() on empty queue took too long: %v", duration)
	}
}

func TestWaitMultipleCalls(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			SendWait: 50 * time.Millisecond,
		},
	})

	// Send first batch
	logger.Send("First message")
	logger.Wait()

	// Send second batch
	logger.Send("Second message")
	logger.Wait()

	// Verify both messages were sent
	requests := mockServer.GetRequests()
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(requests))
	}

	if requests[0].Text != "First message" {
		t.Errorf("first request: expected 'First message', got '%s'", requests[0].Text)
	}
	if requests[1].Text != "Second message" {
		t.Errorf("second request: expected 'Second message', got '%s'", requests[1].Text)
	}
}

func TestSendAndHB(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			SendWait: 50 * time.Millisecond,
		},
	})

	// Send both a message and a heartbeat
	logger.Send("Application started")
	logger.HB(10)
	logger.Wait()

	requests := mockServer.GetRequests()
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(requests))
	}

	// Find the message and heartbeat
	var msg *HttpMessage
	var hb *HttpMessage

	for i := range requests {
		if requests[i].Text != "" {
			msg = &requests[i]
		}
		if requests[i].AlertAfterMinutes > 0 {
			hb = &requests[i]
		}
	}

	if msg == nil {
		t.Fatal("message request not found")
	}
	if msg.Text != "Application started" {
		t.Errorf("expected message text 'Application started', got '%s'", msg.Text)
	}

	if hb == nil {
		t.Fatal("heartbeat request not found")
	}
	if hb.AlertAfterMinutes != 10 {
		t.Errorf("expected heartbeat AlertAfterMinutes 10, got %d", hb.AlertAfterMinutes)
	}
}

func TestSendWithoutAPIKey(t *testing.T) {
	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL: "http://example.com",
			// APIKey is empty
		},
	})

	// Send should not panic and should not send
	logger.Send("This should not be sent")

	// Wait should return immediately since no messages were queued
	logger.Wait()
}

func TestSendWithGroupID(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			GroupID:  123,
			SendWait: 50 * time.Millisecond,
		},
	})

	logger.Send("Test message")
	logger.Wait()

	requests := mockServer.GetRequests()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}

	if requests[0].GroupID != 123 {
		t.Errorf("expected GroupID 123, got %d", requests[0].GroupID)
	}
}

func TestWaitWithSlowServer(t *testing.T) {
	mockServer := newMockHTTPServer()
	mockServer.SetDelay(100 * time.Millisecond)
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			SendWait: 10 * time.Millisecond,
		},
	})

	logger.Send("Slow message")

	start := time.Now()
	logger.Wait()
	duration := time.Since(start)

	// Should wait at least for the server delay
	if duration < 100*time.Millisecond {
		t.Errorf("Wait() returned too quickly. Expected at least 100ms, got %v", duration)
	}

	requests := mockServer.GetRequests()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}
}

func TestMultipleWaitCalls(t *testing.T) {
	mockServer := newMockHTTPServer()
	defer mockServer.Close()

	logger := New(LogmoOpts{
		LogDirPath: t.TempDir(),
		Name:       "testapp",
		HTTP: HTTPOpts{
			URL:      mockServer.URL(),
			APIKey:   "test-api-key",
			SendWait: 50 * time.Millisecond,
		},
	})

	// Scenario from user's example
	logger.Send("Application started")
	logger.HB(2)
	logger.Wait()

	logger.Send("Application finished")
	logger.Wait()

	requests := mockServer.GetRequests()
	if len(requests) != 3 {
		t.Fatalf("expected 3 requests, got %d", len(requests))
	}

	// Verify all messages were sent
	foundStarted := false
	foundFinished := false
	foundHB := false

	for _, req := range requests {
		if req.Text == "Application started" {
			foundStarted = true
		}
		if req.Text == "Application finished" {
			foundFinished = true
		}
		if req.AlertAfterMinutes == 2 {
			foundHB = true
		}
	}

	if !foundStarted {
		t.Error("'Application started' message not found")
	}
	if !foundFinished {
		t.Error("'Application finished' message not found")
	}
	if !foundHB {
		t.Error("Heartbeat message not found")
	}
}
