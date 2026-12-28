//go:build integration

package openmensa_test

import (
	"context"
	"testing"
	"time"

	openmensa "github.com/j0hax/go-openmensa/v2"
)

// These tests exercise the live OpenMensa API and are excluded from the
// default `go test ./...` run. Run them explicitly with:
//
//	go test -tags integration ./...

func TestIntegrationCanteens(t *testing.T) {
	client := openmensa.NewClient()

	canteens, err := client.Canteens.All(context.Background())
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(canteens) == 0 {
		t.Fatal("expected at least one canteen")
	}
	t.Logf("retrieved %d canteens", len(canteens))
}

func TestIntegrationMenu(t *testing.T) {
	client := openmensa.NewClient()
	ctx := context.Background()

	canteen, err := client.Canteens.Get(ctx, 7) // Contine, Hannover
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	meals, err := client.Meals.List(ctx, canteen.ID, time.Now())
	if openmensa.IsNotFound(err) {
		// A 404 simply means no menu is published for today, which is a
		// valid response rather than a client failure.
		t.Logf("no menu published for %s today; skipping", canteen.Name)
		return
	}
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	t.Logf("%s serves %d meals today", canteen.Name, len(meals))
}

func TestIntegrationUpcoming(t *testing.T) {
	client := openmensa.NewClient()
	ctx := context.Background()

	count := 0
	for _, err := range client.Meals.Upcoming(ctx, 7) {
		if err != nil {
			t.Fatalf("Upcoming: %v", err)
		}
		count++
		if count >= 3 {
			break
		}
	}
	t.Logf("iterated %d upcoming menus", count)
}
