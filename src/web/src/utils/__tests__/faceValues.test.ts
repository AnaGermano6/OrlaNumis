import { describe, expect, it } from 'vitest'
import { compareFaceValues, faceValueOrder } from '@/utils/faceValues'

describe('faceValues', () => {
  it('reads a unit without case, accents or plural, and an amount', () => {
    expect(faceValueOrder('2½ Euros')).toEqual(['euro', 2.5])
    expect(faceValueOrder('2,5 Escudos')).toEqual(['escudo', 2.5])
    expect(faceValueOrder('10.000 Reis')).toEqual(['rei', 10000])
    expect(faceValueOrder('1/2 Penny')).toEqual(['penny', 0.5])
    expect(faceValueOrder('5 Pence')).toEqual(['penny', 5])
    expect(faceValueOrder('10 Cêntimos')).toEqual(['centimo', 10])
    expect(faceValueOrder('Sovereign')).toEqual(['sovereign', 0])
  })

  it('sorts by unit, then amount, as the gallery filter', () => {
    const sorted = ['20 Euro', '5 Pence', '1 Escudo', '2½ Euro', '1 Penny', '10 Escudos', '1 Euro'].sort(compareFaceValues)
    expect(sorted).toEqual(['1 Escudo', '10 Escudos', '1 Euro', '2½ Euro', '20 Euro', '1 Penny', '5 Pence'])
  })
})
