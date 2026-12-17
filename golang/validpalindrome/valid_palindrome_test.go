package validpalindrome

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{
			name: "panama example",
			s:    "A man, a plan, a canal: Panama",
			want: true,
		},
		{
			name: "race a car example",
			s:    "race a car",
			want: false,
		},
		{
			name: "empty after removing non-alphanumeric characters",
			s:    " ",
			want: true,
		},
		{
			name: "digit and letter mismatch",
			s:    "0P",
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isPalindrome(test.s); got != test.want {
				t.Errorf("isPalindrome(%q) = %t; want %t", test.s, got, test.want)
			}
		})
	}
}
