package testutil

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestControllableClockAndFaults(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	clock := NewManualClock(at)
	clock.Advance(2 * time.Minute)
	if !clock.Now().Equal(at.Add(2 * time.Minute)) {
		t.Fatal("clock did not advance")
	}
	faults := NewFaults()
	faults.FailNext("db.commit", 1)
	if faults.Hit("db.commit") == nil || faults.Hit("db.commit") != nil {
		t.Fatal("fault count was not deterministic")
	}
}

func TestHTTPStubUsesLocalScriptedResponses(t *testing.T) {
	stub := NewHTTPStub(StubResponse{Status: 429, Body: "rate limited"})
	defer stub.Close()
	rsp, err := http.Get(stub.Server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer rsp.Body.Close()
	body, _ := io.ReadAll(rsp.Body)
	if rsp.StatusCode != 429 || !strings.Contains(string(body), "rate limited") {
		t.Fatalf("unexpected response %d %q", rsp.StatusCode, body)
	}
}

func TestHTTPStubRecordsMoreThanThirtyTwoRequestsWithoutLoss(t *testing.T) {
	const count = 40
	responses := make([]StubResponse, count)
	for i := range responses {
		responses[i] = StubResponse{Status: http.StatusAccepted, Body: "recorded"}
	}
	stub := NewHTTPStub(responses...)
	defer stub.Close()
	client := stub.Server.Client()
	for i := 0; i < count; i++ {
		body := fmt.Sprintf("request-%02d", i)
		request, err := http.NewRequest(http.MethodPost, stub.Server.URL+"/notify", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "text/plain")
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
		if response.StatusCode != http.StatusAccepted {
			t.Fatalf("request %d returned status %d", i, response.StatusCode)
		}
	}

	requests := stub.RecordedRequests()
	if len(requests) != count {
		t.Fatalf("expected %d recorded requests, got %d", count, len(requests))
	}
	for i, request := range requests {
		if request.Method != http.MethodPost || request.URL != "/notify" || string(request.Body) != fmt.Sprintf("request-%02d", i) {
			t.Fatalf("request %d was not faithfully recorded: %+v", i, request)
		}
		if request.Header.Get("Content-Type") != "text/plain" {
			t.Fatalf("request %d lost its content type", i)
		}
	}
}
