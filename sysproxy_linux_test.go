package sysproxy

import (
	"reflect"
	"testing"
)

func TestParseStrings(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{`@as []`, []string{}},
		{`[]`, []string{}},
		{`['localhost', '127.0.0.0/8', '::1']`, []string{"localhost", "127.0.0.0/8", "::1"}},
		{`['a','b']`, []string{"a", "b"}},
		// gsettings quotes a string that holds an apostrophe with ".
		{`["it's", 'b\\c']`, []string{"it's", `b\c`}},
		{`['it\'s', "say \"hi\""]`, []string{"it's", `say "hi"`}},
		{`['a, b', 'c]']`, []string{"a, b", "c]"}},
		{`['tab\there', 'café']`, []string{"tab\there", "café"}},
	}
	for _, test := range tests {
		got, err := parseStrings(test.text)
		if err != nil {
			t.Errorf("parseStrings(%q): %v", test.text, err)
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("parseStrings(%q) = %q, want %q", test.text, got, test.want)
		}
	}

	for _, text := range []string{``, `'a'`, `['a'`, `['a' 'b']`, `['a`, `[a]`, `['\uzzzz']`} {
		if got, err := parseStrings(text); err == nil {
			t.Errorf("parseStrings(%q) = %q, want an error", text, got)
		}
	}
}

func TestFormatStrings(t *testing.T) {
	tests := []struct {
		list []string
		want string
	}{
		{nil, `[]`},
		{[]string{""}, `[]`},
		{[]string{"a"}, `['a']`},
		// An empty entry used to leave a comma that gsettings refuses.
		{[]string{"a", ""}, `['a']`},
		{[]string{"a", "", "b"}, `['a', 'b']`},
		{[]string{"it's", `b\c`}, `['it\'s', 'b\\c']`},
	}
	for _, test := range tests {
		got := formatStrings(test.list)
		if got != test.want {
			t.Errorf("formatStrings(%q) = %s, want %s", test.list, got, test.want)
		}
		// What is written reads back the same, without the empty entries.
		back, err := parseStrings(got)
		if err != nil {
			t.Errorf("parseStrings(%s): %v", got, err)
		}
		var want []string
		for _, item := range test.list {
			if item != "" {
				want = append(want, item)
			}
		}
		if len(back) != 0 || len(want) != 0 {
			if !reflect.DeepEqual(back, want) {
				t.Errorf("parseStrings(%s) = %q, want %q", got, back, want)
			}
		}
	}
}
