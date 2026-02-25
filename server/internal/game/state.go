package game

import (
	"sync"
)

type GamePhase string

const (
	PhaseLobby    GamePhase = "lobby"
	PhasePlaying  GamePhase = "playing"
	PhaseFinished GamePhase = "finished"
)

type TurnPhase string

const (
	TurnPreRoll        TurnPhase = "pre_roll"
	TurnRolling        TurnPhase = "rolling"
	TurnLocking        TurnPhase = "locking"
	TurnStraightChoice TurnPhase = "straight_choice"
	TurnAllMatch       TurnPhase = "all_match"
	TurnScoring        TurnPhase = "scoring"
)

type Die struct {
	Value  int  `json:"value"`
	Locked bool `json:"locked"`
}

type Player struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	TotalScore int    `json:"totalScore"`
	Connected  bool   `json:"connected"`
	IsCreator  bool   `json:"isCreator"`
}

type RoundState struct {
	RollNumber int       `json:"rollNumber"`
	Dice       [6]Die    `json:"dice"`
	TurnPhase  TurnPhase `json:"turnPhase"`
	RoundScore int       `json:"roundScore"`
	Ready      bool      `json:"ready"`
}

type Game struct {
	mu          sync.Mutex
	Code        string    `json:"code"`
	Phase       GamePhase `json:"phase"`
	Players     []Player  `json:"players"`
	RoundNumber int       `json:"roundNumber"`
	PlayerRounds map[string]*RoundState `json:"playerRounds"`
	Version     int       `json:"version"`

	// RoundScores tracks each player's score per round for the scoreboard.
	// Key: playerID, Value: slice of scores (one per completed round).
	RoundScores map[string][]int `json:"roundScores"`
}

func NewGame(code string) *Game {
	return &Game{
		Code:        code,
		Phase:       PhaseLobby,
		Players:     []Player{},
		RoundScores: make(map[string][]int),
	}
}

func (g *Game) Lock() {
	g.mu.Lock()
}

func (g *Game) Unlock() {
	g.mu.Unlock()
}

func (g *Game) PlayerByID(id string) *Player {
	for i := range g.Players {
		if g.Players[i].ID == id {
			return &g.Players[i]
		}
	}
	return nil
}

func (g *Game) PlayerRound(playerID string) *RoundState {
	if g.PlayerRounds == nil {
		return nil
	}
	return g.PlayerRounds[playerID]
}

func (g *Game) AllReady() bool {
	for _, p := range g.Players {
		pr := g.PlayerRounds[p.ID]
		if pr == nil || !pr.Ready {
			return false
		}
	}
	return true
}

const MaxPlayers = 64
const MaxRounds = 10
const MaxRolls = 3
const NumDice = 6
