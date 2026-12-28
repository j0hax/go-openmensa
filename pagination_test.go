package openmensa

import "testing"

func TestNextPageURL(t *testing.T) {
	tests := []struct {
		name string
		link string
		want string
	}{
		{"empty", "", ""},
		{"next only", `<https://api.example/canteens?page=2>; rel="next"`, "https://api.example/canteens?page=2"},
		{
			"next with prev and last",
			`<https://api.example/canteens?page=3>; rel="next", <https://api.example/canteens?page=1>; rel="prev", <https://api.example/canteens?page=5>; rel="last"`,
			"https://api.example/canteens?page=3",
		},
		{"unquoted rel", `<https://api.example/canteens?page=2>; rel=next`, "https://api.example/canteens?page=2"},
		{"no next", `<https://api.example/canteens?page=5>; rel="last"`, ""},
		{"next with extra attribute", `<https://api.example/canteens?page=2>; rel="next"; type="application/json"`, "https://api.example/canteens?page=2"},
		{"case insensitive", `<https://api.example/canteens?page=2>; REL="NEXT"`, "https://api.example/canteens?page=2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextPageURL(tt.link); got != tt.want {
				t.Errorf("nextPageURL(%q) = %q, want %q", tt.link, got, tt.want)
			}
		})
	}
}
