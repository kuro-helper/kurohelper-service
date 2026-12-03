package kurohelperservice

import (
	"slices"
	"testing"
)

func TestIsEnglish(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input rune
		want  bool
	}{
		{name: "first uppercase letter", input: 'A', want: true},
		{name: "last uppercase letter", input: 'Z', want: true},
		{name: "first lowercase letter", input: 'a', want: true},
		{name: "last lowercase letter", input: 'z', want: true},
		{name: "middle uppercase letter", input: 'M', want: true},
		{name: "middle lowercase letter", input: 'm', want: true},
		{name: "before uppercase range", input: '@'},
		{name: "after uppercase range", input: '['},
		{name: "before lowercase range", input: '`'},
		{name: "after lowercase range", input: '{'},
		{name: "digit", input: '5'},
		{name: "space", input: ' '},
		{name: "newline", input: '\n'},
		{name: "null", input: 0},
		{name: "negative rune", input: -1},
		{name: "Chinese", input: '學'},
		{name: "kana", input: 'あ'},
		{name: "accented Latin letter", input: 'é'},
		{name: "fullwidth Latin letter", input: 'Ａ'},
		{name: "emoji", input: '🎵'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEnglish(tt.input); got != tt.want {
				t.Fatalf("IsEnglish(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func TestGetStringValue(t *testing.T) {
	t.Parallel()
	type namedString string
	text := "hello"
	var nilString *string
	tests := []struct {
		name  string
		input any
		want  string
	}{
		{name: "string", input: "hello", want: "hello"},
		{name: "empty string", input: "", want: ""},
		{name: "Unicode string", input: "音樂🎵", want: "音樂🎵"},
		{name: "preserve whitespace", input: " hello\n\t", want: " hello\n\t"},
		{name: "nil", input: nil, want: "wrong type"},
		{name: "typed nil", input: nilString, want: "wrong type"},
		{name: "integer", input: 123, want: "wrong type"},
		{name: "boolean", input: true, want: "wrong type"},
		{name: "bytes", input: []byte("hello"), want: "wrong type"},
		{name: "string pointer", input: &text, want: "wrong type"},
		{name: "distinct named string type", input: namedString("hello"), want: "wrong type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetStringValue(tt.input); got != tt.want {
				t.Fatalf("GetStringValue(%#v) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "HTTP", input: "http://example.com", want: true},
		{name: "HTTPS", input: "https://example.com", want: true},
		{name: "path query and fragment", input: "https://example.com/path?q=value#section", want: true},
		{name: "surrounding whitespace", input: " \thttps://example.com\n", want: true},
		{name: "uppercase scheme", input: "HTTPS://example.com", want: true},
		{name: "encoded path", input: "https://example.com/a%20b", want: true},
		{name: "Unicode host and path", input: "https://例子.測試/遊戲", want: true},
		{name: "localhost with port", input: "http://localhost:3000", want: true},
		{name: "IPv4 address", input: "http://127.0.0.1:8080/path", want: true},
		{name: "IPv6 address", input: "https://[::1]:8080/path", want: true},
		{name: "empty string", input: ""},
		{name: "whitespace only", input: " \t\n"},
		{name: "missing scheme", input: "example.com"},
		{name: "relative path", input: "/guide/start"},
		{name: "scheme relative", input: "//example.com/path"},
		{name: "missing host", input: "https://"},
		{name: "path without host", input: "https:///path"},
		{name: "opaque URL without host", input: "https:example.com"},
		{name: "FTP scheme", input: "ftp://example.com/file"},
		{name: "file scheme", input: "file:///tmp/file"},
		{name: "JavaScript scheme", input: "javascript:alert(1)"},
		{name: "data scheme", input: "data:text/plain,hello"},
		{name: "invalid escape", input: "https://example.com/%zz"},
		{name: "space in host", input: "https://exa mple.com"},
		{name: "invalid port", input: "https://example.com:abc"},
		{name: "unclosed IPv6 address", input: "http://[::1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidURL(tt.input); got != tt.want {
				t.Fatalf("IsValidURL(%q) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}

func TestDistinct(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{name: "nil input", input: nil, want: []int{}},
		{name: "empty input", input: []int{}, want: []int{}},
		{name: "single element", input: []int{7}, want: []int{7}},
		{name: "unique elements", input: []int{3, 1, 2}, want: []int{3, 1, 2}},
		{name: "identical elements", input: []int{7, 7, 7}, want: []int{7}},
		{name: "preserve first occurrence order", input: []int{2, 1, 2, 3, 1, 0}, want: []int{2, 1, 3, 0}},
		{name: "negative values and zero", input: []int{0, -1, 0, -2, -1}, want: []int{0, -1, -2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkDistinct(t, tt.input, tt.want)
		})
	}
	t.Run("strings are case sensitive", func(t *testing.T) {
		checkDistinct(t, []string{"A", "a", "A", "", "a", ""}, []string{"A", "a", ""})
	})
	t.Run("Unicode strings", func(t *testing.T) {
		checkDistinct(t, []string{"音樂", "音楽", "音樂", "🎵", "🎵"}, []string{"音樂", "音楽", "🎵"})
	})
	t.Run("comparable structs", func(t *testing.T) {
		type game struct{ name, platform string }
		checkDistinct(t,
			[]game{{"AIR", "PC"}, {"AIR", "Switch"}, {"AIR", "PC"}},
			[]game{{"AIR", "PC"}, {"AIR", "Switch"}},
		)
	})
}

func checkDistinct[T comparable](t *testing.T, input, want []T) {
	t.Helper()
	before := slices.Clone(input)
	if got := Distinct(input); !slices.Equal(got, want) {
		t.Fatalf("Distinct(%v) = %v, want %v", input, got, want)
	}
	if !slices.Equal(input, before) {
		t.Fatalf("Distinct modified input: got %v, original %v", input, before)
	}
}
