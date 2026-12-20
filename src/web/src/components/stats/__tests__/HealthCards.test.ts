import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'
import HealthDiagnosis from '../HealthDiagnosis.vue'
import { setLocale } from '@/i18n'
import type { CollectionHealthSummary } from '@/types'

const SUMMARY: CollectionHealthSummary = {
  score: 61,
  grade: 'D',
  eligibleCoinCount: 470,
  weights: { metadata: 45, imageCoverage: 30, valuationFreshness: 25, aiCoverage: 0 },
  dimensions: { metadata: 75, imageCoverage: 25, valuationFreshness: 72, aiCoverage: 0 },
}

beforeEach(() => setLocale('pt-PT'))

describe('HealthDiagnosis', () => {
  it('shows the score out of 100 with its grade, each part that counts, and a way to each', async () => {
    const wrapper = mount(HealthDiagnosis, { props: { summary: SUMMARY } })

    expect(wrapper.get('[data-testid="health-score"]').text()).toBe('61 / 100')
    expect(wrapper.get('[data-testid="health-gauge"]').text()).toContain('Nota D')
    // The AI analyses weigh nothing: not shown.
    expect(wrapper.findAll('li[data-testid^="health-part-"]').map((part) => part.findAll('span > span').map((cell) => cell.text()).filter(Boolean))).toEqual([
      ['Metadados', '75%'], ['Cobertura de imagens', '25%'], ['Atualidade das avaliações', '72%'],
    ])
    expect(wrapper.get('[data-testid="health-weights-hint"]').attributes('title')).toBe('A nota de 0 a 100 junta as partes, cada uma com o seu peso: Metadados 45%, Cobertura de imagens 30%, Atualidade das avaliações 25%.')

    // Each part to «Completar dados».
    expect(wrapper.findAll('[data-testid^="health-focus-"]').map((link) => link.text())).toEqual(['Corrigir metadados', 'Adicionar fotos', 'Atualizar valores'])
    await wrapper.get('[data-testid="health-focus-images"]').trigger('click')
    expect(wrapper.emitted('complete')).toEqual([['images']])
  })

  it("leaves the AI's analyses without a link, as «Completar dados» has no tab for them", () => {
    const wrapper = mount(HealthDiagnosis, { props: { summary: { ...SUMMARY, weights: { ...SUMMARY.weights, aiCoverage: 10 } } } })
    expect(wrapper.find('[data-testid="health-part-aiCoverage"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="health-focus-ai"]').exists()).toBe(false)
  })
})
