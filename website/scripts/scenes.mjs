// Draws the trail map and the night sky in the landing page's demo.
// Run from website/: scripts/with-node.sh node scripts/scenes.mjs
import sharp from 'sharp';

const W = 1600;
const H = 900;
const out = 'public/media/desktop';

const mix = (a, b, t) => a.map((v, i) => v + (b[i] - v) * t);
const clamp = (v) => Math.min(Math.max(v, 0), 1);
const smooth = (a, b, v) => {
  const t = clamp((v - a) / (b - a));
  return t * t * (3 - 2 * t);
};
const hex = (c) => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16));
// A colour from evenly spaced stops.
const ramp = (stops, t) => {
  const at = clamp(t) * (stops.length - 1);
  const i = Math.min(Math.floor(at), stops.length - 2);
  return mix(stops[i], stops[i + 1], at - i);
};

const hash = (x, y) => {
  const s = Math.sin(x * 127.1 + y * 311.7) * 43758.5453;
  return s - Math.floor(s);
};
function noise(x, y) {
  const [i, j] = [Math.floor(x), Math.floor(y)];
  const [u, v] = [x - i, y - j].map((t) => t * t * t * (t * (t * 6 - 15) + 10));
  const top = hash(i, j) + (hash(i + 1, j) - hash(i, j)) * u;
  const low = hash(i, j + 1) + (hash(i + 1, j + 1) - hash(i, j + 1)) * u;
  return top + (low - top) * v;
}
function fbm(x, y, octaves) {
  let sum = 0;
  for (let n = 0, size = 0.5; n < octaves; n++, size /= 2) sum += size * noise(x * 2 ** n + n * 17, y * 2 ** n + n * 9);
  return sum;
}

async function save(name, paint) {
  const data = Buffer.alloc(W * H * 3);
  for (let y = 0; y < H; y++) {
    for (let x = 0; x < W; x++) {
      const colour = paint(x / H, y / H, x, y);
      const grain = (hash(x, y) - 0.5) * 2.2; // keeps the gradients from banding
      for (let c = 0; c < 3; c++) data[(y * W + x) * 3 + c] = Math.round(Math.min(Math.max(colour[c] + grain, 0), 255));
    }
  }
  const info = await sharp(data, { raw: { width: W, height: H, channels: 3 } }).webp({ quality: 80 }).toFile(`${out}/${name}.webp`);
  console.log(name, info.size);
}

// Hills around a lake, in height bands with contour lines and light from the
// upper left.
const land = ['#3f7f6b', '#67a07a', '#9dbd86', '#cfd29a', '#ecd9a6', '#f3c79a', '#f7e3cf'].map(hex);
const water = ['#123a6b', '#1f5f99', '#3f8fc0'].map(hex);
const shore = 0.36;
const hill = (x, y, cx, cy, r, h) => h * Math.exp(-((x - cx) ** 2 + (y - cy) ** 2) / (r * r));
const height = (x, y) => {
  const [a, b] = [x + 0.16 * fbm(x * 2, y * 2, 3), y + 0.16 * fbm(x * 2 + 40, y * 2, 3)];
  return (
    0.24 + 0.42 * fbm(a * 2.1 + 3, b * 2.1, 5) +
    hill(a, b, 0.38, 0.3, 0.26, 0.42) + hill(a, b, 1.62, 0.34, 0.3, 0.5) + hill(a, b, 1.3, 1.02, 0.24, 0.3) + hill(a, b, 0.2, 1, 0.3, 0.26) -
    hill(a, b, 1.0, 0.62, 0.34, 0.36)
  );
};
await save('map', (x, y) => {
  const e = 1 / H;
  const h = height(x, y);
  const dx = height(x + e, y) - h;
  const dy = height(x, y + e) - h;
  if (h < shore) {
    const colour = ramp(water, smooth(shore - 0.2, shore, h));
    return mix(colour, [214, 236, 244], 0.8 * (1 - smooth(0.6, 2.2, (shore - h) / Math.hypot(dx, dy))));
  }
  const step = 0.035;
  const t = (h - shore) / 0.62;
  const band = Math.floor((h - shore) / step);
  let colour = mix(ramp(land, t), ramp(land, (band * step) / 0.62), 0.6);
  colour = colour.map((v) => v * (1 + Math.min(Math.max((dx + dy) * 34, -0.2), 0.16)));
  const off = (h - shore) / step - band;
  const pixels = (Math.min(off, 1 - off) * step) / Math.hypot(dx, dy);
  const index = Math.round((h - shore) / step) % 5 === 0;
  return mix(colour, [58, 74, 58], (index ? 0.5 : 0.24) * (1 - smooth(0.4, index ? 1.6 : 1.2, pixels)));
});

// A clear night over the same lake.
const air = ['#040720', '#0a1240', '#1c2370', '#4b3a94', '#a4568f', '#f08a72', '#ffc48a'].map(hex);
const stars = Array.from({ length: 1500 }, (_, i) => ({
  x: hash(i, 1) * W,
  y: hash(i, 2) ** 1.25 * H * 0.8,
  r: 0.45 + hash(i, 3) ** 14 * 1.7,
  a: 0.25 + 0.75 * hash(i, 4),
}));
const light = new Float32Array(W * H);
for (const s of stars) {
  const reach = Math.ceil(s.r * 6);
  for (let y = Math.max(0, Math.floor(s.y) - reach); y <= Math.min(H - 1, s.y + reach); y++) {
    for (let x = Math.max(0, Math.floor(s.x) - reach); x <= Math.min(W - 1, s.x + reach); x++) {
      const d = Math.hypot(x - s.x, y - s.y);
      light[y * W + x] += s.a * (Math.exp(-((d / s.r) ** 2)) + 0.12 * Math.exp(-d / (s.r * 1.8)));
    }
  }
}
const ridge = (x, base, rough, seed) => base - rough * fbm(x * 1.7 + seed, seed, 6);
await save('sky', (x, y, px, py) => {
  const far = ridge(x, 0.94, 0.24, 5);
  const near = ridge(x, 1.06, 0.3, 23);
  if (y > near) return [5, 7, 24];
  const sky = ramp(air, (y / 0.86) ** 1.7);
  if (y > far) return mix([38, 30, 84], sky, 0.18 + 0.25 * smooth(far, far + 0.2, y));
  // The milky way, a soft band across with dust in it.
  const across = (x - 0.95) * 0.62 + (y - 0.36) * 0.78;
  const along = (x - 0.95) * 0.78 - (y - 0.36) * 0.62;
  const cloud = Math.exp(-((across / 0.17) ** 2)) * smooth(0.25, 0.75, fbm(along * 3 + 9, across * 5 + 4, 6));
  const dust = smooth(0.42, 0.62, fbm(along * 4, across * 9 + 31, 5)) * Math.exp(-((across / 0.06) ** 2));
  const glow = cloud * (1 - 0.7 * dust) * (1 - smooth(0.38, 0.7, y));
  const colour = sky.map((v, i) => v + glow * [150, 140, 215][i]);
  const star = Math.min(light[py * W + px], 1.2) * (1 - 0.8 * smooth(0.45, 0.85, y));
  return colour.map((v, i) => v + star * [235, 238, 255][i]);
});
