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
		{
			name: "large cumulative score",
			operations: []string{
				"15788", "25148", "-24609", "24869", "D", "-23282", "14614", "-2921", "C", "-26517",
				"1891", "C", "-18324", "+", "+", "-23184", "D", "-12585", "C", "D", "7308", "-11988",
				"-16148", "+", "8834", "+", "+", "D", "19519", "+", "11289", "+", "D", "C", "-13033",
				"D", "+", "-278", "-14043", "C", "-906", "C", "28518", "C", "-29295", "-22758", "-13872",
				"-20255", "29870", "-1104",
			},
			want: -420332,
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
