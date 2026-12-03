package sqrtx

import "testing"

func TestMySqrt(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want int
	}{
		{
			name: "perfect square",
			x:    4,
			want: 2,
		},
		{
			name: "round down",
			x:    8,
			want: 2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := mySqrt(test.x); got != test.want {
				t.Errorf("mySqrt(%d) = %d; want %d", test.x, got, test.want)
			}
		})
	}
}
