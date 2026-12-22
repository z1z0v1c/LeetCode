package laststoneweight

import "testing"

func TestLastStoneWeight(t *testing.T) {
	tests := []struct {
		name   string
		stones []int
		want   int
	}{
		{
			name:   "smash until one remains",
			stones: []int{2, 7, 4, 1, 8, 1},
			want:   1,
		},
		{
			name:   "single stone",
			stones: []int{1},
			want:   1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := lastStoneWeight(test.stones); got != test.want {
				t.Errorf("lastStoneWeight(%v) = %d; want %d", test.stones, got, test.want)
			}
		})
	}
}
