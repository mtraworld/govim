// Puts the photos of the landing page's demo on one sheet, five in a row. They
// are from Wikimedia Commons, each released as CC0.
// Run from website/: scripts/with-node.sh node scripts/photos.mjs
import { setTimeout as sleep } from 'node:timers/promises';
import sharp from 'sharp';

const width = 384;
const height = 256;
const columns = 5;
const files = [
  'Lighthouse, harbor Saint-Martin-de-Ré, Ré island, Charente-Maritime, France.jpg',
  'Volčji Potok Arboretum 2015.jpeg',
  'Bike on a snowy street in Quebec City at night.jpg',
  'Price Building illuminated at night in Quebec City.jpg',
  'Squirrel in Jardin botanique Roger-Van den Hende, Quebec city, Canada.jpg',
  'Lavender field at La Seigneurie de l\'Île d\'Orléans 2.jpg',
  'Korg Synthesizer MS-20.jpg',
  'Parasols, Evening, Beach, Rincon de la Victoria, Andalusia, Spain.jpg',
  'Hydrochoerus hydrochaeris in Petrópolis, Rio de Janeiro, Brazil 09.jpg',
  'Looking down the Mandarines slope, Megève, 2025.jpg',
  'Telephone in the Botanical Garden of Sao Paulo.jpg',
  'Autumnal Retreat in Old Quebec- A Canvas of Fading Reds and Vibrant Oranges.jpg',
  'Blue fishing boat harbour Eretria Euboea Greece.jpg',
  '1949 Ford Custom Fordor Sedan.jpg',
  'Agios Minas bay Chalkida boats storm Greece.jpg',
];

const photos = [];
for (const [i, file] of files.entries()) {
  const url = `https://commons.wikimedia.org/wiki/Special:FilePath/${encodeURIComponent(file)}?width=500`;
  const answer = await fetch(url, { headers: { 'user-agent': 'photo-sheet/1.0 (one-off script, low rate)' } });
  if (!answer.ok) throw new Error(`${file}: ${answer.status} ${await answer.text()}`);
  const input = await sharp(Buffer.from(await answer.arrayBuffer())).resize(width, height, { fit: 'cover', position: 'attention' }).toBuffer();
  photos.push({ input, left: (i % columns) * width, top: Math.floor(i / columns) * height });
  await sleep(4000); // Commons limits how fast it answers
}
const sheet = { width: width * columns, height: height * Math.ceil(files.length / columns), channels: 3, background: '#000' };
const { size } = await sharp({ create: sheet }).composite(photos).webp({ quality: 62 }).toFile('public/media/desktop/photos.webp');
console.log(`${files.length} photos, ${size} bytes`);
