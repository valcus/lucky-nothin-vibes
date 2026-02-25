package game

import (
	"math/rand/v2"
	"testing"
)

func newTestGame(seed1, seed2 uint64) (*Game, *rand.Rand) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
		{ID: "p2", Name: "Bob", Connected: true},
	}
	rng := rand.New(rand.NewPCG(seed1, seed2))
	return g, rng
}

// playThroughRound plays a single player through their round until scoring.
func playThroughRound(t *testing.T, g *Game, pid string, rng *rand.Rand) {
	t.Helper()
	for i := 0; i < 20; i++ {
		pr := g.PlayerRound(pid)
		if pr == nil {
			t.Fatalf("no round state for %s", pid)
		}
		switch pr.TurnPhase {
		case TurnPreRoll:
			if err := g.Apply(Action{Type: ActionRoll, PlayerID: pid}, rng); err != nil {
				t.Fatalf("pre-roll: %v", err)
			}
		case TurnRolling:
			if pr.RollNumber >= MaxRolls {
				t.Fatal("stuck in rolling at max rolls")
			}
			if err := g.Apply(Action{Type: ActionRoll, PlayerID: pid}, rng); err != nil {
				t.Fatalf("roll: %v", err)
			}
		case TurnLocking:
			mc := MostCommonValues(pr.Dice)
			if err := g.Apply(Action{Type: ActionLockChoice, PlayerID: pid, LockValue: mc[0]}, rng); err != nil {
				t.Fatalf("lock choice: %v", err)
			}
		case TurnStraightChoice:
			add := true
			if err := g.Apply(Action{Type: ActionStraightChoice, PlayerID: pid, AddStraight: &add}, rng); err != nil {
				t.Fatalf("straight choice: %v", err)
			}
		case TurnAllMatch:
			if err := g.Apply(Action{Type: ActionAckAllMatch, PlayerID: pid}, rng); err != nil {
				t.Fatalf("ack all match: %v", err)
			}
		case TurnScoring:
			return // done — caller decides when to send ready
		}
	}
	t.Fatal("turn did not reach scoring within max iterations")
}

func TestStartGame(t *testing.T) {
	g, rng := newTestGame(10, 20)

	// Non-creator can't start
	err := g.Apply(Action{Type: ActionStartGame, PlayerID: "p2"}, rng)
	if err == nil {
		t.Fatal("expected error for non-creator start")
	}

	// Creator can start
	err = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("start game: %v", err)
	}
	if g.Phase != PhasePlaying {
		t.Errorf("phase = %s, want playing", g.Phase)
	}
	if g.RoundNumber != 1 {
		t.Errorf("round = %d, want 1", g.RoundNumber)
	}

	// Each player should have their own round state
	for _, p := range g.Players {
		pr := g.PlayerRound(p.ID)
		if pr == nil {
			t.Fatalf("no round state for %s", p.ID)
		}
		if pr.TurnPhase != TurnPreRoll {
			t.Errorf("player %s turnPhase = %s, want pre_roll", p.ID, pr.TurnPhase)
		}
		if pr.RollNumber != 0 {
			t.Errorf("player %s rollNumber = %d, want 0", p.ID, pr.RollNumber)
		}
		for _, d := range pr.Dice {
			if d.Value != 0 {
				t.Errorf("die value %d, want 0 (blank before first roll)", d.Value)
			}
		}
	}

	// First roll triggered by player action
	err = g.Apply(Action{Type: ActionRoll, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("first roll: %v", err)
	}
	pr1 := g.PlayerRound("p1")
	if pr1.RollNumber != 1 {
		t.Errorf("rollNumber = %d, want 1 after first roll", pr1.RollNumber)
	}
	for _, d := range pr1.Dice {
		if d.Value < 1 || d.Value > 6 {
			t.Errorf("die value %d out of range after first roll", d.Value)
		}
	}
}

func TestStartGameRequiresLobby(t *testing.T) {
	g, rng := newTestGame(10, 20)
	g.Phase = PhasePlaying
	err := g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)
	if err == nil {
		t.Fatal("expected error starting from non-lobby phase")
	}
}

func TestRollBothPlayersSimultaneously(t *testing.T) {
	g, rng := newTestGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// Both players can roll in the same round
	err := g.Apply(Action{Type: ActionRoll, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("p1 roll: %v", err)
	}
	err = g.Apply(Action{Type: ActionRoll, PlayerID: "p2"}, rng)
	if err != nil {
		t.Fatalf("p2 roll: %v", err)
	}

	pr1 := g.PlayerRound("p1")
	pr2 := g.PlayerRound("p2")
	if pr1.RollNumber != 1 {
		t.Errorf("p1 rollNumber = %d, want 1", pr1.RollNumber)
	}
	if pr2.RollNumber != 1 {
		t.Errorf("p2 rollNumber = %d, want 1", pr2.RollNumber)
	}
}

func TestFullTurnCycle(t *testing.T) {
	// Both players play through round simultaneously, both send ready
	g, rng := newTestGame(42, 84)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// Play both players through to scoring
	playThroughRound(t, g, "p1", rng)
	playThroughRound(t, g, "p2", rng)

	// p1 sends ready — round should NOT advance yet
	err := g.Apply(Action{Type: ActionReady, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("p1 ready: %v", err)
	}
	if g.RoundNumber != 1 {
		t.Fatalf("round = %d, want 1 (p2 not ready yet)", g.RoundNumber)
	}

	// p2 sends ready — round should advance
	err = g.Apply(Action{Type: ActionReady, PlayerID: "p2"}, rng)
	if err != nil {
		t.Fatalf("p2 ready: %v", err)
	}
	if g.RoundNumber != 2 {
		t.Fatalf("round = %d, want 2", g.RoundNumber)
	}

	// Both players should have fresh round state
	for _, pid := range []string{"p1", "p2"} {
		pr := g.PlayerRound(pid)
		if pr.TurnPhase != TurnPreRoll {
			t.Errorf("%s turnPhase = %s, want pre_roll", pid, pr.TurnPhase)
		}
		if pr.Ready {
			t.Errorf("%s should not be ready in new round", pid)
		}
	}
}

func TestStraightChoice(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.RoundNumber = 1
	g.PlayerRounds = map[string]*RoundState{
		"p1": {
			RollNumber: 1,
			TurnPhase:  TurnStraightChoice,
			Dice:       makeDice(1, 2, 3, 4, 5, 6),
		},
	}
	g.Version = 1

	// Choose to subtract
	sub := false
	rng := rand.New(rand.NewPCG(1, 1))
	err := g.Apply(Action{Type: ActionStraightChoice, PlayerID: "p1", AddStraight: &sub}, rng)
	if err != nil {
		t.Fatalf("straight choice: %v", err)
	}
	pr := g.PlayerRound("p1")
	if pr.RoundScore != -21 {
		t.Errorf("round score = %d, want -21", pr.RoundScore)
	}
	if pr.TurnPhase != TurnScoring {
		t.Errorf("phase = %s, want scoring", pr.TurnPhase)
	}
}

func TestAllMatch(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true, TotalScore: 15},
	}
	g.Phase = PhasePlaying
	g.RoundNumber = 1
	g.PlayerRounds = map[string]*RoundState{
		"p1": {
			RollNumber: 1,
			TurnPhase:  TurnAllMatch,
			Dice:       makeDice(4, 4, 4, 4, 4, 4),
		},
	}
	g.Version = 1

	rng := rand.New(rand.NewPCG(1, 1))
	err := g.Apply(Action{Type: ActionAckAllMatch, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("ack all match: %v", err)
	}
	pr := g.PlayerRound("p1")
	if pr.RoundScore != -15 {
		t.Errorf("round score = %d, want -15", pr.RoundScore)
	}

	// After ready, total score should be 0
	err = g.Apply(Action{Type: ActionReady, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("ready: %v", err)
	}
	if g.Players[0].TotalScore != 0 {
		t.Errorf("total score = %d, want 0", g.Players[0].TotalScore)
	}
}

func TestFullGame(t *testing.T) {
	g, rng := newTestGame(99, 100)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// Play through all 10 rounds
	maxIter := 500
	for i := 0; i < maxIter; i++ {
		if g.Phase == PhaseFinished {
			// Verify we played 10 rounds
			for _, p := range g.Players {
				scores := g.RoundScores[p.ID]
				if len(scores) != MaxRounds {
					t.Errorf("player %s has %d round scores, want %d", p.Name, len(scores), MaxRounds)
				}
			}
			return
		}

		// Play all players through their round
		for _, p := range g.Players {
			pr := g.PlayerRound(p.ID)
			if pr == nil || pr.Ready {
				continue
			}

			switch pr.TurnPhase {
			case TurnPreRoll:
				_ = g.Apply(Action{Type: ActionRoll, PlayerID: p.ID}, rng)
			case TurnRolling:
				if pr.RollNumber < MaxRolls {
					_ = g.Apply(Action{Type: ActionRoll, PlayerID: p.ID}, rng)
				}
			case TurnLocking:
				mc := MostCommonValues(pr.Dice)
				_ = g.Apply(Action{Type: ActionLockChoice, PlayerID: p.ID, LockValue: mc[0]}, rng)
			case TurnStraightChoice:
				add := false
				_ = g.Apply(Action{Type: ActionStraightChoice, PlayerID: p.ID, AddStraight: &add}, rng)
			case TurnAllMatch:
				_ = g.Apply(Action{Type: ActionAckAllMatch, PlayerID: p.ID}, rng)
			case TurnScoring:
				_ = g.Apply(Action{Type: ActionReady, PlayerID: p.ID}, rng)
			}
		}
	}
	t.Fatalf("game did not finish within %d iterations (round %d, phase %s)",
		maxIter, g.RoundNumber, g.Phase)
}

func TestTieWithAlreadyLockedValue(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.RoundNumber = 1
	// Dice: [1L, 1L, 4, 4, 3, 5] — 1 and 4 each appear 2x, but 1s are already locked
	g.PlayerRounds = map[string]*RoundState{
		"p1": {
			RollNumber: 2,
			TurnPhase:  TurnRolling,
			Dice: [6]Die{
				{Value: 1, Locked: true},
				{Value: 1, Locked: true},
				{Value: 4, Locked: false},
				{Value: 4, Locked: false},
				{Value: 3, Locked: false},
				{Value: 5, Locked: false},
			},
		},
	}
	g.Version = 1

	rng := rand.New(rand.NewPCG(1, 1))
	pr := g.PlayerRound("p1")

	mostCommon := MostCommonValues(pr.Dice)
	if len(mostCommon) < 2 {
		t.Fatalf("expected tie, got %v", mostCommon)
	}

	// Set up locking phase and verify picking locked value works
	pr.TurnPhase = TurnLocking

	// Pick value 1 (already locked) — should lock only 1s and unlock everything else
	err := g.Apply(Action{Type: ActionLockChoice, PlayerID: "p1", LockValue: 1}, rng)
	if err != nil {
		t.Fatalf("lock choice for already-locked value: %v", err)
	}

	// Should advance to rolling since roll 2 < MaxRolls and not all locked
	pr = g.PlayerRound("p1")
	if pr.TurnPhase != TurnRolling {
		t.Errorf("turnPhase = %s, want rolling", pr.TurnPhase)
	}

	// Only 1s should be locked (4s unlocked, 3 and 5 unlocked)
	for i, d := range pr.Dice {
		if d.Value == 1 && !d.Locked {
			t.Errorf("die %d (value 1) should be locked", i)
		}
		if d.Value != 1 && d.Locked {
			t.Errorf("die %d (value %d) should be unlocked", i, d.Value)
		}
	}
}

func TestLockOnlyOneValue(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.RoundNumber = 1
	// Simulate: roll 1 locked 2s, roll 2 gives [1, 2L, 2L, 4, 4, 4] — 4 is single most common
	g.PlayerRounds = map[string]*RoundState{
		"p1": {
			RollNumber: 2,
			TurnPhase:  TurnRolling,
			Dice: [6]Die{
				{Value: 1, Locked: false},
				{Value: 2, Locked: true},
				{Value: 2, Locked: true},
				{Value: 4, Locked: false},
				{Value: 4, Locked: false},
				{Value: 4, Locked: false},
			},
		},
	}
	g.Version = 1

	pr := g.PlayerRound("p1")
	mostCommon := MostCommonValues(pr.Dice)
	if len(mostCommon) != 1 || mostCommon[0] != 4 {
		t.Fatalf("expected single most common = 4, got %v", mostCommon)
	}

	LockOnlyValue(&pr.Dice, 4)

	// 4s should be locked, 2s should be unlocked
	for i, d := range pr.Dice {
		if d.Value == 4 && !d.Locked {
			t.Errorf("die %d (value 4) should be locked", i)
		}
		if d.Value != 4 && d.Locked {
			t.Errorf("die %d (value %d) should be unlocked", i, d.Value)
		}
	}
}

func TestLockChoiceValidation(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.RoundNumber = 1
	// Two values tied: 1 appears 2x, 3 appears 2x
	g.PlayerRounds = map[string]*RoundState{
		"p1": {
			RollNumber: 1,
			TurnPhase:  TurnLocking,
			Dice:       makeDice(1, 1, 3, 3, 2, 4),
		},
	}

	rng := rand.New(rand.NewPCG(1, 1))
	// Invalid choice (value 5 is not most common)
	err := g.Apply(Action{Type: ActionLockChoice, PlayerID: "p1", LockValue: 5}, rng)
	if err == nil {
		t.Fatal("expected error for invalid lock choice")
	}

	// Valid choice
	err = g.Apply(Action{Type: ActionLockChoice, PlayerID: "p1", LockValue: 1}, rng)
	if err != nil {
		t.Fatalf("valid lock choice: %v", err)
	}
}

func newThreePlayerGame(seed1, seed2 uint64) (*Game, *rand.Rand) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
		{ID: "p2", Name: "Bob", Connected: true},
		{ID: "p3", Name: "Charlie", Connected: true},
	}
	rng := rand.New(rand.NewPCG(seed1, seed2))
	return g, rng
}

func TestLeaveGameInLobby(t *testing.T) {
	g, rng := newThreePlayerGame(1, 2)

	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p3"}, rng)
	if err != nil {
		t.Fatalf("leave game: %v", err)
	}
	if len(g.Players) != 2 {
		t.Fatalf("players = %d, want 2", len(g.Players))
	}
	if g.PlayerByID("p3") != nil {
		t.Fatal("p3 should be removed")
	}
}

func TestLeaveGameHostTransfer(t *testing.T) {
	g, rng := newThreePlayerGame(1, 2)

	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("leave game: %v", err)
	}
	if len(g.Players) != 2 {
		t.Fatalf("players = %d, want 2", len(g.Players))
	}
	if !g.Players[0].IsCreator {
		t.Fatal("host should transfer to first remaining player")
	}
	if g.Players[0].ID != "p2" {
		t.Fatalf("new host = %s, want p2", g.Players[0].ID)
	}
}

func TestLeaveGameDuringRound(t *testing.T) {
	g, rng := newThreePlayerGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// p1 leaves during round — should be removed, remaining players continue
	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("leave game: %v", err)
	}
	if len(g.Players) != 2 {
		t.Fatalf("players = %d, want 2", len(g.Players))
	}
	// p1 should be removed from PlayerRounds
	if g.PlayerRound("p1") != nil {
		t.Fatal("p1 should not have round state")
	}
	// Remaining players should still have round state
	if g.PlayerRound("p2") == nil {
		t.Fatal("p2 should still have round state")
	}
	if g.PlayerRound("p3") == nil {
		t.Fatal("p3 should still have round state")
	}
}

func TestLeaveTriggersRoundAdvance(t *testing.T) {
	g, rng := newThreePlayerGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// Play all three through to scoring
	playThroughRound(t, g, "p1", rng)
	playThroughRound(t, g, "p2", rng)
	playThroughRound(t, g, "p3", rng)

	// p1 and p2 send ready
	_ = g.Apply(Action{Type: ActionReady, PlayerID: "p1"}, rng)
	_ = g.Apply(Action{Type: ActionReady, PlayerID: "p2"}, rng)

	if g.RoundNumber != 1 {
		t.Fatalf("round = %d, want 1 (p3 not ready)", g.RoundNumber)
	}

	// p3 leaves — should trigger round advance since remaining players are all ready
	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p3"}, rng)
	if err != nil {
		t.Fatalf("leave game: %v", err)
	}
	if g.RoundNumber != 2 {
		t.Fatalf("round = %d, want 2 (p3 left, all ready)", g.RoundNumber)
	}
}

func TestLastPlayerLeavesEndsGame(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	rng := rand.New(rand.NewPCG(1, 1))

	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("leave game: %v", err)
	}
	if g.Phase != PhaseFinished {
		t.Fatalf("phase = %s, want finished", g.Phase)
	}
}

func TestKickPlayerInLobby(t *testing.T) {
	g, rng := newThreePlayerGame(1, 2)

	err := g.Apply(Action{Type: ActionKickPlayer, PlayerID: "p1", KickTargetID: "p3"}, rng)
	if err != nil {
		t.Fatalf("kick player: %v", err)
	}
	if len(g.Players) != 2 {
		t.Fatalf("players = %d, want 2", len(g.Players))
	}
	if g.PlayerByID("p3") != nil {
		t.Fatal("p3 should be removed")
	}
}

func TestKickPlayerNonHostFails(t *testing.T) {
	g, rng := newThreePlayerGame(1, 2)

	err := g.Apply(Action{Type: ActionKickPlayer, PlayerID: "p2", KickTargetID: "p3"}, rng)
	if err == nil {
		t.Fatal("expected error for non-host kick")
	}
}

func TestKickSelfFails(t *testing.T) {
	g, rng := newThreePlayerGame(1, 2)

	err := g.Apply(Action{Type: ActionKickPlayer, PlayerID: "p1", KickTargetID: "p1"}, rng)
	if err == nil {
		t.Fatal("expected error for self-kick")
	}
}

func TestKickDuringGameRemovesPlayer(t *testing.T) {
	g, rng := newThreePlayerGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// Host kicks p2 during round
	err := g.Apply(Action{Type: ActionKickPlayer, PlayerID: "p1", KickTargetID: "p2"}, rng)
	if err != nil {
		t.Fatalf("kick player: %v", err)
	}
	if len(g.Players) != 2 {
		t.Fatalf("players = %d, want 2", len(g.Players))
	}
	if g.PlayerRound("p2") != nil {
		t.Fatal("p2 should not have round state after kick")
	}
	if g.Phase != PhasePlaying {
		t.Fatalf("phase = %s, want playing", g.Phase)
	}
}

func TestKickTwoPlayerGameContinuesSolo(t *testing.T) {
	g, rng := newTestGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	err := g.Apply(Action{Type: ActionKickPlayer, PlayerID: "p1", KickTargetID: "p2"}, rng)
	if err != nil {
		t.Fatalf("kick player: %v", err)
	}
	if len(g.Players) != 1 {
		t.Fatalf("players = %d, want 1", len(g.Players))
	}
	if g.Phase != PhasePlaying {
		t.Fatalf("phase = %s, want playing (solo continues)", g.Phase)
	}
}

func TestLeaveInFinishedGameFails(t *testing.T) {
	g := NewGame("TEST")
	g.Phase = PhaseFinished
	g.Players = []Player{{ID: "p1", Name: "Alice"}}
	rng := rand.New(rand.NewPCG(1, 1))

	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p1"}, rng)
	if err == nil {
		t.Fatal("expected error for leaving finished game")
	}
}

func TestAlreadyLockedDoesNotEndTurnEarly(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.RoundNumber = 1
	g.Version = 1

	g.PlayerRounds = map[string]*RoundState{
		"p1": {
			RollNumber: 1,
			TurnPhase:  TurnRolling,
			Dice: [6]Die{
				{Value: 3, Locked: true},
				{Value: 3, Locked: true},
				{Value: 3, Locked: true},
				{Value: 3, Locked: true},
				{Value: 2, Locked: false},
				{Value: 5, Locked: false},
			},
		},
	}

	rng := rand.New(rand.NewPCG(42, 43))
	err := g.Apply(Action{Type: ActionRoll, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("roll: %v", err)
	}

	pr := g.PlayerRound("p1")
	// afterRoll should see alreadyLocked=true at roll 2 and stay in TurnRolling
	if pr.TurnPhase != TurnRolling {
		t.Fatalf("turnPhase = %s, want TurnRolling (alreadyLocked should not end turn at roll 2)", pr.TurnPhase)
	}
	if pr.RollNumber != 2 {
		t.Fatalf("rollNumber = %d, want 2", pr.RollNumber)
	}

	// Verify a 3rd roll can still be made
	err = g.Apply(Action{Type: ActionRoll, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("3rd roll: %v", err)
	}
	pr = g.PlayerRound("p1")
	if pr.RollNumber != 3 {
		t.Fatalf("rollNumber = %d, want 3", pr.RollNumber)
	}
}

func TestReadyWhenNotScoringFails(t *testing.T) {
	g, rng := newTestGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// Try ready before scoring
	err := g.Apply(Action{Type: ActionReady, PlayerID: "p1"}, rng)
	if err == nil {
		t.Fatal("expected error for ready when not in scoring phase")
	}
}

func TestReadyTwiceFails(t *testing.T) {
	g, rng := newTestGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	playThroughRound(t, g, "p1", rng)
	_ = g.Apply(Action{Type: ActionReady, PlayerID: "p1"}, rng)

	// Try ready again
	err := g.Apply(Action{Type: ActionReady, PlayerID: "p1"}, rng)
	if err == nil {
		t.Fatal("expected error for double ready")
	}
}
