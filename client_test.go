package openmensa

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestNewClientDefaults(t *testing.T) {
	c := NewClient()

	if c.endpoint != defaultEndpoint {
		t.Errorf("endpoint = %q, want %q", c.endpoint, defaultEndpoint)
	}
	if want := "go-openmensa/" + ResolvedVersion(); c.userAgent != want {
		t.Errorf("userAgent = %q, want %q", c.userAgent, want)
	}
	if c.http.Timeout != defaultTimeout {
		t.Errorf("timeout = %v, want %v", c.http.Timeout, defaultTimeout)
	}
	if c.Canteens == nil || c.Days == nil || c.Meals == nil {
		t.Error("services were not initialized")
	}
}

func TestClientOptions(t *testing.T) {
	hc := &http.Client{}
	c := NewClient(
		WithHTTPClient(hc),
		WithEndpoint("https://example.test/api"),
		WithUserAgent("test-agent/1.0"),
	)

	if c.http != hc {
		t.Error("WithHTTPClient was not applied")
	}
	if c.endpoint != "https://example.test/api" {
		t.Errorf("endpoint = %q", c.endpoint)
	}
	if c.userAgent != "test-agent/1.0" {
		t.Errorf("userAgent = %q", c.userAgent)
	}
}

func TestUserAgentSent(t *testing.T) {
	var gotAgent string
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotAgent = r.Header.Get("User-Agent")
		serveFixture(t, "canteen.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	if _, err := client.Canteens.Get(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
	if want := "go-openmensa/" + ResolvedVersion(); gotAgent != want {
		t.Errorf("User-Agent = %q, want %q", gotAgent, want)
	}
}

func TestGetNotFound(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message": "Canteen not found"}`))
	})
	client := NewClient(WithEndpoint(srv.URL))

	_, err := client.Canteens.Get(context.Background(), 999)
	if err == nil {
		t.Fatal("expected an error for a 404 response")
	}
	if !IsNotFound(err) {
		t.Errorf("IsNotFound = false, want true (err: %v)", err)
	}

	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("errors.As(*Error) failed: %v", err)
	}
	if e.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want 404", e.StatusCode)
	}
	if e.Message != "Canteen not found" {
		t.Errorf("Message = %q, want %q", e.Message, "Canteen not found")
	}
	if e.Method != http.MethodGet {
		t.Errorf("Method = %q, want GET", e.Method)
	}
}

func TestGetServerError(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	})
	client := NewClient(WithEndpoint(srv.URL))

	_, err := client.Canteens.Get(context.Background(), 7)
	if err == nil {
		t.Fatal("expected an error for a 500 response")
	}
	if IsNotFound(err) {
		t.Error("IsNotFound = true for a 500 response")
	}

	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("errors.As(*Error) failed: %v", err)
	}
	if e.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want 500", e.StatusCode)
	}
	if e.Message != "boom" {
		t.Errorf("Message = %q, want %q", e.Message, "boom")
	}
}

func TestGetInvalidContentType(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>not json</html>"))
	})
	client := NewClient(WithEndpoint(srv.URL))

	if _, err := client.Canteens.Get(context.Background(), 7); err == nil {
		t.Fatal("expected an error for a non-JSON content type")
	}
}

func TestGetInvalidJSON(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{not valid json`))
	})
	client := NewClient(WithEndpoint(srv.URL))

	if _, err := client.Canteens.Get(context.Background(), 7); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}
