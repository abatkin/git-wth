package util

import "testing"

func TestFirstNonEmpty(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   string
	}{
		{name: "all empty", values: []string{"", "", ""}, want: ""},
		{name: "first present", values: []string{"main", "next"}, want: "main"},
		{name: "later present", values: []string{"", "", "next"}, want: "next"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FirstNonEmpty(tt.values...); got != tt.want {
				t.Fatalf("FirstNonEmpty(%v) = %q, want %q", tt.values, got, tt.want)
			}
		})
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   string
		found  bool
	}{
		{name: "present", values: []string{"main", "next"}, want: "next", found: true},
		{name: "absent", values: []string{"main", "next"}, want: "edge", found: false},
		{name: "empty slice", values: nil, want: "main", found: false},
		{name: "duplicate value", values: []string{"main", "main"}, want: "main", found: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Contains(tt.values, tt.want); got != tt.found {
				t.Fatalf("Contains(%v, %q) = %v, want %v", tt.values, tt.want, got, tt.found)
			}
		})
	}
}

func TestPluralize(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{n: 0, want: "0 commits"},
		{n: 1, want: "1 commit"},
		{n: 2, want: "2 commits"},
	}

	for _, tt := range tests {
		if got := Pluralize(tt.n, "commit"); got != tt.want {
			t.Fatalf("Pluralize(%d, %q) = %q, want %q", tt.n, "commit", got, tt.want)
		}
	}
}
