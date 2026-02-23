package game

// ComputeRoundScore computes the score for a round.
// Locked dice are positive, unlocked dice are negative.
func ComputeRoundScore(dice [6]Die) int {
	score := 0
	for _, d := range dice {
		if d.Locked {
			score += d.Value
		} else {
			score -= d.Value
		}
	}
	return score
}
