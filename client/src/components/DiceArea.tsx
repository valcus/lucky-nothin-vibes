import { useGameStore } from '../store/gameStore';
import { Die } from './Die';

export function DiceArea() {
  const { game, playerId, lockPreviewValue } = useGameStore();
  if (!game || game.phase !== 'playing' || !playerId) return null;

  const myRound = game.playerRounds[playerId];
  if (!myRound) return null;

  if (myRound.turnPhase === 'pre_roll') {
    return (
      <div className="flex gap-3 justify-center flex-wrap">
        {myRound.dice.map((_, i) => (
          <Die key={i} value={0} locked={false} />
        ))}
      </div>
    );
  }

  const dice = lockPreviewValue !== null && myRound.turnPhase === 'locking'
    ? myRound.dice.map((d) => ({ ...d, locked: d.value === lockPreviewValue }))
    : myRound.dice;

  return (
    <div className="flex gap-3 justify-center flex-wrap">
      {dice.map((die, i) => (
        <Die key={i} value={die.value} locked={die.locked} />
      ))}
    </div>
  );
}
