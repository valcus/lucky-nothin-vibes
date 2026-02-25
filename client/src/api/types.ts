export type GamePhase = 'lobby' | 'playing' | 'finished';
export type TurnPhase = 'pre_roll' | 'rolling' | 'locking' | 'straight_choice' | 'all_match' | 'scoring';

export interface Die {
  value: number;
  locked: boolean;
}

export interface Player {
  id: string;
  name: string;
  totalScore: number;
  connected: boolean;
  isCreator: boolean;
}

export interface RoundState {
  rollNumber: number;
  dice: Die[];
  turnPhase: TurnPhase;
  roundScore: number;
  ready: boolean;
}

export interface Game {
  code: string;
  phase: GamePhase;
  players: Player[];
  roundNumber: number;
  playerRounds: Record<string, RoundState>;
  version: number;
  roundScores: Record<string, number[]>;
}

export interface ServerMessage {
  type: 'game_state' | 'error';
  game?: Game;
  error?: string;
}

export interface ClientMessage {
  type: 'start_game' | 'roll' | 'lock_choice' | 'straight_choice' | 'ack_all_match' | 'ready' | 'leave_game' | 'kick_player';
  lockValue?: number;
  addStraight?: boolean;
  kickTargetId?: string;
}
