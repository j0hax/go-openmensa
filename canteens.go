package openmensa

import (
	"context"
	"fmt"
	"iter"
	"net/url"
	"strconv"
	"strings"

	json "encoding/json/v2"
)

// Canteen is a cafeteria, mensa, or cafe listed on OpenMensa.
type Canteen struct {
	// ID is the unique identifier of the canteen.
	ID int `json:"id"`
	// Name is the name of the canteen.
	Name string `json:"name"`
	// City is the city in which the canteen is located.
	City string `json:"city"`
	// Address is the street address of the canteen.
	Address string `json:"address"`
	// Coordinates are the geographic coordinates of the canteen.
	// Canteens without coordinates in the API response have the zero value.
	Coordinates Coordinates `json:"coordinates"`
}

// String returns the canteen's name.
func (c Canteen) String() string { return c.Name }

// Coordinates is a geographic position, given as latitude and longitude.
type Coordinates struct {
	// Lat is the latitude in degrees.
	Lat float64
	// Lng is the longitude in degrees.
	Lng float64
}

// UnmarshalJSON decodes a "[lat, lng]" JSON array.
// A JSON null leaves the coordinates at their zero value.
func (c *Coordinates) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var pair [2]float64
	if err := json.Unmarshal(data, &pair); err != nil {
		return fmt.Errorf("decode coordinates: %w", err)
	}
	c.Lat, c.Lng = pair[0], pair[1]
	return nil
}

// CanteensService handles requests related to canteens.
//
// Get it from [Client.Canteens].
type CanteensService struct {
	client *Client
}

// CanteensOption configures a canteen listing request.
type CanteensOption func(*canteensQuery)

type canteensQuery struct {
	near           *[3]float64 // [lat, lng, dist]
	ids            []int
	hasCoordinates *bool
	perPage        int
}

// Near restricts the result to canteens near the given position.
// dist is the search radius in kilometres.
func Near(lat, lng, dist float64) CanteensOption {
	return func(q *canteensQuery) {
		q.near = &[3]float64{lat, lng, dist}
	}
}

// WithIDs restricts the result to the canteens with the given IDs.
func WithIDs(ids ...int) CanteensOption {
	return func(q *canteensQuery) { q.ids = ids }
}

// WithHasCoordinates restricts the result to canteens that do (yes is
// true) or do not (yes is false) have coordinates.
func WithHasCoordinates(yes bool) CanteensOption {
	return func(q *canteensQuery) { q.hasCoordinates = &yes }
}

// WithPerPage sets the maximum number of canteens returned per page.
// The API caps this value; requesting more does not cause an error.
func WithPerPage(n int) CanteensOption {
	return func(q *canteensQuery) { q.perPage = n }
}

// values renders the query as URL parameters.
func (q *canteensQuery) values() url.Values {
	v := url.Values{}
	if q.near != nil {
		v.Set("near[lat]", strconv.FormatFloat(q.near[0], 'f', -1, 64))
		v.Set("near[lng]", strconv.FormatFloat(q.near[1], 'f', -1, 64))
		v.Set("near[dist]", strconv.FormatFloat(q.near[2], 'f', -1, 64))
	}
	if len(q.ids) > 0 {
		ids := make([]string, len(q.ids))
		for i, id := range q.ids {
			ids[i] = strconv.Itoa(id)
		}
		v.Set("ids", strings.Join(ids, ","))
	}
	if q.hasCoordinates != nil {
		v.Set("hasCoordinates", strconv.FormatBool(*q.hasCoordinates))
	}
	if q.perPage > 0 {
		v.Set("per_page", strconv.Itoa(q.perPage))
	}
	return v
}

// Get returns the canteen with the given ID.
func (s *CanteensService) Get(ctx context.Context, id int) (*Canteen, error) {
	var canteen Canteen
	if err := s.client.get(ctx, "canteens/"+strconv.Itoa(id), nil, &canteen); err != nil {
		return nil, fmt.Errorf("retrieve canteen %d: %w", id, err)
	}
	return &canteen, nil
}

// listURL builds the absolute URL for a canteen listing request.
func (s *CanteensService) listURL(opts ...CanteensOption) (string, error) {
	q := &canteensQuery{}
	for _, opt := range opts {
		opt(q)
	}
	return buildURL(s.client.endpoint, q.values(), "canteens")
}

// List returns the first page of canteens matching the given options.
//
// Most callers want [CanteensService.All], which transparently follows
// pagination and returns every matching canteen.
func (s *CanteensService) List(ctx context.Context, opts ...CanteensOption) ([]Canteen, error) {
	u, err := s.listURL(opts...)
	if err != nil {
		return nil, err
	}
	var canteens []Canteen
	if _, err := s.client.getPage(ctx, u, &canteens); err != nil {
		return nil, fmt.Errorf("list canteens: %w", err)
	}
	return canteens, nil
}

// All returns every canteen matching the given options, transparently
// following pagination.
func (s *CanteensService) All(ctx context.Context, opts ...CanteensOption) ([]Canteen, error) {
	var result []Canteen
	for canteen, err := range s.Iterate(ctx, opts...) {
		if err != nil {
			return nil, err
		}
		result = append(result, canteen)
	}
	return result, nil
}

// Iterate returns a lazy iterator over all canteens matching the given
// options.
//
// Pages are fetched on demand, so iteration stops as soon as the loop body
// stops consuming values, and the context cancels any in-flight request.
// The iterator yields each canteen with a nil error; on failure it yields
// the zero Canteen together with a non-nil error and then stops.
func (s *CanteensService) Iterate(ctx context.Context, opts ...CanteensOption) iter.Seq2[Canteen, error] {
	return func(yield func(Canteen, error) bool) {
		u, err := s.listURL(opts...)
		if err != nil {
			yield(Canteen{}, err)
			return
		}

		for u != "" {
			var canteens []Canteen
			u, err = s.client.getPage(ctx, u, &canteens)
			if err != nil {
				yield(Canteen{}, fmt.Errorf("list canteens: %w", err))
				return
			}
			for _, canteen := range canteens {
				if !yield(canteen, nil) {
					return
				}
			}
		}
	}
}

// Search returns all canteens whose name contains pattern, compared
// case-insensitively.
//
// The OpenMensa API offers no text search, so this downloads every canteen
// via [CanteensService.All] and filters the results client-side.
func (s *CanteensService) Search(ctx context.Context, pattern string) ([]Canteen, error) {
	all, err := s.All(ctx)
	if err != nil {
		return nil, err
	}

	needle := strings.ToLower(pattern)
	var matches []Canteen
	for _, canteen := range all {
		if strings.Contains(strings.ToLower(canteen.Name), needle) {
			matches = append(matches, canteen)
		}
	}
	return matches, nil
}
