package queries

import (
	"ofam.dev/o-csv/subsystems/values"
	"regexp"
	"strings"
	"unicode"
)

// Matchers are pure atomic capabilities; catalog records select implementations.
type substring struct{ pattern string }

func Substring() values.Matcher { return substring{} }
func (s substring) Compile(pattern string) (values.Matcher, error) {
	return substring{pattern: strings.ToLower(pattern)}, nil
}
func (s substring) Match(text string) bool { return strings.Contains(strings.ToLower(text), s.pattern) }

type fuzzy struct{ pattern []rune }

func Fuzzy() values.Matcher { return fuzzy{} }
func (f fuzzy) Compile(pattern string) (values.Matcher, error) {
	return fuzzy{pattern: []rune(strings.ToLower(pattern))}, nil
}
func (f fuzzy) Match(text string) bool {
	at := 0
	for _, r := range text {
		if at < len(f.pattern) && unicode.ToLower(r) == f.pattern[at] {
			at++
		}
	}
	return at == len(f.pattern)
}

type regex struct{ expression *regexp.Regexp }

func Regex() values.Matcher { return regex{} }
func (r regex) Compile(pattern string) (values.Matcher, error) {
	expression, err := regexp.Compile("(?i)" + pattern)
	return regex{expression: expression}, err
}
func (r regex) Match(text string) bool { return r.expression != nil && r.expression.MatchString(text) }
