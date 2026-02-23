import { useGameStore } from '../store/gameStore';

export function Scoreboard() {
  const game = useGameStore((s) => s.game);
  if (!game || game.phase === 'lobby') return null;

  const maxRounds = 10;

  return (
    <div className="bg-gray-800 rounded-xl p-4 overflow-x-auto">
      <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide mb-3">Scoreboard</h3>
      <table className="w-full text-sm">
        <thead>
          <tr className="text-gray-400">
            <th className="text-left py-1 pr-3">Player</th>
            {Array.from({ length: maxRounds }, (_, i) => (
              <th key={i} className="px-2 py-1 text-center">
                R{i + 1}
              </th>
            ))}
            <th className="pl-3 py-1 text-right">Total</th>
          </tr>
        </thead>
        <tbody>
          {game.players.map((p) => {
            const scores = game.roundScores?.[p.id] || [];
            return (
              <tr key={p.id} className="border-t border-gray-700">
                <td className="py-1 pr-3 font-medium truncate max-w-[100px]">{p.name}</td>
                {Array.from({ length: maxRounds }, (_, i) => (
                  <td key={i} className="px-2 py-1 text-center font-mono text-xs">
                    {scores[i] !== undefined ? (
                      <span className={scores[i] <= 0 ? 'text-green-400' : 'text-red-400'}>
                        {scores[i] > 0 ? '+' : ''}
                        {scores[i]}
                      </span>
                    ) : (
                      <span className="text-gray-600">-</span>
                    )}
                  </td>
                ))}
                <td className="pl-3 py-1 text-right font-mono font-bold">
                  <span className={p.totalScore <= 0 ? 'text-green-400' : 'text-red-400'}>
                    {p.totalScore > 0 ? '+' : ''}
                    {p.totalScore}
                  </span>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
