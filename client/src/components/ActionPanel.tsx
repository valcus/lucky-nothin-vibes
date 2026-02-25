import { useState } from 'react';
import { useGameStore } from '../store/gameStore';
import type { Die } from '../api/types';

function computeScore(dice: Die[]): { total: number; contributions: { value: number; locked: boolean }[] } {
  const contributions = dice.map((d) => ({ value: d.value, locked: d.locked }));
  const total = dice.reduce((sum, d) => sum + (d.locked ? d.value : -d.value), 0);
  return { total, contributions };
}

function TurnScorePreview({ dice }: { dice: Die[] }) {
  const { total, contributions } = computeScore(dice);
  return (
    <div className="text-center text-sm py-1">
      <div className="flex gap-1.5 justify-center flex-wrap font-mono">
        {contributions.map((c, i) => (
          <span key={i} className={c.locked ? 'text-green-400' : 'text-red-400'}>
            {c.locked ? '+' : '-'}{c.value}
          </span>
        ))}
        <span className="text-gray-400">=</span>
        <span className={`font-bold ${total <= 0 ? 'text-green-400' : 'text-red-400'}`}>
          {total > 0 ? '+' : ''}{total}
        </span>
      </div>
    </div>
  );
}

export function ActionPanel() {
  const { game, playerId, sendAction } = useGameStore();
  if (!game) return null;

  // Lobby: show start button for creator
  if (game.phase === 'lobby') {
    const me = game.players.find((p) => p.id === playerId);
    if (!me?.isCreator) {
      return (
        <div className="text-center text-gray-400 py-4">
          Waiting for host to start the game...
        </div>
      );
    }
    return (
      <button
        onClick={() => sendAction({ type: 'start_game' })}
        disabled={game.players.length < 1}
        className="w-full py-3 bg-green-600 hover:bg-green-500 disabled:bg-gray-600 rounded-lg font-bold text-lg transition-colors"
      >
        Start Game ({game.players.length} player{game.players.length !== 1 ? 's' : ''})
      </button>
    );
  }

  // Finished
  if (game.phase === 'finished') {
    return <FinishedPanel />;
  }

  // Playing: each player sees their own controls
  if (!playerId) return null;
  const myRound = game.playerRounds[playerId];
  if (!myRound) return null;

  // Player already ready — show waiting message
  if (myRound.ready) {
    const readyCount = game.players.filter((p) => game.playerRounds[p.id]?.ready).length;
    return (
      <div className="text-center text-gray-400 py-4">
        Waiting for other players... ({readyCount}/{game.players.length} ready)
      </div>
    );
  }

  const showPreview = myRound.turnPhase !== 'all_match' && myRound.turnPhase !== 'pre_roll' && myRound.dice.length > 0;

  switch (myRound.turnPhase) {
    case 'pre_roll':
      return (
        <button
          onClick={() => sendAction({ type: 'roll' })}
          className="w-full py-4 bg-blue-600 hover:bg-blue-500 rounded-lg font-bold text-xl transition-colors"
        >
          Roll
        </button>
      );
    case 'rolling':
      return (
        <div className="space-y-2">
          {showPreview && <TurnScorePreview dice={myRound.dice} />}
          <RollPanel />
        </div>
      );
    case 'locking':
      return <LockPanel />;
    case 'straight_choice':
      return <StraightPanel />;
    case 'all_match':
      return <AllMatchPanel />;
    case 'scoring':
      return (
        <div className="space-y-2">
          {showPreview && <TurnScorePreview dice={myRound.dice} />}
          <ScoringPanel />
        </div>
      );
    default:
      return null;
  }
}

function RollPanel() {
  const { game, playerId, sendAction } = useGameStore();
  if (!game || !playerId) return null;
  const myRound = game.playerRounds[playerId];
  if (!myRound) return null;
  const canRoll = myRound.rollNumber < 3;

  return (
    <div className="space-y-2">
      {canRoll ? (
        <button
          onClick={() => sendAction({ type: 'roll' })}
          className="w-full py-3 bg-blue-600 hover:bg-blue-500 rounded-lg font-bold text-lg transition-colors"
        >
          Roll ({3 - myRound.rollNumber} left)
        </button>
      ) : (
        <div className="text-center text-gray-400 py-4">No rolls remaining</div>
      )}
    </div>
  );
}

function LockPanel() {
  const { game, playerId, sendAction, lockPreviewValue: selectedValue, setLockPreviewValue: setSelectedValue } = useGameStore();
  if (!game || !playerId) return null;
  const myRound = game.playerRounds[playerId];
  if (!myRound) return null;

  // Find all tied most-common values (including already-locked ones)
  const freq: Record<number, number> = {};
  for (const d of myRound.dice) {
    freq[d.value] = (freq[d.value] || 0) + 1;
  }
  const maxFreq = Math.max(...Object.values(freq));
  const tiedValues = Object.entries(freq)
    .filter(([, count]) => count === maxFreq)
    .map(([v]) => Number(v));

  // Simulate LockOnlyValue: unlock all, then lock dice matching selectedValue
  const previewDice = selectedValue !== null
    ? myRound.dice.map((d) => ({ ...d, locked: d.value === selectedValue }))
    : null;

  return (
    <div className="space-y-3">
      <p className="text-center text-yellow-300 font-medium">Tie! Choose which value to lock:</p>
      {previewDice && <TurnScorePreview dice={previewDice} />}
      <div className="flex gap-3 justify-center">
        {tiedValues.map((v) => {
          const isSelected = selectedValue === v;
          const alreadyLocked = !myRound.dice.some((d) => d.value === v && !d.locked);
          return (
            <button
              key={v}
              onClick={() => setSelectedValue(v)}
              className={`px-6 py-3 rounded-lg font-bold text-xl transition-colors ${
                isSelected
                  ? 'bg-yellow-400 text-gray-900 ring-2 ring-yellow-300'
                  : alreadyLocked
                    ? 'bg-yellow-800 hover:bg-yellow-700 text-yellow-400'
                    : 'bg-yellow-600 hover:bg-yellow-500'
              }`}
            >
              {v}{alreadyLocked ? ' (locked)' : ''}
            </button>
          );
        })}
      </div>
      {selectedValue !== null && (
        <div className="flex justify-center">
          <button
            onClick={() => sendAction({ type: 'lock_choice', lockValue: selectedValue })}
            className="px-8 py-2 bg-yellow-600 hover:bg-yellow-500 rounded-lg font-bold transition-colors"
          >
            Confirm Lock {selectedValue}
          </button>
        </div>
      )}
    </div>
  );
}

function StraightPanel() {
  const { game, playerId, sendAction } = useGameStore();
  const [selectedAdd, setSelectedAdd] = useState<boolean | null>(null);
  if (!game || !playerId) return null;
  const myRound = game.playerRounds[playerId];
  if (!myRound) return null;

  const currentTotal = computeScore(myRound.dice).total;
  const previewScore = selectedAdd !== null ? currentTotal + (selectedAdd ? 21 : -21) : null;

  return (
    <div className="space-y-3">
      <p className="text-center text-purple-300 font-medium">Straight! Add or subtract 21?</p>
      <TurnScorePreview dice={myRound.dice} />
      {previewScore !== null && (
        <p className="text-center text-sm">
          With straight:{' '}
          <span className={`font-bold ${previewScore <= 0 ? 'text-green-400' : 'text-red-400'}`}>
            {previewScore > 0 ? '+' : ''}{previewScore}
          </span>
        </p>
      )}
      <div className="flex gap-3 justify-center">
        <button
          onClick={() => setSelectedAdd(true)}
          className={`px-6 py-3 rounded-lg font-bold text-lg transition-colors ${
            selectedAdd === true
              ? 'bg-red-400 text-gray-900 ring-2 ring-red-300'
              : 'bg-red-600 hover:bg-red-500'
          }`}
        >
          +21
        </button>
        <button
          onClick={() => setSelectedAdd(false)}
          className={`px-6 py-3 rounded-lg font-bold text-lg transition-colors ${
            selectedAdd === false
              ? 'bg-green-400 text-gray-900 ring-2 ring-green-300'
              : 'bg-green-600 hover:bg-green-500'
          }`}
        >
          -21
        </button>
      </div>
      {selectedAdd !== null && (
        <div className="flex justify-center">
          <button
            onClick={() => sendAction({ type: 'straight_choice', addStraight: selectedAdd })}
            className="px-8 py-2 bg-purple-600 hover:bg-purple-500 rounded-lg font-bold transition-colors"
          >
            Confirm {selectedAdd ? '+21' : '-21'}
          </button>
        </div>
      )}
    </div>
  );
}

function AllMatchPanel() {
  const { sendAction } = useGameStore();

  return (
    <div className="space-y-3 text-center">
      <p className="text-emerald-300 font-medium text-lg">All dice match! Score resets to 0.</p>
      <button
        onClick={() => sendAction({ type: 'ack_all_match' })}
        className="px-6 py-3 bg-emerald-600 hover:bg-emerald-500 rounded-lg font-bold text-lg transition-colors"
      >
        OK
      </button>
    </div>
  );
}

function ScoringPanel() {
  const { game, playerId, sendAction } = useGameStore();
  if (!game || !playerId) return null;
  const myRound = game.playerRounds[playerId];
  if (!myRound) return null;

  const score = myRound.roundScore;

  return (
    <div className="space-y-3 text-center">
      <p className="text-gray-300">
        Round score:{' '}
        <span className={`font-bold text-2xl ${score <= 0 ? 'text-green-400' : 'text-red-400'}`}>
          {score > 0 ? '+' : ''}{score}
        </span>
      </p>
      <button
        onClick={() => sendAction({ type: 'ready' })}
        className="px-6 py-3 bg-blue-600 hover:bg-blue-500 rounded-lg font-bold text-lg transition-colors"
      >
        Ready
      </button>
    </div>
  );
}

function FinishedPanel() {
  const { game } = useGameStore();
  if (!game) return null;

  const sorted = [...game.players].sort((a, b) => a.totalScore - b.totalScore);
  const winner = sorted[0];

  return (
    <div className="space-y-4 text-center">
      <h2 className="text-2xl font-bold text-yellow-300">Game Over!</h2>
      <p className="text-lg">
        Winner: <span className="font-bold text-white">{winner.name}</span> with{' '}
        <span className={`font-bold ${winner.totalScore <= 0 ? 'text-green-400' : 'text-red-400'}`}>
          {winner.totalScore > 0 ? '+' : ''}{winner.totalScore}
        </span>
      </p>
      <div className="space-y-1">
        {sorted.map((p, i) => (
          <div key={p.id} className="flex justify-between text-sm">
            <span>
              {i + 1}. {p.name}
            </span>
            <span className="font-mono">
              {p.totalScore > 0 ? '+' : ''}{p.totalScore}
            </span>
          </div>
        ))}
      </div>
      <a
        href="/"
        className="inline-block px-6 py-2 bg-blue-600 hover:bg-blue-500 rounded-lg font-medium transition-colors"
      >
        New Game
      </a>
    </div>
  );
}
