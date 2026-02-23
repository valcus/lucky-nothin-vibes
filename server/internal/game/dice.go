package game

import (
	"math/rand/v2"
)

// RollUnlocked re-rolls only unlocked dice using the provided rng.
func RollUnlocked(dice *[6]Die, rng *rand.Rand) {
	for i := range dice {
		if !dice[i].Locked {
			dice[i].Value = rng.IntN(6) + 1
		}
	}
}

// DetectStraight checks if the 6 dice form {1,2,3,4,5,6}.
func DetectStraight(dice [6]Die) bool {
	seen := [7]bool{}
	for _, d := range dice {
		if d.Value < 1 || d.Value > 6 {
			return false
		}
		seen[d.Value] = true
	}
	for v := 1; v <= 6; v++ {
		if !seen[v] {
			return false
		}
	}
	return true
}

// DetectAllMatch checks if all 6 dice show the same value.
func DetectAllMatch(dice [6]Die) bool {
	v := dice[0].Value
	for _, d := range dice[1:] {
		if d.Value != v {
			return false
		}
	}
	return true
}

// MostCommonValues returns the die value(s) tied for highest frequency
// across ALL 6 dice (locked + unlocked).
func MostCommonValues(dice [6]Die) []int {
	freq := [7]int{}
	for _, d := range dice {
		freq[d.Value]++
	}
	maxFreq := 0
	for v := 1; v <= 6; v++ {
		if freq[v] > maxFreq {
			maxFreq = freq[v]
		}
	}
	var result []int
	for v := 1; v <= 6; v++ {
		if freq[v] == maxFreq {
			result = append(result, v)
		}
	}
	return result
}

// LockByValue locks all dice showing the given value.
func LockByValue(dice *[6]Die, value int) {
	for i := range dice {
		if dice[i].Value == value {
			dice[i].Locked = true
		}
	}
}

// CountLocked returns the number of locked dice.
func CountLocked(dice [6]Die) int {
	n := 0
	for _, d := range dice {
		if d.Locked {
			n++
		}
	}
	return n
}

// AllLocked returns true if all dice are locked.
func AllLocked(dice [6]Die) bool {
	return CountLocked(dice) == NumDice
}

// LockOnlyValue unlocks all dice, then locks only dice matching the given value.
func LockOnlyValue(dice *[6]Die, value int) {
	for i := range dice {
		dice[i].Locked = dice[i].Value == value
	}
}
