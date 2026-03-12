import { Routes, Route } from "react-router-dom";
import TopPage from "./pages/TopPage";

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<TopPage />} />
    </Routes>
  );
}
