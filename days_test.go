package openmensa

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	json "encoding/json/v2"
)

func TestDaysList(t *testing.T) {
	var gotPath string
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		serveFixture(t, "days.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	days, err := client.Days.List(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/canteens/7/days" {
		t.Errorf("path = %q, want /canteens/7/days", gotPath)
	}
	if len(days) != 3 {
		t.Fatalf("got %d days, want 3", len(days))
	}
	if days[0].Closed {
		t.Error("first day should be open")
	}
	if !days[1].Closed {
		t.Error("second day should be closed")
	}
	if got := days[0].Date.String(); got != "2026-12-28" {
		t.Errorf("date = %q, want 2026-12-28", got)
	}
}

func TestDaysListSince(t *testing.T) {
	var got url.Values
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Query()
		serveFixture(t, "days.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if _, err := client.Days.List(context.Background(), 7, Since(start)); err != nil {
		t.Fatal(err)
	}
	if got.Get("start") != "2026-12-01" {
		t.Errorf("start = %q, want 2026-12-01", got.Get("start"))
	}
}

func TestDaysGet(t *testing.T) {
	var gotPath string
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		serveFixture(t, "day.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	day, err := client.Days.Get(context.Background(), 7, date)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/canteens/7/days/2026-12-28" {
		t.Errorf("path = %q, want /canteens/7/days/2026-12-28", gotPath)
	}
	if day.Closed {
		t.Error("expected an open day")
	}
}

func TestDateUnmarshalMarshal(t *testing.T) {
	var d Date
	if err := json.Unmarshal([]byte(`"2026-12-28"`), &d); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != "2026-12-28" {
		t.Errorf("String = %q, want 2026-12-28", got)
	}

	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"2026-12-28"` {
		t.Errorf("Marshal = %s, want %q", data, `"2026-12-28"`)
	}

	// The embedded time.Time keeps its methods available.
	if d.Year() != 2026 || d.Month() != time.December || d.Day() != 28 {
		t.Errorf("embedded time methods gave wrong result: %v", d.Time)
	}
}

func TestDayString(t *testing.T) {
	date := Date{Time: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)}

	open := Day{Date: date}
	if got := open.String(); got != "Open on 2026-12-28" {
		t.Errorf("open = %q", got)
	}

	closed := Day{Date: date, Closed: true}
	if got := closed.String(); got != "Closed on 2026-12-28" {
		t.Errorf("closed = %q", got)
	}
}
