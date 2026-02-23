import { useGameStore } from '../store/gameStore';

export function RoundInfo() {
  const game = useGameStore((s) => s.game);
  if (!game || game.phase !== 'playing') return null;

  const activePlayer = game.players[game.activeIndex];

  return (
    <div className="flex items-center justify-between text-sm text-gray-400">
      <span>Round {game.round.roundNumber}/10</span>
      <span className="text-white font-medium">{activePlayer?.name}'s turn</span>
      <span>Roll {game.round.rollNumber}/3</span>
    </div>
  );
}
