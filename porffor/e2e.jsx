import { createRoot } from "react-dom/client";
import App from "../wasm2go-spa/e2e/App.jsx"; // QuickJS版と同じアプリ
createRoot(document.getElementById("root")).render(<App />);
