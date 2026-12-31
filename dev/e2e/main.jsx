import { createRoot } from "react-dom/client";
import Bridge from "./stories/bridge.jsx";
import Deep from "./stories/deep.jsx";
import Events from "./stories/events.jsx";
import Form from "./stories/form.jsx";
import Ime from "./stories/ime.jsx";
import Layout from "./stories/layout.jsx";
import Media from "./stories/media.jsx";

const stories = { bridge: Bridge, deep: Deep, events: Events, form: Form, ime: Ime, layout: Layout, media: Media };
const Story = stories[location.hash.slice(1)] ?? (() => <ul>{Object.keys(stories).map((n) => <li key={n}><a href={`#${n}`}>{n}</a></li>)}</ul>);
window.addEventListener("hashchange", () => location.reload());
createRoot(document.getElementById("root")).render(<Story />);
