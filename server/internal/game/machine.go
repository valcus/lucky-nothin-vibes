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
	ActionReady          ActionType = "ready"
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
	case ActionReady:
		return g.applyReady(action)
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
	g.RoundNumber = 1
	g.PlayerRounds = make(map[string]*RoundState)
	for _, pl := range g.Players {
		g.PlayerRounds[pl.ID] = &RoundState{
			RollNumber: 0,
			TurnPhase:  TurnPreRoll,
		}
	}
	g.Version++
	return nil
}

func (g *Game) applyRoll(action Action, rng *rand.Rand) error {
	pr, err := g.validatePlayer(action.PlayerID)
	if err != nil {
		return err
	}
	if pr.TurnPhase != TurnRolling && pr.TurnPhase != TurnPreRoll {
		return fmt.Errorf("not in rolling phase")
	}
	if pr.TurnPhase == TurnPreRoll {
		pr.RollNumber = 1
		pr.TurnPhase = TurnRolling
	} else {
		if pr.RollNumber >= MaxRolls {
			return fmt.Errorf("no rolls remaining")
		}
		pr.RollNumber++
	}

	RollUnlocked(&pr.Dice, rng)
	g.afterRoll(pr)
	g.Version++
	return nil
}

// afterRoll checks for special conditions after a roll and transitions state accordingly.
func (g *Game) afterRoll(pr *RoundState) {
	dice := pr.Dice

	// Check straight (only possible on first roll when no dice are locked)
	if CountLocked(dice) == 0 && DetectStraight(dice) {
		pr.TurnPhase = TurnStraightChoice
		return
	}

	// Check all match
	if DetectAllMatch(dice) {
		pr.TurnPhase = TurnAllMatch
		return
	}

	// Find most common values (across ALL dice, locked + unlocked)
	mostCommon := MostCommonValues(dice)

	// If multiple values tied for most common → player must choose (even if some are already locked)
	if len(mostCommon) > 1 {
		pr.TurnPhase = TurnLocking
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
		if pr.RollNumber >= MaxRolls {
			g.transitionToScoring(pr)
		}
		// else: stay in TurnRolling, player can roll again
	} else {
		LockOnlyValue(&pr.Dice, val)
		if AllLocked(pr.Dice) || pr.RollNumber >= MaxRolls {
			g.transitionToScoring(pr)
		}
	}
}

func (g *Game) applyLockChoice(action Action) error {
	pr, err := g.validatePlayer(action.PlayerID)
	if err != nil {
		return err
	}
	if pr.TurnPhase != TurnLocking {
		return fmt.Errorf("not in locking phase")
	}

	// Validate the chosen value is one of the tied most-common values
	mostCommon := MostCommonValues(pr.Dice)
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

	LockOnlyValue(&pr.Dice, action.LockValue)

	if AllLocked(pr.Dice) || pr.RollNumber >= MaxRolls {
		g.transitionToScoring(pr)
	} else {
		pr.TurnPhase = TurnRolling
	}

	g.Version++
	return nil
}

func (g *Game) applyStraightChoice(action Action) error {
	pr, err := g.validatePlayer(action.PlayerID)
	if err != nil {
		return err
	}
	if pr.TurnPhase != TurnStraightChoice {
		return fmt.Errorf("not in straight choice phase")
	}
	if action.AddStraight == nil {
		return fmt.Errorf("addStraight must be specified")
	}

	if *action.AddStraight {
		pr.RoundScore = 21
	} else {
		pr.RoundScore = -21
	}
	// Lock all dice for display
	for i := range pr.Dice {
		pr.Dice[i].Locked = true
	}
	pr.TurnPhase = TurnScoring
	g.Version++
	return nil
}

func (g *Game) applyAckAllMatch(action Action) error {
	pr, err := g.validatePlayer(action.PlayerID)
	if err != nil {
		return err
	}
	if pr.TurnPhase != TurnAllMatch {
		return fmt.Errorf("not in all match phase")
	}

	player := g.PlayerByID(action.PlayerID)
	pr.RoundScore = -player.TotalScore
	for i := range pr.Dice {
		pr.Dice[i].Locked = true
	}
	pr.TurnPhase = TurnScoring
	g.Version++
	return nil
}

func (g *Game) applyReady(action Action) error {
	pr, err := g.validatePlayer(action.PlayerID)
	if err != nil {
		return err
	}
	if pr.TurnPhase != TurnScoring {
		return fmt.Errorf("not in scoring phase")
	}

	// Apply round score to player
	player := g.PlayerByID(action.PlayerID)
	player.TotalScore += pr.RoundScore
	if g.RoundScores == nil {
		g.RoundScores = make(map[string][]int)
	}
	g.RoundScores[player.ID] = append(g.RoundScores[player.ID], pr.RoundScore)

	pr.Ready = true

	if g.AllReady() {
		g.advanceRound()
	}

	g.Version++
	return nil
}

func (g *Game) advanceRound() {
	if g.RoundNumber >= MaxRounds {
		g.Phase = PhaseFinished
		return
	}
	g.RoundNumber++
	for _, p := range g.Players {
		g.PlayerRounds[p.ID] = &RoundState{
			RollNumber: 0,
			TurnPhase:  TurnPreRoll,
		}
	}
}

func (g *Game) transitionToScoring(pr *RoundState) {
	pr.RoundScore = ComputeRoundScore(pr.Dice)
	pr.TurnPhase = TurnScoring
}

func (g *Game) applyLeaveGame(action Action, rng *rand.Rand) error {
	if g.Phase == PhaseFinished {
		return fmt.Errorf("game is finished")
	}
	if g.PlayerByID(action.PlayerID) == nil {
		return fmt.Errorf("player not found")
	}
	g.removePlayer(action.PlayerID)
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
	g.removePlayer(action.KickTargetID)
	return nil
}

func (g *Game) removePlayer(playerID string) {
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

	// Remove from slice
	g.Players = append(g.Players[:idx], g.Players[idx+1:]...)

	// Remove from PlayerRounds
	delete(g.PlayerRounds, playerID)

	if len(g.Players) == 0 {
		g.Phase = PhaseFinished
		g.Version++
		return
	}

	// Transfer host if needed
	if wasCreator {
		g.Players[0].IsCreator = true
	}

	// If playing and removing this player makes all remaining players ready, advance round
	if g.Phase == PhasePlaying && g.AllReady() {
		g.advanceRound()
	}

	g.Version++
}

func (g *Game) validatePlayer(playerID string) (*RoundState, error) {
	if g.Phase != PhasePlaying {
		return nil, fmt.Errorf("game not in playing phase")
	}
	if g.PlayerByID(playerID) == nil {
		return nil, fmt.Errorf("player not found")
	}
	pr := g.PlayerRound(playerID)
	if pr == nil {
		return nil, fmt.Errorf("no round state for player")
	}
	if pr.Ready {
		return nil, fmt.Errorf("player already ready")
	}
	return pr, nil
}
