package openmensa

import (
	"context"
	"fmt"
	"iter"
	"strconv"
	"time"

	json "encoding/json/v2"
)

// Meal is a single menu item served by a canteen on a given day.
type Meal struct {
	// ID is the unique identifier of the meal.
	ID int `json:"id"`
	// Name is the title of the meal.
	Name string `json:"name"`
	// Category is optional category metadata, e.g. "Suppen" or "Hauptgericht".
	Category string `json:"category"`
	// Notes contains extra information such as allergen or diet labels.
	Notes []string `json:"notes"`
	// Prices maps patron groups to prices in euros.
	//
	// The set of groups varies by canteen operator; common keys are
	// "students", "employees", "others", and "pupils".
	Prices map[string]float64 `json:"prices"`
}

// String returns the meal's name.
func (m Meal) String() string { return m.Name }

// UnmarshalJSON decodes a meal, removing duplicate entries from Notes.
//
// The OpenMensa API sometimes lists the same note twice for one meal; this
// keeps the Notes slice clean. It can be dropped once the API deduplicates
// server-side.
func (m *Meal) UnmarshalJSON(data []byte) error {
	// Decode through a type alias to avoid infinite recursion.
	type mealAlias Meal
	var tmp mealAlias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*m = Meal(tmp)

	seen := make(map[string]bool, len(m.Notes))
	notes := make([]string, 0, len(m.Notes))
	for _, note := range m.Notes {
		if !seen[note] {
			seen[note] = true
			notes = append(notes, note)
		}
	}
	m.Notes = notes
	return nil
}

// Menu is the set of meals a canteen serves on a given day.
type Menu struct {
	// Day describes the opening status on the day of the menu.
	Day Day `json:"day"`
	// Meals are the meals served that day.
	Meals []Meal `json:"meals"`
}

// MealsService handles requests related to meals.
//
// Get it from [Client.Meals].
type MealsService struct {
	client *Client
}

// List returns the meals served by the given canteen on the given date.
func (s *MealsService) List(ctx context.Context, canteenID int, date time.Time) ([]Meal, error) {
	strDate := date.Format(DateLayout)
	var meals []Meal
	path := "canteens/" + strconv.Itoa(canteenID) + "/days/" + strDate + "/meals"
	if err := s.client.get(ctx, path, nil, &meals); err != nil {
		return nil, fmt.Errorf("retrieve meals for canteen %d on %s: %w", canteenID, strDate, err)
	}
	return meals, nil
}

// Get returns the meal with the given ID that the canteen serves on the
// given date.
func (s *MealsService) Get(ctx context.Context, canteenID int, date time.Time, mealID int) (*Meal, error) {
	strDate := date.Format(DateLayout)
	var meal Meal
	path := "canteens/" + strconv.Itoa(canteenID) + "/days/" + strDate + "/meals/" + strconv.Itoa(mealID)
	if err := s.client.get(ctx, path, nil, &meal); err != nil {
		return nil, fmt.Errorf("retrieve meal %d for canteen %d on %s: %w", mealID, canteenID, strDate, err)
	}
	return &meal, nil
}

// Upcoming returns a lazy iterator over the menus of all upcoming days on
// which the canteen is open.
//
// Each iteration step fetches the meals for a single day, so memory usage
// stays constant no matter how far ahead the canteen publishes its menu.
// Closed days are skipped. The iterator yields each menu with a nil error;
// on failure it yields the zero Menu together with a non-nil error and then
// stops.
func (s *MealsService) Upcoming(ctx context.Context, canteenID int) iter.Seq2[Menu, error] {
	return func(yield func(Menu, error) bool) {
		days, err := s.client.Days.List(ctx, canteenID)
		if err != nil {
			yield(Menu{}, err)
			return
		}

		for _, day := range days {
			if day.Closed {
				continue
			}
			meals, err := s.List(ctx, canteenID, day.Date.Time)
			if err != nil {
				yield(Menu{}, err)
				return
			}
			if !yield(Menu{Day: day, Meals: meals}, nil) {
				return
			}
		}
	}
}
