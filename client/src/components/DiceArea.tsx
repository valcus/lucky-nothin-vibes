import { useGameStore } from '../store/gameStore';
import { Die } from './Die';

export function DiceArea() {
  const game = useGameStore((s) => s.game);
  if (!game || game.phase !== 'playing') return null;

  return (
    <div className="flex gap-3 justify-center flex-wrap">
      {game.round.dice.map((die, i) => (
        <Die key={i} value={die.value} locked={die.locked} />
      ))}
    </div>
  );
}
