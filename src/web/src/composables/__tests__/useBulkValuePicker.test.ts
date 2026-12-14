import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { BULK_CONFIRM_FROM, bulkChangeQuestion, useBulkValuePicker } from '../useBulkValuePicker'
import { setLocale } from '@/i18n'

describe('useBulkValuePicker', () => {
  beforeEach(() => setLocale('pt-PT'))
  afterEach(() => setLocale('en'))

  it('says the change chosen, as the forms name it', () => {
    const picker = useBulkValuePicker('coin', () => 30)
    picker.picking.value = 'rarity'
    expect(picker.describe('scarce')).toBe('Raridade: Escassa')
    expect(picker.describe('')).toBe('Raridade: Sem raridade')
    picker.picking.value = 'trade'
    expect(picker.describe('true')).toBe('Adicionar à lista de trocas')
    picker.picking.value = 'grade'
    expect(picker.describe('VF')).toBe('Grau: VF — Muito bem conservada (MBC)')
  })

  it('asks only from 20 items at once', () => {
    expect(BULK_CONFIRM_FROM).toBe(20)
    expect(bulkChangeQuestion('coin', 19, 'Tema: Desporto')).toBe('')
    expect(bulkChangeQuestion('coin', 455, 'Tema: Desporto')).toBe('Vai alterar 455 moedas de uma vez (Tema: Desporto). Pode anular logo a seguir, no aviso que aparece. Continuar?')
    setLocale('en')
    expect(bulkChangeQuestion('banknote', 20, 'Grade: VF')).toBe('This changes 20 banknotes at once (Grade: VF). You can undo it right after, from the notice that appears. Continue?')
  })
})
