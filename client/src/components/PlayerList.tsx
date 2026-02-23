import { useGameStore } from '../store/gameStore';

export function PlayerList() {
  const { game, playerId, kickPlayer } = useGameStore();
  if (!game) return null;

  const isLobby = game.phase === 'lobby';
  const activePlayer = game.phase === 'playing' ? game.players[game.activeIndex] : null;
  const currentPlayer = game.players.find((p) => p.id === playerId);
  const isHost = currentPlayer?.isCreator ?? false;
  const canKick = isHost && game.phase !== 'finished';

  return (
    <div className="bg-gray-800 rounded-xl p-4">
      <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide mb-3">
        Players ({game.players.length})
      </h3>
      <ul className="space-y-2">
        {game.players.map((p) => (
          <li
            key={p.id}
            className={`flex items-center justify-between px-3 py-2 rounded-lg ${
              activePlayer?.id === p.id ? 'bg-blue-900/40 border border-blue-700' : 'bg-gray-700/50'
            }`}
          >
            <div className="flex items-center gap-2">
              <span
                className={`w-2 h-2 rounded-full ${p.connected ? 'bg-green-400' : 'bg-gray-500'}`}
              />
              <span className={p.id === playerId ? 'font-bold' : ''}>
                {p.name}
                {p.id === playerId && ' (you)'}
              </span>
              {p.isCreator && isLobby && (
                <span className="text-xs bg-yellow-600/30 text-yellow-300 px-1.5 py-0.5 rounded">
                  host
                </span>
              )}
            </div>
            <div className="flex items-center gap-2">
              {!isLobby && (
                <span className={`font-mono text-sm ${p.totalScore <= 0 ? 'text-green-400' : 'text-red-400'}`}>
                  {p.totalScore > 0 ? '+' : ''}{p.totalScore}
                </span>
              )}
              {canKick && p.id !== playerId && (
                <button
                  onClick={() => kickPlayer(p.id)}
                  className="text-gray-500 hover:text-red-400 transition-colors text-sm"
                  title={`Kick ${p.name}`}
                >
                  ✕
                </button>
              )}
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}
