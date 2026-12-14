import { Navigate, Route, Routes } from "react-router-dom";
import StartPage from "./components/StartPage";
import SessionPage from "./components/SessionPage";

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<StartPage />} />
      <Route path="/s/:sessionId" element={<SessionPage />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
