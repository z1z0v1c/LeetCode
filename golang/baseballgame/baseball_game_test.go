package baseballgame

import "testing"

func TestCalPoints(t *testing.T) {
	tests := []struct {
		name       string
		operations []string
		want       int
	}{
		{
			name:       "cancel double and sum",
			operations: []string{"5", "2", "C", "D", "+"},
			want:       30,
		},
		{
			name:       "negative scores and repeated sums",
			operations: []string{"5", "-2", "4", "C", "D", "9", "+", "+"},
			want:       27,
		},
		{
			name:       "cancel the only score",
			operations: []string{"1", "C"},
			want:       0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := calPoints(test.operations); got != test.want {
				t.Errorf("calPoints(%v) = %d; want %d", test.operations, got, test.want)
			}
		})
	}
}
