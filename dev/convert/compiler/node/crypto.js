const K = [];
for (let n = 2; K.length < 64; n++) {
  let prime = true;
  for (let d = 2; d * d <= n; d++) if (n % d === 0) { prime = false; break; }
  if (prime) K.push(Math.floor((Math.cbrt(n) % 1) * 4294967296));
}
const encode = (text) => Array.from(unescape(encodeURIComponent(String(text).toWellFormed())), (c) => c.charCodeAt(0));
const rotate = (x, n) => (x >>> n) | (x << (32 - n));
const sha256 = (message) => {
  const h = [0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19], bytes = message.slice(), bits = message.length * 8, w = [];
  bytes.push(0x80);
  while (bytes.length % 64 !== 56) bytes.push(0);
  for (let i = 7; i >= 0; i--) bytes.push(i >= 4 ? Math.floor(bits / 4294967296) >>> ((i - 4) * 8) & 255 : (bits >>> (i * 8)) & 255);
  for (let at = 0; at < bytes.length; at += 64) {
    for (let i = 0; i < 16; i++) w[i] = ((bytes[at + i * 4] << 24) | (bytes[at + i * 4 + 1] << 16) | (bytes[at + i * 4 + 2] << 8) | bytes[at + i * 4 + 3]) | 0;
    for (let i = 16; i < 64; i++) w[i] = (w[i - 16] + (rotate(w[i - 15], 7) ^ rotate(w[i - 15], 18) ^ (w[i - 15] >>> 3)) + w[i - 7] + (rotate(w[i - 2], 17) ^ rotate(w[i - 2], 19) ^ (w[i - 2] >>> 10))) | 0;
    let [a, b, c, d, e, f, g, k] = h;
    for (let i = 0; i < 64; i++) {
      const t1 = (k + (rotate(e, 6) ^ rotate(e, 11) ^ rotate(e, 25)) + ((e & f) ^ (~e & g)) + K[i] + w[i]) | 0, t2 = ((rotate(a, 2) ^ rotate(a, 13) ^ rotate(a, 22)) + ((a & b) ^ (a & c) ^ (b & c))) | 0;
      k = g; g = f; f = e; e = (d + t1) | 0; d = c; c = b; b = a; a = (t1 + t2) | 0;
    }
    const next = [a, b, c, d, e, f, g, k];
    for (let i = 0; i < 8; i++) h[i] = (h[i] + next[i]) | 0;
  }
  const out = [];
  for (const x of h) out.push((x >>> 24) & 255, (x >>> 16) & 255, (x >>> 8) & 255, x & 255);
  return out;
};
const createHmac = (algorithm, key) => {
  if (algorithm !== "sha256") throw new Error("only sha256 is available: " + algorithm);
  let pad = encode(key), data = [];
  if (pad.length > 64) pad = sha256(pad);
  while (pad.length < 64) pad.push(0);
  return {
    update(text) { data = data.concat(encode(text)); return this; },
    digest(encoding) {
      if (encoding !== "hex") throw new Error("only hex is available: " + encoding);
      return sha256(pad.map((x) => x ^ 0x5c).concat(sha256(pad.map((x) => x ^ 0x36).concat(data)))).map((x) => (x < 16 ? "0" : "") + x.toString(16)).join("");
    },
  };
};
module.exports = { createHmac };
