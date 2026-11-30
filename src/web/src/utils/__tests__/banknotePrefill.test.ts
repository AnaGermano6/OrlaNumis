import { beforeEach, describe, expect, it } from 'vitest'
import { setLocale } from '@/i18n'
import type { NumistaCatalogType } from '@/api/client'
import type { CatalogRegistry } from '@/types'
import { buildBanknotePrefill } from '@/utils/banknotePrefill'

const side = { description: '', lettering: '' }
const TYPE: NumistaCatalogType = {
  id: 1234,
  url: 'https://pt.numista.com/1234',
  title: '1000 Escudos (Pedro Álvares Cabral)',
  category: 'banknote',
  issuer: { code: 'portugal', name: 'Portugal' },
  issuingEntity: 'Banco de Portugal',
  minYear: 1996,
  maxYear: 2000,
  denomination: '1000 Escudos',
  rulers: ['Terceira República'],
  composition: 'Papel',
  diameterMm: 160,
  heightMm: 75,
  printers: ['Valora'],
  watermark: 'Pedro Álvares Cabral',
  series: 'Chapa 13',
  mints: [],
  obverse: { description: 'Pedro Álvares Cabral', lettering: 'BANCO DE PORTUGAL\nMIL ESCUDOS' },
  reverse: side,
  edge: side,
  references: [{ catalogue: 'P', number: '188c' }, { catalogue: 'XYZ', number: '9' }],
  photos: [],
}

const REGISTRY = [
  { catalog: 'Numista', volumeRequired: false },
  { catalog: 'Pick', volumeRequired: false },
] as CatalogRegistry[]

describe('buildBanknotePrefill', () => {
  beforeEach(() => setLocale('pt-PT'))

  it('fills a banknote from its Numista type', () => {
    const { fields, references } = buildBanknotePrefill({ type: TYPE, wishlist: false }, { categories: ['Modern', 'Other'], eras: ['modern'], registry: REGISTRY })

    expect(fields).toMatchObject({
      kind: 'banknote',
      name: '1000 Escudos (Pedro Álvares Cabral) – Portugal',
      category: 'Modern',
      era: 'modern',
      denomination: '1000 Escudos',
      ruler: 'Banco de Portugal',
      series: 'Chapa 13',
      dateRange: '1996–2000',
      material: 'Paper',
      widthMm: 160,
      heightMm: 75,
      printer: 'Valora',
      watermark: 'Pedro Álvares Cabral',
      obverseInscription: 'BANCO DE PORTUGAL / MIL ESCUDOS',
    })
    // Numista's "P" is the Pick catalogue; an unknown catalogue goes to the notes.
    expect(references).toEqual([
      { catalog: 'Numista', number: '1234', uri: 'https://pt.numista.com/1234' },
      { catalog: 'Pick', number: '188c' },
    ])
    expect(fields.notes).toContain('XYZ 9')
    expect(fields).toMatchObject({ signatures: '', noteVariant: '', numistaIssueId: undefined })
  })

  it("takes the printed date, signatories and Pick number of the issue picked", () => {
    const issue = {
      id: 77, year: 1996, month: 1, day: 18, pick: '188a', mintage: 1000,
      signatures: [{ name: 'António de Sousa', title: 'Governor' }, { name: 'Luís Campos e Cunha', title: 'Deputy Governor' }],
    }
    const { fields, references } = buildBanknotePrefill({ type: TYPE, issue, wishlist: false }, { categories: ['Modern'], eras: ['modern'], registry: REGISTRY })

    expect(fields).toMatchObject({
      name: '1000 Escudos (Pedro Álvares Cabral) 1996 – Portugal',
      dateRange: '18 de janeiro de 1996',
      year: 1996,
      signatures: 'António de Sousa / Luís Campos e Cunha',
      noteVariant: '',
      numistaIssueId: 77,
    })
    expect(references).toContainEqual({ catalog: 'Pick', number: '188a' })
    expect(references.filter((reference) => reference.catalog === 'Pick')).toHaveLength(1)

    const specimen = buildBanknotePrefill({ type: TYPE, issue: { id: 78, year: 1996, pick: '188s', variant: 'specimen' }, wishlist: false }, { categories: [], eras: [], registry: [] })
    // Without Pick in the registry the number stays in the notes.
    expect(specimen.fields).toMatchObject({ dateRange: '1996', noteVariant: 'specimen', signatures: '' })
    expect(specimen.references.some((reference) => reference.catalog === 'Pick')).toBe(false)
  })

  it("makes a souvenir note of a 0 euro note of Numista's exonumia, worth 0 euro", () => {
    const zeroEuro: NumistaCatalogType = {
      ...TYPE, id: 320705, url: 'https://pt.numista.com/320705', title: '0 Euro (Torre de Belém)', category: 'exonumia',
      issuingEntity: undefined, denomination: undefined, monetarySystem: undefined, series: undefined, minYear: 2018, maxYear: 2018,
      rulers: [], references: [], diameterMm: 135, heightMm: 74, printers: ['Oberthur Fiduciaire'],
    }
    const { fields, references } = buildBanknotePrefill({ type: zeroEuro, issue: { id: 5, year: 2018, variant: 'specimen' }, wishlist: false }, { categories: ['Modern'], eras: ['modern'], registry: REGISTRY })

    expect(fields).toMatchObject({
      kind: 'banknote',
      name: '0 Euro (Torre de Belém) 2018 – Portugal',
      noteVariant: 'souvenir',
      denomination: '0 Euro',
      monetarySystem: 'Euro',
      country: 'Portugal',
      widthMm: 135,
      heightMm: 74,
      printer: 'Oberthur Fiduciaire',
    })
    expect(references).toEqual([{ catalog: 'Numista', number: '320705', uri: 'https://pt.numista.com/320705' }])

    // What Numista says of its value comes first; another souvenir note is not taken for a 0 euro note.
    expect(buildBanknotePrefill({ type: { ...zeroEuro, denomination: '0 Euro', monetarySystem: 'Euro souvenir' }, wishlist: false }, { categories: [], eras: [], registry: [] }).fields)
      .toMatchObject({ denomination: '0 Euro', monetarySystem: 'Euro souvenir', noteVariant: 'souvenir' })
    expect(buildBanknotePrefill({ type: { ...zeroEuro, title: '0 Dollar (Statue of Liberty)' }, wishlist: false }, { categories: [], eras: [], registry: [] }).fields)
      .toMatchObject({ denomination: '', monetarySystem: '', noteVariant: 'souvenir' })
  })
})
