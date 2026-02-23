export type GamePhase = 'lobby' | 'playing' | 'finished';
export type TurnPhase = 'rolling' | 'locking' | 'straight_choice' | 'all_match' | 'scoring';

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
  roundNumber: number;
  rollNumber: number;
  dice: Die[];
  turnPhase: TurnPhase;
  roundScore: number;
}

export interface Game {
  code: string;
  phase: GamePhase;
  players: Player[];
  activeIndex: number;
  round: RoundState;
  version: number;
  roundScores: Record<string, number[]>;
}

export interface ServerMessage {
  type: 'game_state' | 'error';
  game?: Game;
  error?: string;
}

export interface ClientMessage {
  type: 'start_game' | 'roll' | 'lock_choice' | 'straight_choice' | 'ack_all_match' | 'next_turn' | 'leave_game' | 'kick_player';
  lockValue?: number;
  addStraight?: boolean;
  kickTargetId?: string;
}
