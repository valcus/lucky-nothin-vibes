package game

import (
	"fmt"
	"math/rand/v2"
)

type ActionType string

const (
	ActionStartGame      ActionType = "start_game"
	ActionRoll           ActionType = "roll"
	ActionLockChoice     ActionType = "lock_choice"
	ActionStraightChoice ActionType = "straight_choice"
	ActionAckAllMatch    ActionType = "ack_all_match"
	ActionNextTurn       ActionType = "next_turn"
	ActionLeaveGame      ActionType = "leave_game"
	ActionKickPlayer     ActionType = "kick_player"
)

type Action struct {
	Type     ActionType `json:"type"`
	PlayerID string     `json:"playerId"`
	// LockValue is used with ActionLockChoice — which die value to lock.
	LockValue int `json:"lockValue,omitempty"`
	// AddStraight is used with ActionStraightChoice — true to add 21, false to subtract 21.
	AddStraight *bool `json:"addStraight,omitempty"`
	// KickTargetID is used with ActionKickPlayer — which player to kick.
	KickTargetID string `json:"kickTargetId,omitempty"`
}

// Apply validates and applies an action to the game state.
// The caller must hold g.mu.
func (g *Game) Apply(action Action, rng *rand.Rand) error {
	switch action.Type {
	case ActionStartGame:
		return g.applyStartGame(action, rng)
	case ActionRoll:
		return g.applyRoll(action, rng)
	case ActionLockChoice:
		return g.applyLockChoice(action)
	case ActionStraightChoice:
		return g.applyStraightChoice(action)
	case ActionAckAllMatch:
		return g.applyAckAllMatch(action)
	case ActionNextTurn:
		return g.applyNextTurn(action, rng)
	case ActionLeaveGame:
		return g.applyLeaveGame(action, rng)
	case ActionKickPlayer:
		return g.applyKickPlayer(action, rng)
	default:
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
}

func (g *Game) applyStartGame(action Action, rng *rand.Rand) error {
	if g.Phase != PhaseLobby {
		return fmt.Errorf("game not in lobby phase")
	}
	p := g.PlayerByID(action.PlayerID)
	if p == nil {
		return fmt.Errorf("player not found")
	}
	if !p.IsCreator {
		return fmt.Errorf("only the creator can start the game")
	}
	if len(g.Players) < 1 {
		return fmt.Errorf("need at least 1 player")
	}

	g.Phase = PhasePlaying
	g.ActiveIndex = 0
	g.Round = RoundState{
		RoundNumber: 1,
		RollNumber:  1,
		TurnPhase:   TurnRolling,
	}
	// First roll happens automatically when the turn starts.
	RollUnlocked(&g.Round.Dice, rng)
	g.afterRoll()
	g.Version++
	return nil
}

func (g *Game) applyRoll(action Action, rng *rand.Rand) error {
	if err := g.validateActivePlayer(action.PlayerID); err != nil {
		return err
	}
	if g.Round.TurnPhase != TurnRolling {
		return fmt.Errorf("not in rolling phase")
	}
	if g.Round.RollNumber >= MaxRolls {
		return fmt.Errorf("no rolls remaining")
	}

	g.Round.RollNumber++
	RollUnlocked(&g.Round.Dice, rng)
	g.afterRoll()
	g.Version++
	return nil
}

// afterRoll checks for special conditions after a roll and transitions state accordingly.
func (g *Game) afterRoll() {
	dice := g.Round.Dice

	// Check straight (only possible on first roll when no dice are locked)
	if CountLocked(dice) == 0 && DetectStraight(dice) {
		g.Round.TurnPhase = TurnStraightChoice
		return
	}

	// Check all match
	if DetectAllMatch(dice) {
		g.Round.TurnPhase = TurnAllMatch
		return
	}

	// Find most common values (across ALL dice, locked + unlocked)
	mostCommon := MostCommonValues(dice)

	// If multiple values tied for most common → player must choose (even if some are already locked)
	if len(mostCommon) > 1 {
		g.Round.TurnPhase = TurnLocking
		return
	}

	// Single most common value — check if it's already the locked value
	val := mostCommon[0]
	alreadyLocked := true
	for _, d := range dice {
		if d.Value == val && !d.Locked {
			alreadyLocked = false
			break
		}
	}

	if alreadyLocked {
		if g.Round.RollNumber >= MaxRolls {
			g.transitionToScoring()
		}
		// else: stay in TurnRolling, player can roll again
	} else {
		LockOnlyValue(&g.Round.Dice, val)
		if AllLocked(g.Round.Dice) || g.Round.RollNumber >= MaxRolls {
			g.transitionToScoring()
		}
	}
}

func (g *Game) applyLockChoice(action Action) error {
	if err := g.validateActivePlayer(action.PlayerID); err != nil {
		return err
	}
	if g.Round.TurnPhase != TurnLocking {
		return fmt.Errorf("not in locking phase")
	}

	// Validate the chosen value is one of the tied most-common values
	mostCommon := MostCommonValues(g.Round.Dice)
	valid := false
	for _, v := range mostCommon {
		if v == action.LockValue {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid lock choice: %d", action.LockValue)
	}

	LockOnlyValue(&g.Round.Dice, action.LockValue)

	if AllLocked(g.Round.Dice) || g.Round.RollNumber >= MaxRolls {
		g.transitionToScoring()
	} else {
		g.Round.TurnPhase = TurnRolling
	}

	g.Version++
	return nil
}

func (g *Game) applyStraightChoice(action Action) error {
	if err := g.validateActivePlayer(action.PlayerID); err != nil {
		return err
	}
	if g.Round.TurnPhase != TurnStraightChoice {
		return fmt.Errorf("not in straight choice phase")
	}
	if action.AddStraight == nil {
		return fmt.Errorf("addStraight must be specified")
	}

	if *action.AddStraight {
		g.Round.RoundScore = 21
	} else {
		g.Round.RoundScore = -21
	}
	// Lock all dice for display
	for i := range g.Round.Dice {
		g.Round.Dice[i].Locked = true
	}
	g.Round.TurnPhase = TurnScoring
	g.Version++
	return nil
}

func (g *Game) applyAckAllMatch(action Action) error {
	if err := g.validateActivePlayer(action.PlayerID); err != nil {
		return err
	}
	if g.Round.TurnPhase != TurnAllMatch {
		return fmt.Errorf("not in all match phase")
	}

	active := g.ActivePlayer()
	g.Round.RoundScore = -active.TotalScore
	for i := range g.Round.Dice {
		g.Round.Dice[i].Locked = true
	}
	g.Round.TurnPhase = TurnScoring
	g.Version++
	return nil
}

func (g *Game) applyNextTurn(action Action, rng *rand.Rand) error {
	if err := g.validateActivePlayer(action.PlayerID); err != nil {
		return err
	}
	if g.Round.TurnPhase != TurnScoring {
		return fmt.Errorf("not in scoring phase")
	}

	// Apply round score to active player
	active := g.ActivePlayer()
	active.TotalScore += g.Round.RoundScore
	if g.RoundScores == nil {
		g.RoundScores = make(map[string][]int)
	}
	g.RoundScores[active.ID] = append(g.RoundScores[active.ID], g.Round.RoundScore)

	// Next player
	g.ActiveIndex++
	if g.ActiveIndex >= len(g.Players) {
		// All players have gone this round
		g.ActiveIndex = 0
		if g.Round.RoundNumber >= MaxRounds {
			g.Phase = PhaseFinished
			g.Version++
			return nil
		}
		g.Round.RoundNumber++
	}

	// Start new turn
	g.Round.RollNumber = 1
	g.Round.RoundScore = 0
	g.Round.TurnPhase = TurnRolling
	g.Round.Dice = [6]Die{}
	RollUnlocked(&g.Round.Dice, rng)
	g.afterRoll()
	g.Version++
	return nil
}

func (g *Game) transitionToScoring() {
	g.Round.RoundScore = ComputeRoundScore(g.Round.Dice)
	g.Round.TurnPhase = TurnScoring
}

func (g *Game) applyLeaveGame(action Action, rng *rand.Rand) error {
	if g.Phase == PhaseFinished {
		return fmt.Errorf("game is finished")
	}
	if g.PlayerByID(action.PlayerID) == nil {
		return fmt.Errorf("player not found")
	}
	g.removePlayer(action.PlayerID, rng)
	return nil
}

func (g *Game) applyKickPlayer(action Action, rng *rand.Rand) error {
	if g.Phase == PhaseFinished {
		return fmt.Errorf("game is finished")
	}
	kicker := g.PlayerByID(action.PlayerID)
	if kicker == nil {
		return fmt.Errorf("player not found")
	}
	if !kicker.IsCreator {
		return fmt.Errorf("only the host can kick players")
	}
	if action.KickTargetID == "" {
		return fmt.Errorf("kick target not specified")
	}
	if action.KickTargetID == action.PlayerID {
		return fmt.Errorf("cannot kick yourself")
	}
	if g.PlayerByID(action.KickTargetID) == nil {
		return fmt.Errorf("kick target not found")
	}
	g.removePlayer(action.KickTargetID, rng)
	return nil
}

func (g *Game) removePlayer(playerID string, rng *rand.Rand) {
	idx := -1
	for i := range g.Players {
		if g.Players[i].ID == playerID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}

	wasCreator := g.Players[idx].IsCreator
	wasActiveTurn := g.Phase == PhasePlaying && idx == g.ActiveIndex

	// Remove from slice
	g.Players = append(g.Players[:idx], g.Players[idx+1:]...)

	if len(g.Players) == 0 {
		g.Phase = PhaseFinished
		g.Version++
		return
	}

	// Transfer host if needed
	if wasCreator {
		g.Players[0].IsCreator = true
	}

	if g.Phase == PhasePlaying {
		// Adjust ActiveIndex
		if idx < g.ActiveIndex {
			g.ActiveIndex--
		} else if idx == g.ActiveIndex {
			// ActiveIndex now points to the next player (since we removed at idx),
			// but we need to wrap if we went past the end
			if g.ActiveIndex >= len(g.Players) {
				g.ActiveIndex = 0
				// We've wrapped around, meaning everyone has gone this round
				if g.Round.RoundNumber >= MaxRounds {
					g.Phase = PhaseFinished
					g.Version++
					return
				}
				g.Round.RoundNumber++
			}
		}
		// If it was the removed player's turn, start a fresh turn for the new active player
		if wasActiveTurn {
			g.Round.RollNumber = 1
			g.Round.RoundScore = 0
			g.Round.TurnPhase = TurnRolling
			g.Round.Dice = [6]Die{}
			RollUnlocked(&g.Round.Dice, rng)
			g.afterRoll()
		}
	}

	g.Version++
}

func (g *Game) validateActivePlayer(playerID string) error {
	if g.Phase != PhasePlaying {
		return fmt.Errorf("game not in playing phase")
	}
	active := g.ActivePlayer()
	if active == nil || active.ID != playerID {
		return fmt.Errorf("not the active player")
	}
	return nil
}
