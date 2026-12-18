import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import StatsJumpLinks from '../StatsJumpLinks.vue'
import { setLocale } from '@/i18n'

describe('StatsJumpLinks', () => {
  beforeEach(() => setLocale('pt-PT'))
  afterEach(() => setLocale('en'))

  it('names each part and says which was chosen', async () => {
    const wrapper = mount(StatsJumpLinks, { props: { parts: ['completion', 'decades', 'heatMap'] } })

    expect(wrapper.get('nav').attributes('aria-label')).toBe('Partes do separador')
    expect(wrapper.findAll('button').map((button) => button.text())).toEqual(['Conclusão', 'Décadas', 'Mapa de calor'])
    await wrapper.get('[data-testid="jump-decades"]').trigger('click')
    expect(wrapper.emitted('jump')).toEqual([['decades']])
  })

  it('stays out of the way for a short tab', () => {
    const wrapper = mount(StatsJumpLinks, { props: { parts: ['decades', 'rulers'] } })
    expect(wrapper.find('nav').exists()).toBe(false)
  })
})
