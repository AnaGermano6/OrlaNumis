import { describe, expect, it } from 'vitest'
import { setLocale } from '@/i18n'
import { byCountryName, countryMenuChoices, EXTINCT_COUNTRIES, extinctCountryFilter } from '@/utils/countryFilter'

describe('countries in alphabetical order', () => {
  it('puts accented names among the others, as the language orders them', () => {
    // The server's order: letter codes, accented names after "Z".
    const fromServer = ['Alemanha', 'Argentina', 'Argélia', 'Arábia Saudita', 'Bulgária', 'Bélgica', 'Zâmbia', 'África do Sul', 'Áustria']
      .map((country, index) => ({ country, count: index + 1 }))

    expect(byCountryName(fromServer).map((entry) => entry.country)).toEqual([
      'África do Sul', 'Alemanha', 'Arábia Saudita', 'Argélia', 'Argentina', 'Áustria', 'Bélgica', 'Bulgária', 'Zâmbia',
    ])
    // Each keeps its count, and the list given is left as it was.
    expect(byCountryName(fromServer)[0]).toEqual({ country: 'África do Sul', count: 8 })
    expect(fromServer[0]!.country).toBe('Alemanha')
  })
})

describe("a gallery's country menu", () => {
  it('puts the extinct countries in their alphabetical place, by their name, and the one chosen on its page after "All countries"', () => {
    setLocale('pt-PT')
    const countries = [{ country: 'Panamá', count: 1 }, { country: 'Países Baixos', count: 2 }, { country: 'Peru', count: 3 }]
      .sort((a, b) => a.country.localeCompare(b.country, 'pt'))
    const labels = (chosen: string, extinct = 2) => countryMenuChoices(countries, extinct, chosen).map((option) => option.label)

    expect(labels('')).toEqual(['Todos os países', 'Países Baixos (2)', 'Países extintos (2)', 'Panamá (1)', 'Peru (3)'])
    expect(countryMenuChoices(countries, 2, '')[2]!.value).toBe(EXTINCT_COUNTRIES)
    // Last, when no country comes after it; none when the collection has none.
    expect(labels('', 0)).toEqual(['Todos os países', 'Países Baixos (2)', 'Panamá (1)', 'Peru (3)'])
    expect(countryMenuChoices([{ country: 'Angola', count: 1 }], 1, '').map((option) => option.label)).toEqual(['Todos os países', 'Angola (1)', 'Países extintos (1)'])
    // One of them, chosen on its page.
    expect(labels(extinctCountryFilter('ussr'))).toEqual(['Todos os países', 'União Soviética', 'Países Baixos (2)', 'Países extintos (2)', 'Panamá (1)', 'Peru (3)'])
    expect(labels(EXTINCT_COUNTRIES)).toEqual(['Todos os países', 'Países Baixos (2)', 'Países extintos (2)', 'Panamá (1)', 'Peru (3)'])
  })
})
