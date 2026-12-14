// The flag of a stored country name, as an emoji made from its ISO code
// ("Croácia" → 🇭🇷). Country names come in Portuguese or English, as Numista
// or a person writes them. A country that no longer exists (USSR,
// Yugoslavia, Ottoman Empire…) or a name that is not recognised has no flag.
import { EXTRA_COUNTRY_ALIASES, foldCountryName, lookupCountry } from '@/utils/worldCountries'
import { historicFlagImage } from '@/utils/historicFlags'

// Codes the browser names that have no flag: former countries, private or
// reserved codes, and the eurozone's (its flag is the European Union's).
const NO_FLAG = new Set(['AN', 'BU', 'CS', 'DD', 'DY', 'EZ', 'FX', 'HV', 'NH', 'NT', 'QO', 'QU', 'RH', 'SU', 'TP', 'VD', 'YD', 'YU', 'ZR', 'ZZ'])

// Names collections use that the browser does not, with the flag they fly.
// Some countries that no longer exist flew a living country's flag:
// Czechoslovakia the Czech Republic's, the Ottoman Empire Turkey's (the same
// crescent and star), and colonies their mother country's.
const FLAG_ALIASES: Record<string, string[]> = {
  ...EXTRA_COUNTRY_ALIASES,
  CZ: [...(EXTRA_COUNTRY_ALIASES.CZ ?? []), 'Checoslováquia', 'Tchecoslováquia', 'Czechoslovakia'],
  TR: ['Império Otomano', 'Ottoman Empire'],
  // The Republic of China, which since 1928 flies the flag Taiwan flies;
  // "China, República Popular da" is China's.
  TW: ['China, República da', 'República da China', 'Republic of China'],
  NL: [...(EXTRA_COUNTRY_ALIASES.NL ?? []), 'Índias Orientais Holandesas', 'Índias Orientais Neerlandesas', 'Netherlands East Indies', 'Dutch East Indies'],
  FR: ['África Ocidental Francesa', 'French West Africa', 'África Equatorial Francesa', 'French Equatorial Africa', 'Médio Congo', 'Middle Congo', 'Ubangi-Shari', 'Oubangui-Chari', 'Alto Senegal e Níger', 'Alto Senegal de Níger', 'Upper Senegal and Niger'],
  GB: [...(EXTRA_COUNTRY_ALIASES.GB ?? []), 'Índia Britânica', 'British India', 'África Oriental Britânica', 'British East Africa', 'África Ocidental Britânica', 'British West Africa', 'Estabelecimentos do Estreito', 'Straits Settlements', 'Terra Nova', 'Newfoundland', 'Índias Ocidentais Britânicas', 'British West Indies', 'Guiana Britânica e Índias Ocidentais Britânicas', 'British Guiana and West Indies', 'Ilhas Gilbert e Ellice', 'Gilbert e Ellice, Ilhas', 'Gilbert and Ellice Islands', 'Ilhas Leeward', 'Leeward, Ilhas', 'Leeward Islands', 'Rodésia e Niassalândia', 'Rhodesia and Nyasaland', 'Companhia Britânica das Índias Orientais', 'British East India Company', 'Dependências da Coroa Britânica', 'British Crown Dependencies'],
  BE: ['Congo Belga', 'Belgian Congo', 'Congo Belga, Ruanda e Urundi', 'Ruanda-Urundi', 'Belgian Congo and Ruanda-Urundi'],
  EC: ['Galápagos', 'Ilhas Galápagos', 'Galápagos, Ilhas', 'Galapagos Islands'],
  CL: ['Ilha de Páscoa', 'Easter Island'],
  NZ: ['Ilhas Chatham', 'Chatham Islands', 'Ilhas Auckland', 'Auckland Islands'],
  PT: ['Região Autónoma dos Açores', 'Açores', 'Azores', 'Região Autónoma da Madeira', 'Madeira', 'Índia Portuguesa', 'Portuguese India'],
  MK: [...(EXTRA_COUNTRY_ALIASES.MK ?? []), 'Macedónia', 'Macedônia', 'Macedonia'],
  VA: ['Vaticano', 'Vatican', 'Santa Sé', 'Holy See'],
  EU: ['Área do euro', 'Euro area', 'Eurozone', 'Zona euro', 'Zona do Euro'],
}

let index: Map<string, string> | null = null

function countryIndex(): Map<string, string> {
  if (index) return index
  index = new Map()
  const add = (name: string, code: string) => {
    const folded = foldCountryName(name)
    if (folded && !index!.has(folded)) index!.set(folded, code)
  }
  for (const [code, aliases] of Object.entries(FLAG_ALIASES)) {
    for (const alias of aliases) add(alias, code)
  }
  const displays = ['pt-PT', 'pt', 'en'].flatMap((language) => {
    try {
      return [new Intl.DisplayNames([language], { type: 'region' })]
    } catch {
      return []
    }
  })
  for (let first = 65; first <= 90; first += 1) {
    for (let second = 65; second <= 90; second += 1) {
      const code = String.fromCharCode(first, second)
      if (NO_FLAG.has(code) || code.startsWith('X') && code !== 'XK') continue
      for (const display of displays) {
        let name: string | undefined
        try {
          name = display.of(code)
        } catch {
          name = undefined
        }
        // "Hong Kong, RAE da China" is also just "Hong Kong".
        if (name && name !== code) for (const variant of [name, name.split(',')[0] ?? '']) add(variant, code)
      }
    }
  }
  return index
}

/** The ISO code a stored country name has a flag for, or undefined. */
export function countryFlagCode(country: string | null | undefined): string | undefined {
  const name = country?.trim()
  if (!name) return undefined
  const code = lookupCountry(countryIndex(), name)
  return code && /^[A-Z]{2}$/.test(code) && !NO_FLAG.has(code) ? code : undefined
}

/**
 * A country's name in English ("Ucrânia" → "Ukraine"), as sources searched in
 * English write it. A name that is not the country's own (a former country, a
 * colony that flies another's flag, a name not recognised) comes back as it is.
 */
export function countryEnglishName(country: string | null | undefined): string | undefined {
  const name = country?.trim()
  if (!name) return undefined
  const code = countryFlagCode(name)
  if (!code) return name
  const own = new Set((EXTRA_COUNTRY_ALIASES[code] ?? []).map(foldCountryName))
  let english: string | undefined
  for (const language of ['pt-PT', 'pt', 'en']) {
    try {
      const display = new Intl.DisplayNames([language], { type: 'region' }).of(code)
      if (!display || display === code) continue
      own.add(foldCountryName(display))
      own.add(foldCountryName(display.split(',')[0] ?? ''))
      if (language === 'en') english = display
    } catch {
      // A browser without region names keeps the name as it is.
    }
  }
  const candidates = [name, name.replace(/\([^)]*\)/g, ' '), name.split(',')[0] ?? '']
  return english && candidates.some((candidate) => own.has(foldCountryName(candidate))) ? english : name
}

/** The flag emoji of an ISO country code ("HR" → 🇭🇷), or '' when it has none. */
export function flagOfCode(code: string | null | undefined): string {
  const upper = code?.trim().toUpperCase() ?? ''
  if (!/^[A-Z]{2}$/.test(upper) || NO_FLAG.has(upper) || upper.startsWith('X') && upper !== 'XK') return ''
  return String.fromCodePoint(...[...upper].map((letter) => 0x1f1e6 + letter.charCodeAt(0) - 65))
}

/** The flag emoji of a stored country name, or '' when it has none. */
export function countryFlag(country: string | null | undefined): string {
  return flagOfCode(countryFlagCode(country))
}

/** Whether a country has a flag to show: an emoji, or a drawing of a country that no longer exists. */
export function hasCountryFlag(country: string | null | undefined): boolean {
  return Boolean(countryFlag(country) || historicFlagImage(country))
}

/** "🇭🇷 Croácia", or the name alone when it has no flag. */
export function withCountryFlag(country: string): string {
  const flag = countryFlag(country)
  return flag ? `${flag} ${country}` : country
}

/** A name with the flag of an ISO code before it, for text alone (a list's options). */
export function withFlagOfCode(code: string | null | undefined, name: string): string {
  const flag = flagOfCode(code)
  return flag ? `${flag} ${name}` : name
}
