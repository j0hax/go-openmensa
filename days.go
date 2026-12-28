package openmensa

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	json "encoding/json/v2"
)

// DateLayout is the simplified ISO 8601 date layout used by OpenMensa.
//
// It can be passed to [time.Format] and [time.Parse].
const DateLayout = "2006-01-02"

// Date is a calendar day as used by the OpenMensa API, formatted as
// YYYY-MM-DD.
//
// It embeds [time.Time], so all of its methods — Format, Add, Weekday, … —
// are available directly on a Date.
type Date struct {
	time.Time
}

// String returns the date in [DateLayout] format.
func (d Date) String() string { return d.Format(DateLayout) }

// UnmarshalJSON decodes a "YYYY-MM-DD" JSON string.
func (d *Date) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("decode date: %w", err)
	}
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return fmt.Errorf("invalid date %q: %w", s, err)
	}
	d.Time = t
	return nil
}

// MarshalJSON encodes the date as a "YYYY-MM-DD" JSON string.
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format(DateLayout))
}

// Day is the opening status of a canteen on a given date.
type Day struct {
	// Date is the date of operation.
	Date Date `json:"date"`
	// Closed reports whether the canteen is closed on Date.
	Closed bool `json:"closed"`
}

// String returns a human-readable description, e.g. "Open on 2026-12-28".
func (d Day) String() string {
	status := "Open"
	if d.Closed {
		status = "Closed"
	}
	return fmt.Sprintf("%s on %s", status, d.Date)
}

// DaysService handles requests related to canteen opening days.
//
// Get it from [Client.Days].
type DaysService struct {
	client *Client
}

// DaysOption configures a days listing request.
type DaysOption func(*daysQuery)

type daysQuery struct {
	start *time.Time
}

// Since restricts the result to days on or after start.
// By default the API returns days starting from the current day.
func Since(start time.Time) DaysOption {
	return func(q *daysQuery) { q.start = &start }
}

// List returns the opening days of the given canteen.
func (s *DaysService) List(ctx context.Context, canteenID int, opts ...DaysOption) ([]Day, error) {
	q := &daysQuery{}
	for _, opt := range opts {
		opt(q)
	}

	query := url.Values{}
	if q.start != nil {
		query.Set("start", q.start.Format(DateLayout))
	}

	var days []Day
	path := "canteens/" + strconv.Itoa(canteenID) + "/days"
	if err := s.client.get(ctx, path, query, &days); err != nil {
		return nil, fmt.Errorf("retrieve days for canteen %d: %w", canteenID, err)
	}
	return days, nil
}

// Get returns the opening status of the given canteen on the given date.
func (s *DaysService) Get(ctx context.Context, canteenID int, date time.Time) (*Day, error) {
	strDate := date.Format(DateLayout)
	var day Day
	path := "canteens/" + strconv.Itoa(canteenID) + "/days/" + strDate
	if err := s.client.get(ctx, path, nil, &day); err != nil {
		return nil, fmt.Errorf("retrieve day %s for canteen %d: %w", strDate, canteenID, err)
	}
	return &day, nil
}
