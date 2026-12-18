package issubsequence

import "testing"

func TestIsSubsequence(t *testing.T) {
	tests := []struct {
		name string
		s    string
		t    string
		want bool
	}{
		{
			name: "subsequence",
			s:    "abc",
			t:    "ahbgdc",
			want: true,
		},
		{
			name: "not a subsequence",
			s:    "axc",
			t:    "ahbgdc",
			want: false,
		},
		{
			name: "empty target",
			s:    "abc",
			t:    "",
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isSubsequence(test.s, test.t); got != test.want {
				t.Errorf("isSubsequence(%q, %q) = %t; want %t", test.s, test.t, got, test.want)
			}
		})
	}
}
