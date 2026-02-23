import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { Lobby } from './components/Lobby';
import { GameBoard } from './components/GameBoard';

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Lobby />} />
        <Route path="/game/:code" element={<GameBoard />} />
      </Routes>
    </BrowserRouter>
  );
}
