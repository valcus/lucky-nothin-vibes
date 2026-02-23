import { useState } from 'react';
import { Modal } from './Modal';

interface HowToPlayProps {
  className?: string;
}

export function HowToPlay({ className }: HowToPlayProps) {
  const [open, setOpen] = useState(false);

  return (
    <>
      <button
        onClick={() => setOpen(true)}
        className={`text-gray-400 hover:text-white text-sm transition-colors ${className ?? ''}`}
      >
        How to Play
      </button>
      <Modal open={open} onClose={() => setOpen(false)}>
        <h2 className="text-xl font-bold mb-4">How to Play</h2>
        <div className="space-y-4 text-sm text-gray-300">
          <section>
            <h3 className="font-semibold text-white mb-1">Goal</h3>
            <p>Score as close to 0 as possible over 10 rounds. The player closest to 0 at the end wins.</p>
          </section>
          <section>
            <h3 className="font-semibold text-white mb-1">Each Turn</h3>
            <p>Roll 6 dice, up to 3 rolls per turn. After each roll, some dice get locked and can't be re-rolled.</p>
          </section>
          <section>
            <h3 className="font-semibold text-white mb-1">Locking</h3>
            <p>After each roll, the most common die value gets locked automatically. If there's a tie for most common, you choose which value to lock.</p>
          </section>
          <section>
            <h3 className="font-semibold text-white mb-1">Scoring</h3>
            <p>Locked dice count as positive points. Unlocked dice count as negative points. Your round score is the difference.</p>
          </section>
          <section>
            <h3 className="font-semibold text-white mb-1">Special Rolls</h3>
            <ul className="list-disc list-inside space-y-1">
              <li><span className="text-white">Straight</span> (1-2-3-4-5-6): Choose to score +21 or -21</li>
              <li><span className="text-white">All Match</span> (all same value): Score is 0</li>
            </ul>
          </section>
          <section>
            <h3 className="font-semibold text-white mb-1">Winning</h3>
            <p>After 10 rounds, the player with a total score closest to 0 wins!</p>
          </section>
        </div>
      </Modal>
    </>
  );
}
