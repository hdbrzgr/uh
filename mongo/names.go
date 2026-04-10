package mongo

import (
	"strings"
	"unicode"
)

// typeNameToCollection converts a Go type name to a collection name.
// It converts PascalCase to snake_case and pluralizes the result.
// Examples: "User" -> "users", "BlogPost" -> "blog_posts"
func typeNameToCollection(name string) string {
	snake := pascalToSnake(name)
	return pluralize(snake)
}

// pascalToSnake converts PascalCase to snake_case.
// Handles consecutive uppercase letters (acronyms) correctly:
// "HTTPRequest" -> "http_request", "UserID" -> "user_id"
func pascalToSnake(s string) string {
	var result strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := runes[i-1]
				if unicode.IsLower(prev) {
					result.WriteRune('_')
				} else if i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
					result.WriteRune('_')
				}
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// pluralize applies simple English pluralization rules.
func pluralize(s string) string {
	if s == "" {
		return s
	}

	if strings.HasSuffix(s, "s") || strings.HasSuffix(s, "x") ||
		strings.HasSuffix(s, "z") || strings.HasSuffix(s, "ch") ||
		strings.HasSuffix(s, "sh") {
		return s + "es"
	}

	if strings.HasSuffix(s, "y") {
		prev := s[len(s)-2]
		if !isVowel(prev) {
			return s[:len(s)-1] + "ies"
		}
		return s + "s"
	}

	if strings.HasSuffix(s, "o") {
		prev := s[len(s)-2]
		if !isVowel(prev) && len(s) < 5 {
			return s + "es"
		}
		return s + "s"
	}

	return s + "s"
}

func isVowel(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}
	return false
}
