package openmensa

import (
	"context"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestCanteensGet(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/canteens/7" {
			t.Errorf("path = %q, want /canteens/7", r.URL.Path)
		}
		serveFixture(t, "canteen.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	c, err := client.Canteens.Get(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != 7 {
		t.Errorf("ID = %d, want 7", c.ID)
	}
	if c.Name != "Contine" {
		t.Errorf("Name = %q, want %q", c.Name, "Contine")
	}
	if c.Coordinates.Lat != 52.383 || c.Coordinates.Lng != 9.7197 {
		t.Errorf("Coordinates = %+v, want {52.383 9.7197}", c.Coordinates)
	}
	if c.String() != "Contine" {
		t.Errorf("String = %q, want %q", c.String(), "Contine")
	}
}

func TestCanteensGetNoCoordinates(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		serveFixture(t, "canteen_nocoords.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	c, err := client.Canteens.Get(context.Background(), 104)
	if err != nil {
		t.Fatal(err)
	}
	if c.Coordinates != (Coordinates{}) {
		t.Errorf("expected zero coordinates for null, got %+v", c.Coordinates)
	}
}

func TestCanteensListQueryParams(t *testing.T) {
	var got url.Values
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		serveFixture(t, "canteens_page1.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	_, err := client.Canteens.List(context.Background(),
		Near(52.383, 9.7197, 10),
		WithHasCoordinates(true),
		WithPerPage(50),
	)
	if err != nil {
		t.Fatal(err)
	}

	checks := map[string]string{
		"near[lat]":      "52.383",
		"near[lng]":      "9.7197",
		"near[dist]":     "10",
		"hasCoordinates": "true",
		"per_page":       "50",
	}
	for key, want := range checks {
		if got.Get(key) != want {
			t.Errorf("query %q = %q, want %q", key, got.Get(key), want)
		}
	}
}

func TestCanteensListIDs(t *testing.T) {
	var got url.Values
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		serveFixture(t, "canteens_page1.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	if _, err := client.Canteens.List(context.Background(), WithIDs(6, 7, 8)); err != nil {
		t.Fatal(err)
	}
	if got.Get("ids") != "6,7,8" {
		t.Errorf("ids = %q, want %q", got.Get("ids"), "6,7,8")
	}
}

// canteensHandler serves two pages of canteens, linked via the Link header,
// and counts how many requests were made.
func canteensHandler(t *testing.T, requests *int32) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(requests, 1)
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Query().Get("page") == "" {
			w.Header().Set("Link", `<http://`+r.Host+`/canteens?page=2>; rel="next"`)
			_, _ = w.Write(fixture(t, "canteens_page1.json"))
			return
		}
		_, _ = w.Write(fixture(t, "canteens_page2.json"))
	}
}

func TestCanteensAll(t *testing.T) {
	var requests int32
	srv := newTestServer(t, canteensHandler(t, &requests))
	client := NewClient(WithEndpoint(srv.URL))

	canteens, err := client.Canteens.All(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(canteens) != 3 {
		t.Errorf("got %d canteens, want 3", len(canteens))
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("made %d requests, want 2 (one per page)", got)
	}
}

func TestCanteensIterateIsLazy(t *testing.T) {
	var requests int32
	srv := newTestServer(t, canteensHandler(t, &requests))
	client := NewClient(WithEndpoint(srv.URL))

	iter := client.Canteens.Iterate(context.Background())
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Errorf("iterator made %d requests before ranging, want 0", got)
	}

	count := 0
	for _, err := range iter {
		if err != nil {
			t.Fatal(err)
		}
		count++
		if count == 1 {
			break // stop consuming after the first canteen
		}
	}

	if count != 1 {
		t.Errorf("consumed %d items, want 1", count)
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Errorf("made %d requests after breaking early, want 1", got)
	}
}

func TestCanteensIterateError(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "" {
			w.Header().Set("Link", `<http://`+r.Host+`/canteens?page=2>; rel="next"`)
			_, _ = w.Write(fixture(t, "canteens_page1.json"))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	})
	client := NewClient(WithEndpoint(srv.URL))

	var lastErr error
	count := 0
	for _, err := range client.Canteens.Iterate(context.Background()) {
		if err != nil {
			lastErr = err
			break
		}
		count++
	}

	if lastErr == nil {
		t.Fatal("expected the iterator to surface an error")
	}
	if count != 2 {
		t.Errorf("consumed %d items before the error, want 2 (all of page 1)", count)
	}
}

func TestCanteensSearch(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		serveFixture(t, "canteens_page1.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	// Search is case-insensitive and matches on the canteen name.
	matches, err := client.Canteens.Search(context.Background(), "HANNOVER")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("got %d matches, want 1", len(matches))
	}
	if matches[0].Name != "Mensa Universität Hannover" {
		t.Errorf("matched %q, want %q", matches[0].Name, "Mensa Universität Hannover")
	}
}
