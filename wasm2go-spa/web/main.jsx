import { createHostRoot } from "./dom/index.js";
import { createRoot } from "react-dom/client";
import App from "./App.jsx";

createRoot(createHostRoot()).render(<App />);
