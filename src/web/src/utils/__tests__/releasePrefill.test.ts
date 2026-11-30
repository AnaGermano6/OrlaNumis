import { beforeEach, describe, expect, it } from 'vitest'
import { setLocale } from '@/i18n'
import type { CoinRelease } from '@/api/client'
import { buildExtinctWishlistCoin, buildReleasePrefill, buildReleaseWishlistCoin, buildTypeWishlistCoin, completeReleasePrefill, releaseAddRoute, releaseDenomination, releaseFromQuery } from '@/utils/releasePrefill'
import type { CatalogPrefill } from '@/utils/numistaCatalogPrefill'

const OPTIONS = { categories: ['Roman', 'Modern', 'Other'], materials: ['Silver', 'Gold', 'Other'] }

function release(fields: Partial<CoinRelease>): CoinRelease {
  return {
    source: 'incm', kind: 'collector', country: 'PT', title: 'Faróis de Portugal', faceValue: 5, imageUrl: 'https://cdn/farois.jpg',
    pageUrl: 'https://loja.incm.pt/products/farois', from: '2025-11', to: '2025-11', upcoming: false, owned: false, ...fields,
  }
}

describe('release prefill', () => {
  beforeEach(() => {
    setLocale('pt-PT')
  })

  it('writes face values as the collection does', () => {
    expect(releaseDenomination(2)).toBe('2 euro')
    expect(releaseDenomination(7.5)).toBe('7½ euro')
    expect(releaseDenomination(0.5)).toBe('½ euro')
    expect(releaseDenomination(1.25)).toBe('1,25 euro')
    expect(releaseDenomination(200, 'PTE')).toBe('200 escudos')
    expect(releaseDenomination(1000, 'PTE')).toBe('1000 escudos')
    expect(releaseDenomination(1, 'PTE')).toBe('1 escudo')
    expect(releaseDenomination(2.5, 'PTE')).toBe('2½ escudos')
    // The currencies before the euro and outside it, below one in hundredths.
    expect(releaseDenomination(5, 'DEM')).toBe('5 marcos')
    expect(releaseDenomination(0.5, 'GBP')).toBe('50 pence')
    expect(releaseDenomination(0.01, 'GBP')).toBe('1 penny')
    expect(releaseDenomination(2, 'GBP')).toBe('2 libras')
    expect(releaseDenomination(0.25, 'USD')).toBe('25 cêntimos')
    expect(releaseDenomination(1, 'USD')).toBe('1 dólar')
    expect(releaseDenomination(1000, 'ITL')).toBe('1000 liras')
    expect(releaseDenomination(5, 'CHF')).toBe('5 francos suíços')
    expect(releaseDenomination(10, 'RUB')).toBe('10 rublos')
    expect(releaseDenomination(0.5, 'RON')).toBe('50 bani')
    expect(releaseDenomination(500, 'JPY')).toBe('500 ienes')
    expect(releaseDenomination(2, 'PLN')).toBe('2 złote')
    expect(releaseDenomination(0.5, 'IMP')).toBe('50 pence')
    expect(releaseDenomination(0.25, 'CAD')).toBe('25 cêntimos')
    expect(releaseDenomination(1, 'BRL')).toBe('1 real')
    expect(releaseDenomination(20, 'DKK')).toBe('20 coroas')
  })

  it("fills in a commemorative of another currency: no longer legal tender when the euro replaced it", () => {
    const brexit = buildReleasePrefill(release({ source: 'numista', kind: 'commemorative', country: 'GB', title: 'Brexit', faceValue: 0.5, currency: 'GBP', pageUrl: 'https://en.numista.com/catalogue/pieces7.html', from: '2020-01' }), OPTIONS)
    expect(brexit.fields).toMatchObject({ name: '50 pence 2020 – Brexit', denomination: '50 pence', country: 'Reino Unido', circulation: 'current_commemorative' })
    expect(brexit.references).toEqual([{ catalog: 'Numista', number: '7', uri: 'https://en.numista.com/catalogue/pieces7.html' }])
    const mark = buildReleasePrefill(release({ source: 'numista', kind: 'commemorative', country: 'DE', title: 'Kant', faceValue: 5, currency: 'DEM', from: '1974-01' }), OPTIONS)
    expect(mark.fields).toMatchObject({ denomination: '5 marcos', country: 'Alemanha', circulation: 'demonetized_commemorative' })
    // Through the address: its currency kept.
    const original = release({ source: 'numista', kind: 'commemorative', country: 'GB', faceValue: 0.5, currency: 'GBP' })
    expect(releaseFromQuery((releaseAddRoute(original) as { query: { release: string } }).query.release)?.currency).toBe('GBP')
    expect(releaseFromQuery(JSON.stringify({ ...original, currency: 'XYZ' }))?.currency).toBeUndefined()
  })

  it("fills in a mint's coin, its metal only when it comes in one", () => {
    const { fields, references } = buildReleasePrefill(release({ variants: ['Ouro Proof'], volume: 2500 }), OPTIONS)
    expect(fields).toMatchObject({
      name: '5 euro 2025 – Faróis de Portugal',
      category: 'Modern',
      material: 'Gold',
      denomination: '5 euro',
      year: 2025,
      country: 'Portugal',
      circulation: 'non_circulating',
      // From its mintage, as a starting point.
      rarity: 'very_rare',
      referenceUrl: 'https://loja.incm.pt/products/farois',
      referenceText: 'INCM',
      notes: 'Versões: Ouro Proof\nTiragem: 2\u00a0500',
      isWishlist: false,
    })
    expect(references).toEqual([])
    expect(buildReleasePrefill(release({ variants: ['BNC', 'Prata Proof'] }), OPTIONS).fields.material).toBe('Other')
  })

  it("leaves a joint issue's country to the user, and names the ECB in the app's language", () => {
    const { fields } = buildReleasePrefill(release({ source: 'ecb', kind: 'commemorative', country: 'EU', title: '35 years of the Erasmus programme', faceValue: 2, from: '2022-07' }), OPTIONS)
    expect(fields).toMatchObject({ name: '2 euro 2022 – 35 years of the Erasmus programme', country: '', circulation: 'current_commemorative', referenceText: 'BCE' })
  })

  it("saves a wishlist coin with a shop's page as its source, and another source's in the notes", () => {
    expect(buildReleaseWishlistCoin(release({ variants: ['Prata Proof'] }), OPTIONS)).toEqual({
      name: '5 euro 2025 – Faróis de Portugal',
      category: 'Modern',
      material: 'Silver',
      denomination: '5 euro',
      year: 2025,
      country: 'Portugal',
      circulation: 'non_circulating',
      rarity: undefined,
      referenceUrl: 'https://loja.incm.pt/products/farois',
      referenceText: 'INCM',
      notes: 'Versões: Prata Proof',
      quantity: 1,
      isWishlist: true,
      references: undefined,
    })
    // The ECB's year page lists every coin of the year: in the notes.
    const ecb = buildReleaseWishlistCoin(release({ source: 'ecb', kind: 'commemorative', title: 'Rotary', faceValue: 2, pageUrl: 'https://www.ecb.europa.eu/2026.html', from: '2026-07', volume: 500000 }), OPTIONS)
    expect(ecb).toMatchObject({ name: '2 euro 2026 – Rotary', referenceUrl: undefined, referenceText: undefined, isWishlist: true, circulation: 'current_commemorative' })
    expect(ecb.notes).toBe(`Tiragem: ${new Intl.NumberFormat('pt-PT').format(500000)}\nFonte: BCE – https://www.ecb.europa.eu/2026.html`)
    // A Numista coin keeps its Numista reference.
    const numista = buildReleaseWishlistCoin(release({ source: 'numista', kind: 'commemorative', title: 'Colombo', faceValue: 200, currency: 'PTE', pageUrl: 'https://pt.numista.com/catalogue/pieces100.html', from: '1991-01' }), OPTIONS)
    expect(numista).toMatchObject({ denomination: '200 escudos', referenceUrl: undefined, references: [{ catalog: 'Numista', number: '100', uri: 'https://pt.numista.com/catalogue/pieces100.html' }] })
    expect(numista.notes).toBe('Fonte: Numista – https://pt.numista.com/catalogue/pieces100.html')
    // The Vatican's shop is a shop: its page is the coin's own.
    const vatican = buildReleaseWishlistCoin(release({ source: 'cfn', kind: 'collector', country: 'VA', title: 'St. Francis of Assisi', faceValue: 5, pageUrl: 'https://www.cfn.va/en/numismatics/1193-st-francis.html', from: '2026-01' }), OPTIONS)
    expect(vatican).toMatchObject({ referenceUrl: 'https://www.cfn.va/en/numismatics/1193-st-francis.html', referenceText: 'CFN (Vaticano)' })
    const route = releaseAddRoute(release({ source: 'cfn', title: 'St. Francis of Assisi', faceValue: 5, from: '2026-01' })) as { query: { release: string } }
    expect(releaseFromQuery(route.query.release)?.source).toBe('cfn')
  })

  it('goes through the address and back, and reads nothing it does not trust', () => {
    const original = release({ variants: ['BNC'], volume: 10000, upcoming: true })
    const location = releaseAddRoute(original) as { name: string; query: { release: string } }
    expect(location.name).toBe('add-coin')
    expect(releaseFromQuery(location.query.release)).toEqual({ ...original, to: original.from, owned: false })

    expect(releaseFromQuery(undefined)).toBeNull()
    expect(releaseFromQuery('{oops')).toBeNull()
    expect(releaseFromQuery(JSON.stringify({ ...original, source: 'shop' }))).toBeNull()
    expect(releaseFromQuery(JSON.stringify({ ...original, faceValue: -1 }))).toBeNull()
    expect(releaseFromQuery(JSON.stringify({ ...original, pageUrl: 'javascript:alert(1)' }))?.pageUrl).toBe('')
    expect(releaseFromQuery(JSON.stringify({ ...original, imageUrl: 'http://cdn/farois.jpg' }))?.imageUrl).toBe('')
  })

  it("completes a release with its Numista type, keeping what the collection writes its own way", () => {
    const numista: CatalogPrefill = {
      fields: {
        name: '5 Euros (Lighthouses) 2025 – Portugal', country: 'Portugal', denomination: '5 Euros', year: 2025, era: 'modern', ruler: '',
        mint: 'Imprensa Nacional-Casa da Moeda', material: 'Silver', weightGrams: 14, diameterMm: 30, rarity: 'scarce', presentation: 'coincard',
        obverseInscription: 'PORTUGAL', reverseInscription: 'CABO DE SÃO VICENTE', obverseDescription: 'Coat of arms', reverseDescription: 'The lighthouse',
        notes: 'Numista: Lighthouses (Portugal) – https://pt.numista.com/catalogue/pieces601.html\nComposição: Prata 0,925\nTiragem: 3\u00a0000',
        isWishlist: false,
      },
      references: [{ catalog: 'Numista', number: '601', uri: 'https://pt.numista.com/catalogue/pieces601.html' }, { catalog: 'KM', number: '999' }],
    }
    const { fields, references } = completeReleasePrefill(release({ volume: 2500, variants: ['Prata Proof', 'BNC'] }), numista, OPTIONS)
    expect(fields).toMatchObject({
      // The release's.
      name: '5 euro 2025 – Faróis de Portugal', denomination: '5 euro', country: 'Portugal', year: 2025, circulation: 'non_circulating',
      referenceUrl: 'https://loja.incm.pt/products/farois', rarity: 'very_rare',
      // Numista's.
      era: 'modern', mint: 'Imprensa Nacional-Casa da Moeda', material: 'Silver', weightGrams: 14, diameterMm: 30, presentation: 'coincard',
      obverseInscription: 'PORTUGAL', reverseInscription: 'CABO DE SÃO VICENTE', obverseDescription: 'Coat of arms', reverseDescription: 'The lighthouse',
    })
    // The release's mintage, not Numista's.
    expect(fields.notes).toBe('Versões: Prata Proof, BNC\nTiragem: 2\u00a0500\nNumista: Lighthouses (Portugal) – https://pt.numista.com/catalogue/pieces601.html\nComposição: Prata 0,925')
    expect(references).toEqual(numista.references)

    // The metal a release says is kept; a Numista coin's own reference is not repeated.
    const gold = completeReleasePrefill(release({ source: 'numista', variants: ['Ouro Proof'], pageUrl: 'https://pt.numista.com/catalogue/pieces601.html' }), numista, OPTIONS)
    expect(gold.fields.material).toBe('Gold')
    expect(gold.references).toEqual(numista.references)
  })

  it("saves a coin of one of Germany's mints with its letter", () => {
    const coin = buildReleaseWishlistCoin(release({ source: 'ecb', kind: 'commemorative', country: 'DE', title: 'Wartburg', faceValue: 2, from: '2022-02' }), OPTIONS, 'G')
    expect(coin).toEqual(expect.objectContaining({ name: '2 euro 2022 – Wartburg (G)', mint: 'G', country: 'Alemanha', isWishlist: true }))
    expect(buildReleaseWishlistCoin(release({}), OPTIONS).mint).toBeUndefined()
  })

  it("saves a type set's type to the wishlist by its Numista type: its face value, the years it was struck in, no longer legal tender", () => {
    expect(buildTypeWishlistCoin({ key: 'type:501', title: '50 Centavos', country: 'PT', year: 1927, toYear: 1968, faceValue: 0.5, currency: 'PTE', pageUrl: 'https://pt.numista.com/catalogue/pieces501.html', owned: false }, OPTIONS)).toEqual({
      name: '50 Centavos',
      category: 'Modern',
      denomination: '50 centavos',
      year: undefined,
      dateRange: '1927–1968',
      country: 'Portugal',
      circulation: 'demonetized',
      referenceUrl: 'https://pt.numista.com/catalogue/pieces501.html',
      referenceText: 'Numista',
      quantity: 1,
      isWishlist: true,
      references: [{ catalog: 'Numista', number: '501', uri: 'https://pt.numista.com/catalogue/pieces501.html' }],
    })
    // Réis, struck in one year.
    expect(buildTypeWishlistCoin({ key: 'type:9', title: '1000 Réis', country: 'PT', year: 1898, faceValue: 1000, currency: 'PTR', pageUrl: 'https://pt.numista.com/catalogue/pieces9.html', owned: false }, OPTIONS))
      .toEqual(expect.objectContaining({ denomination: '1000 réis', year: 1898, dateRange: undefined }))
    expect(buildTypeWishlistCoin({ key: 'type:7', title: '2½ Escudos', country: 'PT', year: 1932, faceValue: 2.5, currency: 'PTE', owned: false }, OPTIONS).denomination).toBe('2½ escudos')
  })

  it('saves any coin of a country that no longer exists, written as the server counts it whatever the year', () => {
    expect(buildExtinctWishlistCoin({ key: 'extinct:portuguese-angola', extinct: 'portuguese-angola', countryName: 'Angola Portuguesa', year: 1575, toYear: 1975, owned: false }, 'Angola (colónia)', OPTIONS)).toEqual({
      name: 'Qualquer moeda · Angola (colónia)',
      category: 'Modern',
      dateRange: '1575–1975',
      country: 'Angola Portuguesa',
      circulation: 'demonetized',
      quantity: 1,
      isWishlist: true,
    })
  })
})
