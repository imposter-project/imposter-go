package store

import (
	"reflect"
	"testing"
)

func TestEscapeRedisGlob(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "Plain text", value: "store:prefix.key", want: "store:prefix.key"},
		{name: "Asterisk", value: "store:*", want: `store:\*`},
		{name: "Question mark", value: "store:?", want: `store:\?`},
		{name: "Character class", value: "store:[ab]", want: `store:\[ab\]`},
		{name: "Backslash", value: `store:\`, want: `store:\\`},
		{name: "Combined metacharacters", value: `a*b?c[d]\e`, want: `a\*b\?c\[d\]\\e`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := escapeRedisGlob(test.value); got != test.want {
				t.Errorf("escapeRedisGlob(%q) = %q, want %q", test.value, got, test.want)
			}
		})
	}
}

func TestFilterRedisKeysByNamespace(t *testing.T) {
	tests := []struct {
		name      string
		keys      []string
		namespace string
		want      []string
	}{
		{
			name:      "Store namespace",
			keys:      []string{"store:one", "store:", "store-other:two", "other:three"},
			namespace: "store:",
			want:      []string{"store:one", "store:"},
		},
		{
			name:      "Literal key prefix",
			keys:      []string{"store:tenant[ab].one", "store:tenanta.two", "store:tenant[ab].three"},
			namespace: "store:tenant[ab].",
			want:      []string{"store:tenant[ab].one", "store:tenant[ab].three"},
		},
		{
			name:      "No matching keys",
			keys:      []string{"other:one", "store-other:two"},
			namespace: "store:",
			want:      []string{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := filterRedisKeysByNamespace(test.keys, test.namespace)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("filterRedisKeysByNamespace() = %q, want %q", got, test.want)
			}
		})
	}
}
