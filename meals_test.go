package openmensa

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestMealsListDedupesNotes(t *testing.T) {
	var gotPath string
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		serveFixture(t, "meals.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	meals, err := client.Meals.List(context.Background(), 7, date)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/canteens/7/days/2026-12-28/meals" {
		t.Errorf("path = %q, want /canteens/7/days/2026-12-28/meals", gotPath)
	}
	if len(meals) != 2 {
		t.Fatalf("got %d meals, want 2", len(meals))
	}

	// The first meal listed "ovo-lacto-vegetabil" twice; it must be deduped.
	first := meals[0]
	occurrences := 0
	for _, note := range first.Notes {
		if note == "ovo-lacto-vegetabil" {
			occurrences++
		}
	}
	if occurrences != 1 {
		t.Errorf("note appears %d times, want 1 (dedupe failed): %v", occurrences, first.Notes)
	}
	if first.Prices["students"] != 2.3 {
		t.Errorf("students price = %v, want 2.3", first.Prices["students"])
	}
}

func TestMealsGet(t *testing.T) {
	var gotPath string
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		serveFixture(t, "meal.json")(w, r)
	})
	client := NewClient(WithEndpoint(srv.URL))

	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	meal, err := client.Meals.Get(context.Background(), 7, date, 260)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/canteens/7/days/2026-12-28/meals/260" {
		t.Errorf("path = %q, want /canteens/7/days/2026-12-28/meals/260", gotPath)
	}
	if meal.ID != 260 {
		t.Errorf("ID = %d, want 260", meal.ID)
	}
	if meal.Name != "Gemüse-Couscouspfanne" {
		t.Errorf("Name = %q", meal.Name)
	}
}

func TestMealsUpcoming(t *testing.T) {
	// days.json holds two open days and one closed day; Upcoming must skip
	// the closed one and yield a menu per open day.
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/canteens/7/days":
			_, _ = w.Write(fixture(t, "days.json"))
		case strings.HasSuffix(r.URL.Path, "/meals"):
			_, _ = w.Write(fixture(t, "meals.json"))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	})
	client := NewClient(WithEndpoint(srv.URL))

	var menus []Menu
	for menu, err := range client.Meals.Upcoming(context.Background(), 7) {
		if err != nil {
			t.Fatal(err)
		}
		menus = append(menus, menu)
	}

	if len(menus) != 2 {
		t.Fatalf("got %d menus, want 2 (closed day skipped)", len(menus))
	}
	for _, menu := range menus {
		if menu.Day.Closed {
			t.Error("a closed day appeared in Upcoming")
		}
		if len(menu.Meals) == 0 {
			t.Error("menu has no meals")
		}
	}
}
