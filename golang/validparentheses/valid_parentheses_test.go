package validparentheses

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "matching parentheses", s: "()", want: true},
		{name: "matching bracket types", s: "()[]{}", want: true},
		{name: "mismatched bracket types", s: "(]", want: false},
		{name: "properly nested brackets", s: "([])", want: true},
		{name: "incorrect bracket order", s: "([)]", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isValid(test.s); got != test.want {
				t.Errorf("isValid(%q) = %t; want %t", test.s, got, test.want)
			}
		})
	}
}
