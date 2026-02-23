import { useEffect, useState } from 'react';

interface DieProps {
  value: number;
  locked: boolean;
}

const dotPositions: Record<number, [number, number][]> = {
  1: [[50, 50]],
  2: [[25, 25], [75, 75]],
  3: [[25, 25], [50, 50], [75, 75]],
  4: [[25, 25], [75, 25], [25, 75], [75, 75]],
  5: [[25, 25], [75, 25], [50, 50], [25, 75], [75, 75]],
  6: [[25, 25], [75, 25], [25, 50], [75, 50], [25, 75], [75, 75]],
};

export function Die({ value, locked }: DieProps) {
  const [animating, setAnimating] = useState(false);
  const [displayValue, setDisplayValue] = useState(value);

  useEffect(() => {
    if (locked) {
      setDisplayValue(value);
      return;
    }
    // Animate through random values
    setAnimating(true);
    let frame = 0;
    const totalFrames = 6;
    const interval = setInterval(() => {
      frame++;
      if (frame >= totalFrames) {
        clearInterval(interval);
        setDisplayValue(value);
        setAnimating(false);
      } else {
        setDisplayValue(Math.floor(Math.random() * 6) + 1);
      }
    }, 50);
    return () => clearInterval(interval);
  }, [value, locked]);

  const dots = dotPositions[displayValue] || [];

  return (
    <div
      className={`w-16 h-16 sm:w-20 sm:h-20 rounded-xl flex items-center justify-center relative transition-all duration-300 ${
        locked
          ? 'bg-blue-600 border-2 border-blue-400 shadow-lg shadow-blue-500/30 scale-105'
          : 'bg-white border-2 border-gray-300 hover:border-gray-400'
      } ${animating ? 'animate-bounce' : ''}`}
    >
      <svg viewBox="0 0 100 100" className="w-12 h-12 sm:w-14 sm:h-14">
        {dots.map(([cx, cy], i) => (
          <circle
            key={i}
            cx={cx}
            cy={cy}
            r={10}
            fill={locked ? 'white' : '#1f2937'}
            className="transition-all duration-150"
          />
        ))}
      </svg>
      {locked && (
        <div className="absolute -top-1 -right-1 w-4 h-4 bg-blue-400 rounded-full flex items-center justify-center">
          <svg viewBox="0 0 20 20" className="w-2.5 h-2.5 text-white fill-current">
            <path d="M10 2a5 5 0 00-5 5v2a2 2 0 00-2 2v5a2 2 0 002 2h10a2 2 0 002-2v-5a2 2 0 00-2-2V7a5 5 0 00-5-5zm3 7V7a3 3 0 00-6 0v2h6z" />
          </svg>
        </div>
      )}
    </div>
  );
}
