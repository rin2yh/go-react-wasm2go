import { useRef, useState } from "react";
import { createHandlers } from "./handlers.js";

const SOUND = "data:audio/wav;base64,UklGRqQ+AABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YYA+AACA" + "gICA".repeat(5333);
const MEDIA = ["LoadStart", "DurationChange", "LoadedMetadata", "LoadedData", "CanPlay", "CanPlayThrough", "VolumeChange", "RateChange", "Seeking", "Seeked", "TimeUpdate", "Play", "Playing", "Pause", "Ended", "Emptied", "Error"];
function Media({ tag: Tag }) {
  const media = useRef(null);
  const [seen, setSeen] = useState({});
  const [muted, setMuted] = useState(false);
  const [src, setSrc] = useState(SOUND);
  const record = (e) => {
    const m = e.currentTarget, at = ["seeking", "seeked", "ended"].includes(e.type) ? m.currentTime : null;
    const got = [m.nodeName, m.paused, m.ended, m.muted, m.volume, m.playbackRate, e.type === "loadstart" ? null : m.duration || null, m.error?.code ?? null, at];
    setSeen((s) => (s[e.type] ? s : { ...s, [e.type]: got }));
  };
  const actions = {
    mute: () => setMuted(true), quiet: () => { media.current.volume = 0.5; }, slow: () => { media.current.playbackRate = 0.5; }, seek: () => { media.current.currentTime = 1; }, tail: () => { media.current.currentTime = 1.9; },
    play: () => media.current.play(), pause: () => media.current.pause(), break: () => setSrc("data:audio/wav;base64,AAAA"),
  };
  return (
    <section>
      <Tag ref={media} src={src} muted={muted} preload="auto" {...createHandlers(MEDIA, record)} />
      {Object.keys(actions).map((k) => <button key={k} id={`${Tag}-${k}`} onClick={actions[k]}>{k}</button>)}
      <pre id={`${Tag}-seen`}>{JSON.stringify(seen)}</pre>
    </section>
  );
}

export default () => <><Media tag="audio" /><Media tag="video" /></>;
