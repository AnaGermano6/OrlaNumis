// Mints of modern coins, for the collection map: coins name their mint in
// free text ("Imprensa Nacional - Casa da Moeda (INCM)", "Royal Mint of Madrid
// (M)") or by a mint mark that only means something within its country ("D"
// is Munich on a German coin, Denver on an American one).
import { normalizeMintName } from '@/utils/mintMap'

export interface MintPlace {
  /** "builtin:<id>" for these, "location:<id>" for the app's mint locations. */
  key: string
  name: string
  lat: number
  lng: number
  aliases: string[]
}

function mint(id: string, name: string, lat: number, lng: number, ...aliases: string[]): MintPlace {
  return { key: `builtin:${id}`, name, lat, lng, aliases }
}

// The same mints, names and aliases as the ones the server seeds for
// everyone (src/api/database/mint_locations.go), in Portuguese: a coin's
// old English name ("Austrian Mint") is an alias.
export const MODERN_MINTS: MintPlace[] = [
  mint('incm', 'Imprensa Nacional - Casa da Moeda', 38.7187, -9.1531, 'INCM', 'Imprensa Nacional-Casa da Moeda', 'Casa da Moeda de Lisboa', 'Lisboa', 'Lisbon', 'Lisbon Mint', 'Portuguese Mint'),
  mint('porto', 'Porto', 41.1496, -8.611, 'Casa da Moeda do Porto', 'Oporto', 'Porto Mint'),
  mint('royal-mint', 'Casa da Moeda Real do Reino Unido', 51.545, -3.387, 'Royal Mint', 'The Royal Mint', 'Royal Mint (Llantrisant)', 'Llantrisant'),
  mint('tower-hill', 'Casa da Moeda de Londres (Tower Hill)', 51.5099, -0.0728, 'Royal Mint (Tower Hill)', 'Tower Hill', 'Tower Mint', 'Londres', 'London'),
  mint('birmingham', 'Birmingham (Heaton)', 52.4862, -1.8904, 'Heaton', 'Ralph Heaton & Sons', 'Birmingham Mint', 'The Mint, Birmingham', 'Birmingham'),
  mint('paris', 'Casa da Moeda de Paris', 48.8566, 2.339, 'Monnaie de Paris', 'Paris Mint', 'Paris', 'Pessac'),
  mint('beaumont', 'Beaumont-le-Roger (B)', 49.0828, 0.7797, 'Monnaie de Paris (Beaumont-le-Roger)', 'Établissement monétaire de Beaumont-le-Roger', 'Beaumont-le-Roger'),
  mint('brussels', 'Casa da Moeda Real da Bélgica', 50.8503, 4.3517, 'Royal Mint of Belgium', 'Monnaie royale de Belgique', 'Koninklijke Munt van België', 'Bruxelas', 'Brussels', 'Bruxelles'),
  mint('utrecht', 'Casa da Moeda Real dos Países Baixos', 52.0907, 5.1214, 'Royal Dutch Mint', 'Koninklijke Nederlandse Munt', 'KNM', 'Casa da Moeda dos Países Baixos', 'Utrecht', 'Houten'),
  mint('vienna', 'Casa da Moeda da Áustria', 48.2016, 16.3795, 'Austrian Mint', 'Münze Österreich', 'Viena', 'Vienna', 'Wien'),
  mint('madrid', 'Casa da Moeda de Espanha', 40.4237, -3.6727, 'Royal Mint of Madrid', 'Fábrica Nacional de Moneda y Timbre', 'FNMT', 'Real Casa de la Moneda', 'Casa da Moeda de Madrid', 'Madrid'),
  mint('rome', 'Roma', 41.8935, 12.506, 'Istituto Poligrafico e Zecca dello Stato', 'IPZS', 'Zecca di Roma', 'Rome'),
  mint('croatia', 'Casa da Moeda da Croácia', 45.7975, 15.78, 'Croatian Mint', 'Hrvatska kovnica novca', 'Zagreb'),
  mint('kremnica', 'Kremnica', 48.7047, 18.9183, 'Mincovňa Kremnica', 'Kremnica Mint', 'Casa da Moeda de Kremnica'),
  mint('vilnius', 'Casa da Moeda da Lituânia', 54.6872, 25.2797, 'Lithuanian Mint', 'Lietuvos monetų kalykla', 'LMK', 'Vilnius'),
  mint('bern', 'Berna', 46.948, 7.4474, 'Swissmint', 'Eidgenössische Münzstätte', 'Bern', 'Berne'),
  mint('finland', 'Casa da Moeda da Finlândia', 60.2934, 25.0378, 'Mint of Finland', 'Suomen Rahapaja', 'Rahapaja', 'Vantaa'),
  mint('greece', 'Casa da Moeda Nacional do Banco da Grécia', 37.9838, 23.7275, 'Bank of Greece', 'Banco da Grécia', 'Atenas'),
  mint('hungary', 'Casa da Moeda Húngara', 47.4979, 19.0402, 'Hungarian Mint', 'Magyar Pénzverő', 'Budapeste', 'Budapest'),
  mint('warsaw', 'Casa da Moeda da Polónia', 52.2297, 21.0122, 'Casa da Moeda da Polônia', 'Mennica Polska', 'Polish Mint', 'Varsóvia', 'Warsaw'),
  mint('sofia', 'Casa da Moeda da Bulgária', 42.6977, 23.3219, 'Bulgarian Mint', 'Sófia', 'Sofia'),
  mint('bucharest', 'Casa da Moeda da Roménia', 44.4268, 26.1025, 'Monetăria Statului', 'Monetaria Statului', 'Romanian Mint', 'Bucareste', 'Bucharest', 'București'),
  mint('samokov', 'Casa da Moeda da Macedónia do Norte', 41.6833, 21.15, 'Fabrika Suvenir', 'Fabrika Suvenir Samokov', 'Samokov'),
  mint('st-petersburg', 'Casa da Moeda de São Petersburgo', 59.95, 30.3167, 'Saint Petersburg Mint', 'St. Petersburg Mint', 'Leningrad Mint', 'São Petersburgo', 'Saint Petersburg', 'Leninegrado', 'Leningrado', 'Leningrad'),
  mint('moscow', 'Casa da Moeda de Moscovo', 55.7558, 37.6173, 'Moscow Mint', 'Moscovo', 'Moscou', 'Moscow'),
  mint('brazil', 'Casa da Moeda do Brasil', -22.9068, -43.1729, 'Brazilian Mint', 'Rio de Janeiro'),
  mint('mexico', 'Casa da Moeda do México', 19.4326, -99.1332, 'Mexican Mint', 'Casa de Moneda de México', 'Cidade do México', 'Mexico City'),
  mint('chile', 'Casa da Moeda do Chile', -33.4489, -70.6693, 'Casa de Moneda de Chile', 'Chilean Mint'),
  mint('lima', 'Lima', -12.0464, -77.0428, 'Casa Nacional de Moneda', 'Casa da Moeda do Peru'),
  mint('ibague', 'Casa da Moeda da Colômbia', 4.4389, -75.2322, 'Fábrica de Moneda de Ibagué', 'Ibagué'),
  mint('winnipeg', 'Casa da Moeda Real do Canadá (Winnipeg)', 49.8519, -97.0551, 'Royal Canadian Mint of Winnipeg', 'Royal Canadian Mint (Winnipeg)', 'Winnipeg'),
  mint('ottawa', 'Casa da Moeda Real do Canadá (Ottawa)', 45.43, -75.7, 'Royal Canadian Mint', 'Royal Canadian Mint (Ottawa)', 'Ottawa'),
  mint('canberra', 'Casa da Moeda Real da Austrália', -35.312, 149.129, 'Royal Australian Mint', 'Camberra', 'Canberra'),
  mint('osaka', 'Casa da Moeda do Japão', 34.6997, 135.5206, 'Japan Mint', 'Osaka', 'Osaca'),
  mint('shah-alam', 'Shah Alam', 3.0733, 101.5185, 'Royal Mint of Malaysia', 'Bank Negara Malaysia Mint', 'Kilang Wang Bank Negara'),
  mint('peruri', 'Casa da Moeda da Indonésia', -6.3227, 107.3376, 'Perum Peruri', 'Peruri'),
  mint('philippines', 'Casa da Moeda das Filipinas', 14.676, 121.0437, 'BSP Security Plant Complex', 'Bangko Sentral ng Pilipinas'),
  mint('lahore', 'Lahore', 31.5204, 74.3587, 'Pakistan Mint'),
  mint('cairo', 'Casa da Moeda do Egito', 30.0444, 31.2357, 'Egyptian Mint Authority', 'Egyptian Mint', 'Cairo'),
  mint('algiers', 'Argel', 36.7538, 3.0588, 'Algiers', 'Alger'),
  mint('pretoria', 'Pretória', -25.7479, 28.2293, 'South African Mint', 'Pretoria'),
  mint('dublin', 'Casa da Moeda da Irlanda', 53.3498, -6.2603, 'Irish Mint', 'Central Bank of Ireland', 'Dublin'),
  mint('belgrade', 'Belgrado', 44.7866, 20.4489, 'Belgrade', 'Topčider'),
  mint('constantinople', 'Constantinopla', 41.0082, 28.9784, 'Kostantiniyye', 'Istambul', 'Istanbul'),
  mint('berlin', 'Berlim (A)', 52.52, 13.405, 'Staatliche Münze Berlin', 'Berlim', 'Berlin'),
  mint('munich', 'Munique (D)', 48.1351, 11.582, 'Bayerisches Hauptmünzamt', 'Munique', 'Munich', 'München'),
  mint('stuttgart', 'Estugarda (F)', 48.7758, 9.1829, 'Staatliche Münzen Baden-Württemberg', 'Estugarda', 'Stuttgart'),
  mint('karlsruhe', 'Karlsruhe (G)', 49.0069, 8.4037, 'Karlsruhe'),
  mint('hamburg', 'Hamburgo (J)', 53.5511, 9.9937, 'Hamburgische Münze', 'Hamburgo', 'Hamburg'),
  mint('philadelphia', 'Filadélfia (P)', 39.9526, -75.1652, 'Philadelphia Mint', 'Filadélfia', 'Philadelphia'),
  mint('denver', 'Denver (D)', 39.7392, -104.9903, 'Denver Mint', 'Denver'),
  mint('san-francisco', 'São Francisco (S)', 37.7749, -122.4194, 'San Francisco Mint', 'São Francisco', 'San Francisco'),
  mint('west-point', 'West Point (W)', 41.3915, -73.956, 'West Point Mint', 'West Point'),
]

/** Mint marks that name a mint only on a given country's coins (ISO code → mark → mint id). */
const MINT_MARKS: Record<string, Record<string, string>> = {
  DE: { a: 'berlin', d: 'munich', f: 'stuttgart', g: 'karlsruhe', j: 'hamburg' },
  US: { p: 'philadelphia', d: 'denver', s: 'san-francisco', w: 'west-point' },
  CH: { b: 'bern' },
  ES: { m: 'madrid' },
  MX: { mo: 'mexico' },
  IT: { r: 'rome', bi: 'birmingham' },
  FR: { a: 'paris', b: 'beaumont' },
  AR: { b: 'royal-mint' },
  RU: { l: 'st-petersburg', lmd: 'st-petersburg', spmd: 'st-petersburg', m: 'moscow', mmd: 'moscow' },
  RO: { 'state mint': 'bucharest' },
}

/** Finds a coin's mint among the places, from its free-text mint and its country (ISO code). */
export function findMintPlace(mintText: string, countryIso: string | undefined, places: MintPlace[]): MintPlace | undefined {
  const text = mintText.trim()
  if (!text) return undefined
  const byName = new Map<string, MintPlace>()
  for (const place of places) {
    for (const name of [place.name, ...place.aliases]) {
      const normalized = normalizeMintName(name)
      if (normalized && !byName.has(normalized)) byName.set(normalized, place)
    }
  }
  const builtin = (id: string | undefined) => (id ? places.find((place) => place.key === `builtin:${id}`) : undefined)
  const marks = countryIso ? MINT_MARKS[countryIso] : undefined
  // "Royal Mint of Madrid (M)": the name, then the name without the mark, then the mark.
  const inBrackets = [...text.matchAll(/\(([^)]*)\)/g)].map((match) => match[1] ?? '')
  const candidates = [text, text.replace(/\([^)]*\)/g, ' '), ...inBrackets]
  for (const candidate of candidates) {
    const normalized = normalizeMintName(candidate)
    if (!normalized) continue
    const found = byName.get(normalized) ?? builtin(marks?.[normalized])
    if (found) return found
  }
  return undefined
}
