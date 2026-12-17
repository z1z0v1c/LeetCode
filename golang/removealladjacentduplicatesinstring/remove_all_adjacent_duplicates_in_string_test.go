package removealladjacentduplicatesinstring

import "testing"

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "cascading adjacent duplicates",
			s:    "abbaca",
			want: "ca",
		},
		{
			name: "remove middle duplicate pair",
			s:    "azxxzy",
			want: "ay",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := removeDuplicates(test.s); got != test.want {
				t.Errorf("removeDuplicates(%q) = %q; want %q", test.s, got, test.want)
			}
		})
	}
}
