import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useGameStore } from '../store/gameStore';
import { PlayerList } from './PlayerList';
import { RoundInfo } from './RoundInfo';
import { DiceArea } from './DiceArea';
import { ActionPanel } from './ActionPanel';
import { Scoreboard } from './Scoreboard';
import { HowToPlay } from './HowToPlay';

export function GameBoard() {
  const { code } = useParams<{ code: string }>();
  const navigate = useNavigate();
  const { game, playerId, gameCode, connectWs, joinGame, error, leaveGame, kicked } = useGameStore();
  const [joinName, setJoinName] = useState('');
  const [joining, setJoining] = useState(false);
  const [joinError, setJoinError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const upperCode = code?.toUpperCase() || '';

  // Check if we have a stored playerId for this game
  const storedPlayerId = sessionStorage.getItem(`player_${upperCode}`);
  const effectivePlayerId = playerId && gameCode === upperCode ? playerId : storedPlayerId;

  useEffect(() => {
    if (kicked) {
      navigate('/');
    }
  }, [kicked, navigate]);

  useEffect(() => {
    if (effectivePlayerId && upperCode) {
      connectWs(upperCode, effectivePlayerId);
    }
  }, [effectivePlayerId, upperCode, connectWs]);

  // If we don't have a player ID, show join form
  if (!effectivePlayerId) {
    return (
      <div className="min-h-screen bg-gray-900 text-white flex items-center justify-center p-4">
        <div className="max-w-sm w-full bg-gray-800 rounded-xl p-6 space-y-4">
          <h2 className="text-lg font-semibold text-center">Join game {upperCode}</h2>
          {joinError && (
            <div className="bg-red-900/50 border border-red-700 rounded-lg p-3 text-red-200 text-sm">
              {joinError}
            </div>
          )}
          <form
            onSubmit={async (e) => {
              e.preventDefault();
              if (!joinName.trim()) return;
              setJoining(true);
              setJoinError(null);
              try {
                await joinGame(upperCode, joinName.trim());
              } catch (err: unknown) {
                setJoinError(err instanceof Error ? err.message : 'Failed to join');
              } finally {
                setJoining(false);
              }
            }}
            className="space-y-3"
          >
            <input
              type="text"
              placeholder="Your name"
              value={joinName}
              onChange={(e) => setJoinName(e.target.value)}
              className="w-full px-4 py-2 bg-gray-700 rounded-lg border border-gray-600 focus:border-blue-500 focus:outline-none"
              maxLength={20}
              autoFocus
            />
            <button
              type="submit"
              disabled={joining || !joinName.trim()}
              className="w-full py-2 bg-green-600 hover:bg-green-500 disabled:bg-gray-600 disabled:cursor-not-allowed rounded-lg font-medium transition-colors"
            >
              Join
            </button>
          </form>
          <button
            onClick={() => navigate('/')}
            className="w-full py-2 text-gray-400 hover:text-white text-sm transition-colors"
          >
            Back to lobby
          </button>
        </div>
      </div>
    );
  }

  if (!game) {
    return (
      <div className="min-h-screen bg-gray-900 text-white flex items-center justify-center">
        <div className="text-gray-400">Connecting...</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-900 text-white p-4">
      <div className="max-w-4xl mx-auto space-y-4">
        <header className="flex items-center justify-between">
          <h1 className="text-2xl font-bold">Lucky Nothin'</h1>
          <div className="flex items-center gap-3">
            <HowToPlay />
            <span className="text-gray-400 text-sm">Room:</span>
            <code className="bg-gray-800 px-3 py-1 rounded-lg font-mono text-lg tracking-widest">
              {game.code}
            </code>
            <button
              onClick={() => {
                navigator.clipboard.writeText(window.location.href);
                setCopied(true);
                setTimeout(() => setCopied(false), 2000);
              }}
              className="text-xs text-gray-400 hover:text-white transition-colors"
              title="Copy link"
            >
              {copied ? 'Copied!' : 'Copy Link'}
            </button>
            {game.phase !== 'finished' && (
              <button
                onClick={() => {
                  if (confirm('Are you sure you want to leave this game?')) {
                    leaveGame();
                    navigate('/');
                  }
                }}
                className="text-xs text-red-400 hover:text-red-300 transition-colors"
              >
                Leave Game
              </button>
            )}
          </div>
        </header>

        {error && (
          <div className="bg-red-900/50 border border-red-700 rounded-lg p-3 text-red-200 text-sm">
            {error}
          </div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-[1fr_250px] gap-4">
          <div className="space-y-4">
            <RoundInfo />
            <div className="bg-gray-800 rounded-xl p-6 space-y-6">
              <DiceArea />
              <ActionPanel />
            </div>
            <Scoreboard />
          </div>
          <div>
            <PlayerList />
          </div>
        </div>
      </div>
    </div>
  );
}
