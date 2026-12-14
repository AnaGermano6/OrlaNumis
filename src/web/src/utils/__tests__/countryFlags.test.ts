import { describe, expect, it } from 'vitest'
import { countryEnglishName, countryFlag, countryFlagCode, flagOfCode, hasCountryFlag, withCountryFlag, withFlagOfCode } from '@/utils/countryFlags'

describe('country flags', () => {
  it('finds the flag of a country written in Portuguese or English, with or without accents', () => {
    expect(countryFlag('Croácia')).toBe('🇭🇷')
    expect(countryFlag('Croatia')).toBe('🇭🇷')
    expect(countryFlag('  africa do sul ')).toBe('🇿🇦')
    expect(countryFlagCode('Estados Unidos da América')).toBe('US')
    expect(countryFlagCode('Hong Kong')).toBe('HK')
  })

  it('knows the names collections use that the browser does not', () => {
    expect(countryFlagCode('Região Autónoma dos Açores')).toBe('PT')
    expect(countryFlagCode('Vaticano')).toBe('VA')
    expect(countryFlagCode('Macedónia')).toBe('MK')
    expect(countryFlagCode('Kosovo')).toBe('XK')
  })

  // Numista's names, and the older or other ones, whatever the browser calls
  // the country ("Chéquia", "Mianmar (Birmânia)", "Congo-Kinshasa"…).
  it("knows Numista's names of countries whatever the browser's own are", () => {
    const names: Record<string, string> = {
      'República Checa': 'CZ',
      Myanmar: 'MM',
      'Trinidade e Tobago': 'TT',
      'Trinidad e Tobago': 'TT',
      'Congo, República Democrática do': 'CD',
      'Congo, República do': 'CG',
      Bahrein: 'BH',
      Åland: 'AX',
      Antártica: 'AQ',
      Palestina: 'PS',
      'Terras Austrais e Antárticas Francesas': 'TF',
      Maurícias: 'MU',
      'Ilhas Maurício': 'MU',
      Suazilândia: 'SZ',
      'Macedónia do Norte': 'MK',
      // The eurozone flies the European Union's flag; "EZ" has none and would show as letters.
      'Zona do Euro': 'EU',
      China: 'CN',
      'China, República Popular da': 'CN',
      'China, República da': 'TW',
    }
    for (const [name, code] of Object.entries(names)) expect(countryFlagCode(name), name).toBe(code)
    expect(flagOfCode('EZ')).toBe('')
  })

  it('gives a colony its mother country\'s flag, and a part of a country its country\'s', () => {
    const names: Record<string, string> = {
      'Índias Ocidentais Britânicas': 'GB',
      'Gilbert e Ellice, Ilhas': 'GB',
      'Rodésia e Niassalândia': 'GB',
      'Médio Congo': 'FR',
      'Ubangi-Shari': 'FR',
      'Congo Belga': 'BE',
      'Congo Belga, Ruanda e Urundi': 'BE',
      'Galápagos, Ilhas': 'EC',
      'Ilha de Páscoa': 'CL',
      'Ilhas Chatham': 'NZ',
    }
    for (const [name, code] of Object.entries(names)) expect(countryFlagCode(name), name).toBe(code)
    // "Rodésia" alone is still drawn.
    expect(countryFlag('Rodésia')).toBe('')
    expect(hasCountryFlag('Rodésia')).toBe(true)
  })

  it("gives a country that no longer exists the living flag it flew, or a drawing (no emoji)", () => {
    // The same flag as a living country's: Czechoslovakia's, the Ottoman Empire's, a colony's.
    expect(countryFlag('Checoslováquia')).toBe('🇨🇿')
    expect(countryFlag('Império Otomano')).toBe('🇹🇷')
    expect(countryFlag('Índia Portuguesa')).toBe('🇵🇹')
    expect(countryFlag('Índias Orientais Holandesas')).toBe('🇳🇱')
    expect(countryFlag('África Ocidental Francesa')).toBe('🇫🇷')
    // Drawn, not an emoji.
    for (const name of ['União Soviética', 'Jugoslávia', 'Antilhas Holandesas', 'Indochina Francesa']) {
      expect(countryFlag(name)).toBe('')
      expect(hasCountryFlag(name)).toBe(true)
    }
    for (const name of ['Atlântida', '', null, undefined]) {
      expect(countryFlag(name)).toBe('')
      expect(hasCountryFlag(name)).toBe(false)
    }
  })

  it('puts the flag before the name, or leaves the name alone', () => {
    expect(withCountryFlag('Portugal')).toBe('🇵🇹 Portugal')
    expect(withCountryFlag('Jugoslávia')).toBe('Jugoslávia')
  })
})

describe('country names in English', () => {
  it("writes a country's own name in English, and leaves any other name as it is", () => {
    expect(countryEnglishName('Ucrânia')).toBe('Ukraine')
    expect(countryEnglishName('Reino Unido')).toBe('United Kingdom')
    expect(countryEnglishName('Estados Unidos da América')).toBe('United States')
    expect(countryEnglishName('Alemanha, República Federal da')).toBe('Germany')
    expect(countryEnglishName('San Marino')).toBe('San Marino')
    // A colony flies its mother country's flag, but is not that country.
    expect(countryEnglishName('Índia Portuguesa')).toBe('Índia Portuguesa')
    expect(countryEnglishName('Jugoslávia')).toBe('Jugoslávia')
    expect(countryEnglishName('  ')).toBeUndefined()
  })
})

describe('flags of ISO codes', () => {
  it('turns a code into its flag, and gives none to a former or private code', () => {
    expect(flagOfCode('PT')).toBe('🇵🇹')
    expect(flagOfCode('fr')).toBe('🇫🇷')
    expect(flagOfCode('EU')).toBe('🇪🇺')
    expect(flagOfCode('XK')).toBe('🇽🇰')
    for (const code of ['SU', 'YU', 'XA', 'PTE', '', null, undefined]) expect(flagOfCode(code)).toBe('')
  })

  it('puts the flag of a code before a name', () => {
    expect(withFlagOfCode('PT', 'Portugal · Escudos')).toBe('🇵🇹 Portugal · Escudos')
    expect(withFlagOfCode('SU', 'União Soviética')).toBe('União Soviética')
  })
})
