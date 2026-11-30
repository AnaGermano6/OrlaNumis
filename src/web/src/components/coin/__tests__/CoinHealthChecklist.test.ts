import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import CoinHealthChecklist from '../CoinHealthChecklist.vue'
import { setLocale } from '@/i18n'

describe('CoinHealthChecklist', () => {
  afterEach(() => setLocale('en'))

  it('offers to set a missing value, by hand, and emits the way to fix it', async () => {
    setLocale('pt-PT')
    const wrapper = mount(CoinHealthChecklist, {
      props: {
        score: 62,
        grade: 'C',
        missingItems: [
          { key: 'valuation.missing', dimension: 'valuation', label: 'Set a current value', severity: 'high', actionHint: 'run_valuation' },
          { key: 'metadata.mint', dimension: 'metadata', label: 'Add the mint', severity: 'medium', actionHint: 'edit_metadata' },
        ],
      },
    })

    const buttons = wrapper.get('[data-testid="health-missing-items"]').findAll('button')
    expect(buttons.map((button) => button.text())).toEqual(['Definir valor', 'Editar'])
    await buttons[0]!.trigger('click')
    expect(wrapper.emitted('quickAction')).toEqual([['run_valuation']])
  })
})
