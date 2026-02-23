package game

import "testing"

func TestComputeRoundScore(t *testing.T) {
	tests := []struct {
		name string
		dice [6]Die
		want int
	}{
		{
			name: "all locked",
			dice: func() [6]Die {
				d := makeDice(1, 2, 3, 4, 5, 6)
				for i := range d {
					d[i].Locked = true
				}
				return d
			}(),
			want: 21,
		},
		{
			name: "none locked",
			dice: makeDice(1, 2, 3, 4, 5, 6),
			want: -21,
		},
		{
			name: "mixed",
			dice: func() [6]Die {
				d := makeDice(3, 3, 3, 2, 4, 5)
				d[0].Locked = true
				d[1].Locked = true
				d[2].Locked = true
				return d
			}(),
			want: 3 + 3 + 3 - 2 - 4 - 5, // 9 - 11 = -2
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeRoundScore(tt.dice)
			if got != tt.want {
				t.Errorf("ComputeRoundScore = %d, want %d", got, tt.want)
			}
		})
	}
}
