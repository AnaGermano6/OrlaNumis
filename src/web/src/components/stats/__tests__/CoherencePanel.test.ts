import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import CoherencePanel from '@/components/stats/CoherencePanel.vue'
import { setLocale } from '@/i18n'

const { getCoherenceChecks } = vi.hoisted(() => ({ getCoherenceChecks: vi.fn() }))
vi.mock('@/api/client', () => ({ getCoherenceChecks }))

const stubs = {
  AuthenticatedImage: { template: '<img class="stub-image" />' },
  RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
}

describe('CoherencePanel', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    getCoherenceChecks.mockReset()
  })
  afterEach(() => setLocale('en'))

  it('tells what does not agree in each item, with where to correct it', async () => {
    getCoherenceChecks.mockResolvedValue({ data: { checked: 472, items: [
      { coinId: 1487, kind: 'coin', name: '1 franco 1946 – França', country: 'França', year: 1946, denomination: '1 Franco', issues: [
        { code: 'typeYears', found: '1946', expected: '1941', numistaTypeId: 18129, typeTitle: '1 Franc (aluminium, heavy type)' },
      ] },
      { coinId: 9, kind: 'coin', name: '5 francos 1993 – Bélgica', country: 'Bélgica', year: 1992, denomination: '50 Francos', issues: [
        { code: 'boughtBeforeMade', found: '1990-05-01', expected: '1992' },
        { code: 'nameYear', found: '1992', expected: '1993' },
        { code: 'sameTypeValue', found: '50 Francos', expected: '5 Francos', otherCoinId: 10, otherName: '5 francos 1993' },
      ] },
    ] } })
    const wrapper = mount(CoherencePanel, { global: { stubs } })
    await flushPromises()
    const items = wrapper.findAll('[data-testid="coherence-item"]')
    expect(items).toHaveLength(2)
    expect(items[0]!.text()).toContain('1 franco 1946 – França')
    const issues = (item: number) => items[item]!.findAll('[data-testid="coherence-issue"]').map((issue) => issue.text())
    expect(issues(0)).toEqual(['O tipo do Numista «1 Franc (aluminium, heavy type)» é de 1941, mas o ano é 1946. Numista'])
    expect(items[0]!.get('a[href^="https://en.numista.com"]').attributes('href')).toBe('https://en.numista.com/catalogue/pieces18129.html')
    expect(issues(1)).toEqual([
      'Comprada a 01/05/1990, mais de um ano antes do seu ano (1992).',
      'O nome diz 1993, mas o ano é 1992.',
      'Tem o mesmo tipo do Numista que «5 francos 1993», mas outro valor facial: 50 Francos aqui, 5 Francos lá. Abrir',
    ])
    expect(items[1]!.find('a[href="/coin/10"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="coherence-fix-9"]').attributes('href')).toBe('/edit/9')
    expect((wrapper.vm as unknown as { loading: boolean }).loading).toBe(false)
  })

  it('says when all agree, and offers to try again when it cannot check', async () => {
    getCoherenceChecks.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ data: { checked: 472, items: [] } })
    const wrapper = mount(CoherencePanel, { global: { stubs } })
    await flushPromises()
    expect(wrapper.get('[data-testid="coherence-failed"]').text()).toContain('Não foi possível verificar a coleção.')
    await wrapper.get('[data-testid="coherence-failed"] button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="coherence-empty"]').text()).toContain('Nas 472 moedas e notas da coleção, nada se contradiz.')
  })
})
