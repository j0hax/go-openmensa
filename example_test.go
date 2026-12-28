package openmensa_test

import (
	"context"
	"fmt"
	"log"
	"time"

	openmensa "github.com/j0hax/go-openmensa/v2"
)

// ExampleNewClient shows the basic client setup and a single-canteen lookup.
func ExampleNewClient() {
	client := openmensa.NewClient()

	canteen, err := client.Canteens.Get(context.Background(), 7)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(canteen.Name, canteen.City)
}

// ExampleCanteensService_Iterate lazily walks canteens near a location,
// fetching pages only as they are consumed.
func ExampleCanteensService_Iterate() {
	client := openmensa.NewClient()

	for canteen, err := range client.Canteens.Iterate(context.Background(), openmensa.Near(52.383, 9.7197, 10)) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(canteen)
	}
}

// ExampleMealsService_List prints today's menu for a canteen.
func ExampleMealsService_List() {
	client := openmensa.NewClient()

	meals, err := client.Meals.List(context.Background(), 7, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	for _, meal := range meals {
		fmt.Printf("- %s (%.2f €)\n", meal.Name, meal.Prices["students"])
	}
}

// ExampleMealsService_Upcoming streams the menus of all upcoming open days.
func ExampleMealsService_Upcoming() {
	client := openmensa.NewClient()

	for menu, err := range client.Meals.Upcoming(context.Background(), 7) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(menu.Day, "serves", len(menu.Meals), "meals")
	}
}

// ExampleDate_String is a self-contained, runnable example.
func ExampleDate_String() {
	date := openmensa.Date{Time: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)}
	fmt.Println(date)
	// Output: 2026-12-28
}
