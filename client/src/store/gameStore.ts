import { create } from 'zustand';
import type { Game, ClientMessage } from '../api/types';
import { GameWebSocket } from '../api/ws';

interface GameStore {
  playerId: string | null;
  gameCode: string | null;
  game: Game | null;
  error: string | null;
  ws: GameWebSocket | null;
  kicked: boolean;
  lockPreviewValue: number | null;

  createGame: (playerName: string) => Promise<string>;
  joinGame: (code: string, playerName: string) => Promise<void>;
  connectWs: (code: string, playerId: string) => void;
  sendAction: (msg: ClientMessage) => void;
  updateGame: (game: Game) => void;
  setError: (error: string | null) => void;
  setLockPreviewValue: (v: number | null) => void;
  disconnect: () => void;
  leaveGame: () => void;
  kickPlayer: (targetId: string) => void;
}

export const useGameStore = create<GameStore>((set, get) => ({
  playerId: null,
  gameCode: null,
  game: null,
  error: null,
  ws: null,
  kicked: false,
  lockPreviewValue: null,

  createGame: async (playerName: string) => {
    const res = await fetch('/api/games', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ playerName }),
    });
    if (!res.ok) throw new Error(await res.text());
    const data = await res.json();
    set({ playerId: data.playerId, gameCode: data.code, game: data.game, kicked: false });
    // Store playerId for this game in sessionStorage
    sessionStorage.setItem(`player_${data.code}`, data.playerId);
    return data.code;
  },

  joinGame: async (code: string, playerName: string) => {
    const res = await fetch(`/api/games/${code}/join`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ playerName }),
    });
    if (!res.ok) throw new Error(await res.text());
    const data = await res.json();
    set({ playerId: data.playerId, gameCode: code, game: data.game, kicked: false });
    sessionStorage.setItem(`player_${code}`, data.playerId);
  },

  connectWs: (code: string, playerId: string) => {
    const existing = get().ws;
    if (existing) existing.close();

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const url = `${protocol}//${window.location.host}/api/games/${code}/ws?playerId=${playerId}`;

    const ws = new GameWebSocket(url, (msg) => {
      if (msg.type === 'game_state' && msg.game) {
        const { playerId: pid } = get();
        const stillInGame = msg.game.players.some((p) => p.id === pid);
        if (!stillInGame && pid) {
          // We were removed (kicked or left)
          get().ws?.close();
          const gc = get().gameCode;
          if (gc) sessionStorage.removeItem(`player_${gc}`);
          set({ ws: null, game: null, playerId: null, gameCode: null, kicked: true, error: null });
          return;
        }
        set({ game: msg.game, error: null, lockPreviewValue: null });
      } else if (msg.type === 'error') {
        set({ error: msg.error || 'Unknown error' });
      }
    });

    set({ ws, gameCode: code, playerId });
  },

  sendAction: (msg: ClientMessage) => {
    get().ws?.send(msg);
  },

  updateGame: (game: Game) => set({ game, lockPreviewValue: null }),

  setLockPreviewValue: (v: number | null) => set({ lockPreviewValue: v }),

  setError: (error: string | null) => set({ error }),

  disconnect: () => {
    get().ws?.close();
    set({ ws: null });
  },

  leaveGame: () => {
    get().ws?.send({ type: 'leave_game' });
    get().ws?.close();
    const gc = get().gameCode;
    if (gc) sessionStorage.removeItem(`player_${gc}`);
    set({ ws: null, game: null, playerId: null, gameCode: null, error: null });
  },

  kickPlayer: (targetId: string) => {
    get().ws?.send({ type: 'kick_player', kickTargetId: targetId });
  },
}));
