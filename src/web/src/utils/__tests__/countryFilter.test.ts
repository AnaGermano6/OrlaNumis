import { describe, expect, it } from 'vitest'
import { byCountryName } from '@/utils/countryFilter'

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
