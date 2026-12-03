package rangesumqueryimmutable

import "testing"

func TestNumArraySumRange(t *testing.T) {
	numArray := Constructor([]int{-2, 0, 3, -5, 2, -1})
	tests := []struct {
		left  int
		right int
		want  int
	}{
		{left: 0, right: 2, want: 1},
		{left: 2, right: 5, want: -1},
		{left: 0, right: 5, want: -3},
	}

	for _, test := range tests {
		if got := numArray.SumRange(test.left, test.right); got != test.want {
			t.Errorf("SumRange(%d, %d) = %d; want %d", test.left, test.right, got, test.want)
		}
	}
}
