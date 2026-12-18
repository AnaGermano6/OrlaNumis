import { beforeEach, describe, expect, it } from 'vitest'
import type { CoinRelease } from '@/api/client'
import { setLocale } from '@/i18n'
import { groupReleaseSeries, releaseSeriesName, releaseSeriesPeriod, releaseTitle } from '@/utils/coinReleases'

function release(fields: Partial<CoinRelease>): CoinRelease {
  return { source: 'mdp', kind: 'collector', country: 'FR', title: 'Coin', faceValue: 10, imageUrl: '', pageUrl: '', from: '2026-06', to: '2026-06', upcoming: false, owned: false, ...fields }
}

describe('coin release series', () => {
  beforeEach(() => setLocale('pt-PT'))

  it('reads the series a title names', () => {
    expect(releaseSeriesName('Astrological Signs - Pisces')).toBe('Astrological Signs')
    expect(releaseSeriesName('Lord of the Rings – Gollum')).toBe('Lord of the Rings')
    // The INCM names the coin first, its series after.
    expect(releaseSeriesName('Albarnaz — Faróis de Portugal')).toBe('Faróis de Portugal')
    expect(releaseSeriesName('Marilyn Monroe')).toBe('Marilyn Monroe')
  })

  it("puts a country's coins of one series together where the first comes, and leaves a lone coin as it is", () => {
    const entries = groupReleaseSeries([
      release({ title: 'Marilyn Monroe', faceValue: 10, pageUrl: 'm10' }),
      release({ title: 'Concorde', pageUrl: 'c' }),
      release({ title: 'Marilyn monroe', faceValue: 50, pageUrl: 'm50' }),
      release({ title: 'Marilyn Monroe', country: 'AT', pageUrl: 'at' }),
    ])
    expect(entries.map((entry) => (entry.kind === 'series' ? `${entry.name} (${entry.releases.length})` : entry.release.title))).toEqual(['Marilyn Monroe (2)', 'Concorde', 'Marilyn Monroe'])
  })

  it('names a series in the language the coins are shown in', () => {
    const coins = [
      release({ source: 'ecb', title: 'Croatian cities - Pula', titlePt: 'Cidades croatas - Pula', pageUrl: 'a' }),
      release({ source: 'ecb', title: 'Croatian cities - Zadar', titlePt: 'Cidades croatas - Zadar', pageUrl: 'b' }),
    ]
    expect(releaseTitle(coins[0]!)).toBe('Cidades croatas - Pula')
    expect(groupReleaseSeries(coins)[0]).toMatchObject({ kind: 'series', name: 'Cidades croatas' })
    setLocale('en')
    expect(groupReleaseSeries(coins)[0]).toMatchObject({ kind: 'series', name: 'Croatian cities' })
  })

  it("says a series' period from its first coin's to its last's", () => {
    // Spaces as plain ones: Intl puts thin ones around the dash.
    expect(releaseSeriesPeriod([release({ from: '2026-09', to: '2026-09' }), release({ from: '2026-03', to: '2026-03' })]).replace(/\s/g, ' ')).toBe('março – setembro de 2026')
    expect(releaseSeriesPeriod([release({ from: '2026-12', to: '2026-12' }), release({ from: '2026-01', to: '2026-12' })])).toBe('2026')
    // Coins known by the year, of two years.
    expect(releaseSeriesPeriod([release({ from: '2026-01', to: '2026-12' }), release({ from: '2025-01', to: '2025-12' })])).toBe('2025 – 2026')
  })
})
