# Lucky Nothin'

Multiplayer dice game — Go backend + React/TypeScript frontend, real-time via WebSockets.

## Commands

```bash
# Server (port 8080, configurable via PORT env)
cd server && go run .

# Client dev server (proxies /api to localhost:8080)
cd client && npm run dev

# Run all game tests
cd server && go test ./internal/game/...

# Run a single test
cd server && go test ./internal/game/ -run TestFullGame

# Lint client
cd client && npm run lint

# Build client (output served by Go server)
cd client && npm run build
```

## Architecture

```
server/
  main.go                     Entry point, static file serving, routes
  internal/game/              Core engine: state machine, dice, scoring
  internal/lobby/             Room management, 4-char code generation
  internal/handler/           HTTP routes, WebSocket hub
  internal/protocol/          Client/server message types

client/src/
  api/                        types.ts, ws.ts (WebSocket manager)
  store/gameStore.ts          Zustand store
  components/                 React components (Lobby, GameBoard, etc.)
```

Routes: `POST /api/games`, `POST /api/games/{code}/join`, `GET /api/games/{code}/ws`

## Key Patterns

**State machine** — `game.Game.Apply(action, rng)` validates and applies all state transitions atomically. Phases: `PhaseLobby → PhasePlaying → PhaseFinished`. Turn phases: `TurnRolling → TurnLocking/TurnStraightChoice/TurnAllMatch → TurnScoring`.

**Full-state broadcast** — After every action, the entire game state is serialized and sent to all connected clients. No delta/patch protocol.

**LockOnlyValue** — Single function enforces the lock invariant: unlocks all dice, then locks only dice matching the chosen value. Used after both auto-lock and player choice.

**Mutex hierarchy** — `sync.Mutex` per Game, `sync.RWMutex` on Hub (connection map) and Lobby Manager (games map). Game is locked during state reads/writes, unlocked before broadcast iteration.

## Game Rules

- 10 rounds, 6 dice, up to 3 rolls per turn
- Lock most common value each roll (auto if no tie, player chooses on tie)
- Locked dice = positive score, unlocked = negative; closest to 0 wins
- Straight (1-6): player chooses +21 or -21
- All match: score = 0
- 1–64 players via room codes

## Test Conventions

Tests use deterministic RNG via `rand.NewPCG(seed1, seed2)`. Helper `newTestGame` creates a 2-player game. Table-driven tests with `t.Run()` for scoring. Full turn/game cycle tests use max-iteration safeguards.
