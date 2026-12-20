// The order of face values, as the gallery's filter has them (the server's
// denominationOrder): by unit, alphabetically, without case, accents or
// plural ("Escudo" and "Escudos", "Penny" and "Pence" together), then by
// amount, the smallest first: 1, 2, 2½, 5, 10 Euro.

const FRACTIONS: Record<string, string> = { '½': '.5', '¼': '.25', '¾': '.75' }

// The units whose plural is not the singular and an "s".
const PLURALS: Record<string, string> = {
  pence: 'penny', groszy: 'grosz', grosze: 'grosz', zlote: 'zloty', zlotych: 'zloty', agorot: 'agora',
  sheqalim: 'sheqel', shekalim: 'shekel', lei: 'leu', leva: 'lev', stotinki: 'stotinka', kopiyok: 'kopiyka',
  kopiyky: 'kopiyka', kopeek: 'kopeyka', kopeyki: 'kopeyka', lipe: 'lipa', kune: 'kuna', lire: 'lira',
  centesimi: 'centesimo', pfennige: 'pfennig', kronor: 'krona', kronur: 'krona', koruny: 'koruna', korun: 'koruna',
  paise: 'paisa', dolare: 'dolar', reai: 'real', meticai: 'metical', bolivare: 'bolivar', colone: 'colon',
}

function singular(word: string): string {
  if (PLURALS[word]) return PLURALS[word]
  const trimmed = word.endsWith('s') ? word.slice(0, -1) : word
  return PLURALS[trimmed] ?? trimmed
}

function amountOf(word: string): number | null {
  let text = word
  if (/^[1-9]\d{0,2}(\.\d{3})+$/.test(text)) text = text.replace(/\./g, '')
  const fraction = text.match(/^(\d+)\/(\d+)$/)
  if (fraction) return Number(fraction[2]) ? Number(fraction[1]) / Number(fraction[2]) : null
  return /^\d+(\.\d+)?$/.test(text) ? Number(text) : null
}

/** A face value's unit (as compared) and amount: "2½ Euros" is ["euro", 2.5]; one with no amount is its unit, 0. */
export function faceValueOrder(denomination: string): [string, number] {
  let text = denomination.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/ł/g, 'l')
  text = text.replace(/(\d)?([½¼¾])/g, (_, digit: string | undefined, fraction: string) => `${digit ?? '0'}${FRACTIONS[fraction]}`)
  text = text.replace(/(\d),(\d)/g, '$1.$2')
  const words = text.split(/\s+/).filter(Boolean)
  if (!words.length) return ['', 0]
  const amount = amountOf(words[0]!)
  const unit = (amount === null ? words : words.slice(1)).map(singular).join(' ')
  return [unit, amount ?? 0]
}

/** Sorts face values as the gallery's filter does. */
export function compareFaceValues(a: string, b: string): number {
  const [unitA, amountA] = faceValueOrder(a)
  const [unitB, amountB] = faceValueOrder(b)
  if (unitA !== unitB) return unitA < unitB ? -1 : 1
  if (amountA !== amountB) return amountA - amountB
  return a.localeCompare(b)
}
