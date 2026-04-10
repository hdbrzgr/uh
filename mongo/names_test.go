package mongo

import (
	"testing"
)

func TestPluralizeSimple(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"user", "users"},
		{"post", "posts"},
		{"category", "categories"},
		{"status", "statuses"},
		{"index", "indexes"},
		{"box", "boxes"},
		{"church", "churches"},
		{"brush", "brushes"},
		{"city", "cities"},
		{"day", "days"},
		{"hero", "heroes"},
		{"photo", "photos"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := pluralize(tt.input)
			if got != tt.want {
				t.Fatalf("pluralize(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestTypeNameToCollection(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"User", "users"},
		{"BlogPost", "blog_posts"},
		{"HTTPRequest", "http_requests"},
		{"UserID", "user_ids"},
		{"APIKey", "api_keys"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := typeNameToCollection(tt.input)
			if got != tt.want {
				t.Fatalf("typeNameToCollection(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
