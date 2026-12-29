import { useState } from "react";
import { createRoot } from "react-dom/client";
function App() {
  const [n, set] = useState(0);
  return <button id="b" onClick={() => set(n + 1)}>押した回数: {n}</button>;
}
createRoot(document.getElementById("root")).render(<App />);
