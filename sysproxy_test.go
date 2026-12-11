package sysproxy

import (
	"reflect"
	"testing"
)

func TestNonEmpty(t *testing.T) {
	tests := []struct {
		list, want []string
	}{
		{nil, []string{}},
		{[]string{""}, []string{}},
		{[]string{"a", "", "b", ""}, []string{"a", "b"}},
		{[]string{"<local>"}, []string{"<local>"}},
	}
	for _, test := range tests {
		if got := nonEmpty(test.list); !reflect.DeepEqual(got, test.want) {
			t.Errorf("nonEmpty(%q) = %q, want %q", test.list, got, test.want)
		}
	}
}
