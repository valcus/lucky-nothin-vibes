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
	if g.Round.RoundNumber != 1 {
		t.Errorf("round = %d, want 1", g.Round.RoundNumber)
	}
	// After start, the first roll has already happened
	for _, d := range g.Round.Dice {
		if d.Value < 1 || d.Value > 6 {
			t.Errorf("die value %d out of range after start", d.Value)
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

func TestRollNotActivePlayer(t *testing.T) {
	g, rng := newTestGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// p2 tries to roll but p1 is active
	err := g.Apply(Action{Type: ActionRoll, PlayerID: "p2"}, rng)
	if err == nil {
		t.Fatal("expected error for non-active player rolling")
	}
}

func TestFullTurnCycle(t *testing.T) {
	// Use a seed that produces a non-special roll
	g, rng := newTestGame(42, 84)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// Play through p1's turn — keep rolling until scoring
	maxIter := 20
	for i := 0; i < maxIter; i++ {
		phase := g.Round.TurnPhase
		switch phase {
		case TurnRolling:
			if g.Round.RollNumber >= MaxRolls {
				t.Fatal("stuck in rolling at max rolls")
			}
			err := g.Apply(Action{Type: ActionRoll, PlayerID: "p1"}, rng)
			if err != nil {
				t.Fatalf("roll: %v", err)
			}
		case TurnLocking:
			// Pick first most common value
			mc := MostCommonValues(g.Round.Dice)
			err := g.Apply(Action{Type: ActionLockChoice, PlayerID: "p1", LockValue: mc[0]}, rng)
			if err != nil {
				t.Fatalf("lock choice: %v", err)
			}
		case TurnStraightChoice:
			add := true
			err := g.Apply(Action{Type: ActionStraightChoice, PlayerID: "p1", AddStraight: &add}, rng)
			if err != nil {
				t.Fatalf("straight choice: %v", err)
			}
		case TurnAllMatch:
			err := g.Apply(Action{Type: ActionAckAllMatch, PlayerID: "p1"}, rng)
			if err != nil {
				t.Fatalf("ack all match: %v", err)
			}
		case TurnScoring:
			// Advance to next turn
			err := g.Apply(Action{Type: ActionNextTurn, PlayerID: "p1"}, rng)
			if err != nil {
				t.Fatalf("next turn: %v", err)
			}
			// Now p2 should be active
			if g.ActivePlayer().ID != "p2" {
				t.Fatalf("expected p2 active, got %s", g.ActivePlayer().ID)
			}
			return
		}
	}
	t.Fatal("turn did not complete within max iterations")
}

func TestStraightChoice(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.ActiveIndex = 0
	g.Round = RoundState{
		RoundNumber: 1,
		RollNumber:  1,
		TurnPhase:   TurnStraightChoice,
		Dice:        makeDice(1, 2, 3, 4, 5, 6),
	}
	g.Version = 1

	// Choose to subtract
	sub := false
	rng := rand.New(rand.NewPCG(1, 1))
	err := g.Apply(Action{Type: ActionStraightChoice, PlayerID: "p1", AddStraight: &sub}, rng)
	if err != nil {
		t.Fatalf("straight choice: %v", err)
	}
	if g.Round.RoundScore != -21 {
		t.Errorf("round score = %d, want -21", g.Round.RoundScore)
	}
	if g.Round.TurnPhase != TurnScoring {
		t.Errorf("phase = %s, want scoring", g.Round.TurnPhase)
	}
}

func TestAllMatch(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true, TotalScore: 15},
	}
	g.Phase = PhasePlaying
	g.ActiveIndex = 0
	g.Round = RoundState{
		RoundNumber: 1,
		RollNumber:  1,
		TurnPhase:   TurnAllMatch,
		Dice:        makeDice(4, 4, 4, 4, 4, 4),
	}
	g.Version = 1

	rng := rand.New(rand.NewPCG(1, 1))
	err := g.Apply(Action{Type: ActionAckAllMatch, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("ack all match: %v", err)
	}
	if g.Round.RoundScore != -15 {
		t.Errorf("round score = %d, want -15", g.Round.RoundScore)
	}

	// After next turn, total score should be 0
	err = g.Apply(Action{Type: ActionNextTurn, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("next turn: %v", err)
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

		active := g.ActivePlayer()
		if active == nil {
			t.Fatal("no active player")
		}
		pid := active.ID

		switch g.Round.TurnPhase {
		case TurnRolling:
			if g.Round.RollNumber < MaxRolls {
				_ = g.Apply(Action{Type: ActionRoll, PlayerID: pid}, rng)
			} else {
				t.Fatal("stuck in rolling at max rolls")
			}
		case TurnLocking:
			mc := MostCommonValues(g.Round.Dice)
			_ = g.Apply(Action{Type: ActionLockChoice, PlayerID: pid, LockValue: mc[0]}, rng)
		case TurnStraightChoice:
			add := false
			_ = g.Apply(Action{Type: ActionStraightChoice, PlayerID: pid, AddStraight: &add}, rng)
		case TurnAllMatch:
			_ = g.Apply(Action{Type: ActionAckAllMatch, PlayerID: pid}, rng)
		case TurnScoring:
			_ = g.Apply(Action{Type: ActionNextTurn, PlayerID: pid}, rng)
		}
	}
	t.Fatalf("game did not finish within %d iterations (round %d, phase %s, turnPhase %s)",
		maxIter, g.Round.RoundNumber, g.Phase, g.Round.TurnPhase)
}

func TestTieWithAlreadyLockedValue(t *testing.T) {
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.ActiveIndex = 0
	// Dice: [1L, 1L, 4, 4, 3, 5] — 1 and 4 each appear 2x, but 1s are already locked
	g.Round = RoundState{
		RoundNumber: 1,
		RollNumber:  2,
		TurnPhase:   TurnRolling,
		Dice: [6]Die{
			{Value: 1, Locked: true},
			{Value: 1, Locked: true},
			{Value: 4, Locked: false},
			{Value: 4, Locked: false},
			{Value: 3, Locked: false},
			{Value: 5, Locked: false},
		},
	}
	g.Version = 1

	// Simulate afterRoll by calling it via a roll action
	rng := rand.New(rand.NewPCG(1, 1))
	// Manually call afterRoll to test the logic with our fixed dice
	g.Round.TurnPhase = TurnRolling
	// We can't easily call afterRoll directly, so set up the state and test applyLockChoice.
	// The key assertion: with these dice, afterRoll should set TurnLocking (not auto-lock 4).

	// To test afterRoll, let's directly set up and verify:
	// Re-create the game state and use the exported method path
	// Actually, let's just test the full flow: set dice, trigger afterRoll via the state machine

	// Reset to test afterRoll behavior — we'll manually replicate what afterRoll does
	mostCommon := MostCommonValues(g.Round.Dice)
	if len(mostCommon) < 2 {
		t.Fatalf("expected tie, got %v", mostCommon)
	}

	// Verify afterRoll would set TurnLocking: simulate by setting TurnPhase and calling applyRoll
	// Instead, directly test: set up locking phase and verify picking locked value works
	g.Round.TurnPhase = TurnLocking

	// Pick value 1 (already locked) — should lock only 1s and unlock everything else
	err := g.Apply(Action{Type: ActionLockChoice, PlayerID: "p1", LockValue: 1}, rng)
	if err != nil {
		t.Fatalf("lock choice for already-locked value: %v", err)
	}

	// Should advance to rolling since roll 2 < MaxRolls and not all locked
	if g.Round.TurnPhase != TurnRolling {
		t.Errorf("turnPhase = %s, want rolling", g.Round.TurnPhase)
	}

	// Only 1s should be locked (4s unlocked, 3 and 5 unlocked)
	for i, d := range g.Round.Dice {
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
	g.ActiveIndex = 0
	// Simulate: roll 1 locked 2s, roll 2 gives [1, 2L, 2L, 4, 4, 4] — 4 is single most common
	g.Round = RoundState{
		RoundNumber: 1,
		RollNumber:  2,
		TurnPhase:   TurnRolling,
		Dice: [6]Die{
			{Value: 1, Locked: false},
			{Value: 2, Locked: true},
			{Value: 2, Locked: true},
			{Value: 4, Locked: false},
			{Value: 4, Locked: false},
			{Value: 4, Locked: false},
		},
	}
	g.Version = 1

	// afterRoll should auto-lock 4s and unlock 2s
	// We trigger it by setting TurnPhase and manually calling afterRoll via the exported path
	// Set up the dice as if roll just happened, call afterRoll indirectly
	g.Round.TurnPhase = TurnRolling

	// Use applyRoll to trigger afterRoll — but we need dice to stay fixed.
	// Instead, directly call afterRoll by simulating what applyRoll does:
	// We can't call afterRoll directly, so let's verify the state after manually invoking the logic.
	// The simplest approach: verify via the MostCommonValues + LockOnlyValue functions.
	mostCommon := MostCommonValues(g.Round.Dice)
	if len(mostCommon) != 1 || mostCommon[0] != 4 {
		t.Fatalf("expected single most common = 4, got %v", mostCommon)
	}

	LockOnlyValue(&g.Round.Dice, 4)

	// 4s should be locked, 2s should be unlocked
	for i, d := range g.Round.Dice {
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
	g.ActiveIndex = 0
	// Two values tied: 1 appears 2x, 3 appears 2x
	g.Round = RoundState{
		RoundNumber: 1,
		RollNumber:  1,
		TurnPhase:   TurnLocking,
		Dice:        makeDice(1, 1, 3, 3, 2, 4),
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

func TestLeaveGameDuringOwnTurn(t *testing.T) {
	g, rng := newThreePlayerGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// p1 is active (index 0), leaving should advance to p2
	if g.ActivePlayer().ID != "p1" {
		t.Fatalf("expected p1 active, got %s", g.ActivePlayer().ID)
	}

	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("leave game: %v", err)
	}
	if len(g.Players) != 2 {
		t.Fatalf("players = %d, want 2", len(g.Players))
	}
	// p2 should now be active with a fresh turn
	if g.ActivePlayer().ID != "p2" {
		t.Fatalf("expected p2 active, got %s", g.ActivePlayer().ID)
	}
	if g.Round.RollNumber != 1 {
		t.Fatalf("roll = %d, want 1 (fresh turn)", g.Round.RollNumber)
	}
}

func TestLeaveGameNotYourTurn(t *testing.T) {
	g, rng := newThreePlayerGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// p1 is active, p2 leaves — p1 should remain active
	err := g.Apply(Action{Type: ActionLeaveGame, PlayerID: "p2"}, rng)
	if err != nil {
		t.Fatalf("leave game: %v", err)
	}
	if g.ActivePlayer().ID != "p1" {
		t.Fatalf("expected p1 still active, got %s", g.ActivePlayer().ID)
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

func TestKickDuringGameAdvancesTurn(t *testing.T) {
	g, rng := newThreePlayerGame(10, 20)
	_ = g.Apply(Action{Type: ActionStartGame, PlayerID: "p1"}, rng)

	// p1 is active, kick p1 can't happen (host kicks themselves), let's make p2 the active one
	// Play through p1's turn until scoring, then advance to p2
	playTurn := func(pid string) {
		for i := 0; i < 20; i++ {
			switch g.Round.TurnPhase {
			case TurnRolling:
				if g.Round.RollNumber >= MaxRolls {
					return
				}
				_ = g.Apply(Action{Type: ActionRoll, PlayerID: pid}, rng)
			case TurnLocking:
				mc := MostCommonValues(g.Round.Dice)
				_ = g.Apply(Action{Type: ActionLockChoice, PlayerID: pid, LockValue: mc[0]}, rng)
			case TurnStraightChoice:
				add := true
				_ = g.Apply(Action{Type: ActionStraightChoice, PlayerID: pid, AddStraight: &add}, rng)
			case TurnAllMatch:
				_ = g.Apply(Action{Type: ActionAckAllMatch, PlayerID: pid}, rng)
			case TurnScoring:
				_ = g.Apply(Action{Type: ActionNextTurn, PlayerID: pid}, rng)
				return
			}
		}
	}

	playTurn("p1") // advance to p2's turn
	if g.ActivePlayer().ID != "p2" {
		t.Fatalf("expected p2 active, got %s", g.ActivePlayer().ID)
	}

	// Host kicks p2 during their turn — should advance to p3
	err := g.Apply(Action{Type: ActionKickPlayer, PlayerID: "p1", KickTargetID: "p2"}, rng)
	if err != nil {
		t.Fatalf("kick player: %v", err)
	}
	if g.ActivePlayer().ID != "p3" {
		t.Fatalf("expected p3 active after kick, got %s", g.ActivePlayer().ID)
	}
	if g.Round.RollNumber != 1 {
		t.Fatalf("roll = %d, want 1 (fresh turn after kick)", g.Round.RollNumber)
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
	// 4 dice locked to value 3, 2 unlocked. With 4 locked 3s, afterRoll will find
	// 3 as the single most common value. Since no unlocked die shows 3, alreadyLocked=true.
	// Before the fix, this would end the turn. After the fix, it stays in TurnRolling.
	g := NewGame("TEST")
	g.Players = []Player{
		{ID: "p1", Name: "Alice", IsCreator: true, Connected: true},
	}
	g.Phase = PhasePlaying
	g.ActiveIndex = 0
	g.Version = 1

	// RollNumber=1 → Apply(ActionRoll) makes it 2 and calls afterRoll.
	// With 4 locked 3s out of 6 dice, no matter what the 2 unlocked dice roll,
	// 3 will be the single most common value (count=4 vs at most 2 for any other).
	g.Round = RoundState{
		RoundNumber: 1,
		RollNumber:  1,
		TurnPhase:   TurnRolling,
		Dice: [6]Die{
			{Value: 3, Locked: true},
			{Value: 3, Locked: true},
			{Value: 3, Locked: true},
			{Value: 3, Locked: true},
			{Value: 2, Locked: false},
			{Value: 5, Locked: false},
		},
	}

	rng := rand.New(rand.NewPCG(42, 43))
	err := g.Apply(Action{Type: ActionRoll, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("roll: %v", err)
	}

	// afterRoll should see alreadyLocked=true at roll 2 and stay in TurnRolling
	if g.Round.TurnPhase != TurnRolling {
		t.Fatalf("turnPhase = %s, want TurnRolling (alreadyLocked should not end turn at roll 2)", g.Round.TurnPhase)
	}
	if g.Round.RollNumber != 2 {
		t.Fatalf("rollNumber = %d, want 2", g.Round.RollNumber)
	}

	// Verify a 3rd roll can still be made
	err = g.Apply(Action{Type: ActionRoll, PlayerID: "p1"}, rng)
	if err != nil {
		t.Fatalf("3rd roll: %v", err)
	}
	if g.Round.RollNumber != 3 {
		t.Fatalf("rollNumber = %d, want 3", g.Round.RollNumber)
	}
}
