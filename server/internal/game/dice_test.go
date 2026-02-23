package game

import (
	"math/rand/v2"
	"testing"
)

func TestRollUnlocked(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	dice := [6]Die{}
	RollUnlocked(&dice, rng)

	for i, d := range dice {
		if d.Value < 1 || d.Value > 6 {
			t.Errorf("die %d: value %d out of range", i, d.Value)
		}
	}

	// Lock some dice and verify they don't change
	dice[0].Locked = true
	dice[2].Locked = true
	old0 := dice[0].Value
	old2 := dice[2].Value
	RollUnlocked(&dice, rng)
	if dice[0].Value != old0 {
		t.Errorf("locked die 0 changed from %d to %d", old0, dice[0].Value)
	}
	if dice[2].Value != old2 {
		t.Errorf("locked die 2 changed from %d to %d", old2, dice[2].Value)
	}
}

func TestDetectStraight(t *testing.T) {
	tests := []struct {
		dice [6]Die
		want bool
	}{
		{makeDice(1, 2, 3, 4, 5, 6), true},
		{makeDice(6, 5, 4, 3, 2, 1), true},
		{makeDice(3, 1, 5, 2, 6, 4), true},
		{makeDice(1, 1, 3, 4, 5, 6), false},
		{makeDice(1, 2, 3, 4, 5, 5), false},
	}
	for i, tt := range tests {
		got := DetectStraight(tt.dice)
		if got != tt.want {
			t.Errorf("test %d: DetectStraight(%v) = %v, want %v", i, tt.dice, got, tt.want)
		}
	}
}

func TestDetectAllMatch(t *testing.T) {
	tests := []struct {
		dice [6]Die
		want bool
	}{
		{makeDice(3, 3, 3, 3, 3, 3), true},
		{makeDice(1, 1, 1, 1, 1, 1), true},
		{makeDice(3, 3, 3, 3, 3, 4), false},
	}
	for i, tt := range tests {
		got := DetectAllMatch(tt.dice)
		if got != tt.want {
			t.Errorf("test %d: DetectAllMatch(%v) = %v, want %v", i, tt.dice, got, tt.want)
		}
	}
}

func TestMostCommonValues(t *testing.T) {
	tests := []struct {
		dice [6]Die
		want []int
	}{
		{makeDice(1, 1, 1, 2, 3, 4), []int{1}},
		{makeDice(1, 1, 2, 2, 3, 4), []int{1, 2}},
		{makeDice(1, 2, 3, 4, 5, 6), []int{1, 2, 3, 4, 5, 6}},
		{makeDice(5, 5, 5, 5, 3, 3), []int{5}},
	}
	for i, tt := range tests {
		got := MostCommonValues(tt.dice)
		if !intSliceEqual(got, tt.want) {
			t.Errorf("test %d: MostCommonValues = %v, want %v", i, got, tt.want)
		}
	}
}

func TestLockByValue(t *testing.T) {
	dice := makeDice(3, 1, 3, 2, 3, 5)
	LockByValue(&dice, 3)
	for i, d := range dice {
		if d.Value == 3 && !d.Locked {
			t.Errorf("die %d (value 3) should be locked", i)
		}
		if d.Value != 3 && d.Locked {
			t.Errorf("die %d (value %d) should not be locked", i, d.Value)
		}
	}
}

func TestCountLocked(t *testing.T) {
	dice := makeDice(1, 2, 3, 4, 5, 6)
	dice[0].Locked = true
	dice[3].Locked = true
	if got := CountLocked(dice); got != 2 {
		t.Errorf("CountLocked = %d, want 2", got)
	}
}

// --- helpers ---

func makeDice(values ...int) [6]Die {
	var dice [6]Die
	for i, v := range values {
		if i >= 6 {
			break
		}
		dice[i] = Die{Value: v}
	}
	return dice
}

func intSliceEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
