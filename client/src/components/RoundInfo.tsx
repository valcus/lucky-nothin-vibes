import { useGameStore } from '../store/gameStore';

export function RoundInfo() {
  const { game, playerId } = useGameStore();
  if (!game || game.phase !== 'playing' || !playerId) return null;

  const myRound = game.playerRounds[playerId];
  const readyCount = game.players.filter((p) => game.playerRounds[p.id]?.ready).length;

  return (
    <div className="flex items-center justify-between text-sm text-gray-400">
      <span>Round {game.roundNumber}/10</span>
      {readyCount > 0 && (
        <span className="text-yellow-300">{readyCount}/{game.players.length} ready</span>
      )}
      <span>Roll {myRound?.rollNumber ?? 0}/3</span>
    </div>
  );
}
