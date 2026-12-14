import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AdminCoinPropertiesSection from '../AdminCoinPropertiesSection.vue'

const mocks = vi.hoisted(() => ({
  getMintLocations: vi.fn(),
  adminCreateMintLocation: vi.fn(),
  adminUpdateMintLocation: vi.fn(),
  adminDeleteMintLocation: vi.fn(),
  getCoinPropertyUsage: vi.fn(),
  moveCoinProperty: vi.fn(),
}))

vi.mock('@/api/client', () => mocks)

describe('AdminCoinPropertiesSection - Portuguese names', () => {
  beforeEach(() => {
    Object.values(mocks).forEach(mock => mock.mockReset())
    mocks.getMintLocations.mockResolvedValue({ data: [] })
    mocks.getCoinPropertyUsage.mockResolvedValue({ data: { categories: [], themes: [], eras: [] } })
  })

  it('edits per-option Portuguese names as Value=Name lines for configured options only', async () => {
    const wrapper = mount(AdminCoinPropertiesSection, {
      props: {
        themeOptions: 'Sport\nRivers',
        eraOptions: 'ancient',
        themeLabelsPt: 'Rivers=Rios\nRemoved=Removido',
        eraLabelsPt: '',
        eraDisplay: 'period',
        saving: false,
        msg: '',
        error: false,
      },
    })
    await flushPromises()

    const sport = wrapper.get('input[aria-label="Portuguese name for Sport"]')
    const rivers = wrapper.get('input[aria-label="Portuguese name for Rivers"]')
    // The default theme's own name is the suggestion.
    expect(sport.attributes('placeholder')).toBe('Desporto')
    expect((rivers.element as HTMLInputElement).value).toBe('Rios')
    expect(wrapper.get('input[aria-label="Portuguese name for ancient"]').attributes('placeholder')).toBe('antiga')

    await sport.setValue('Desportos')

    const updates = wrapper.emitted('update:themeLabelsPt') ?? []
    expect(updates.at(-1)).toEqual(['Sport=Desportos\nRivers=Rios'])
  })
})

describe('AdminCoinPropertiesSection - coins of an option taken out', () => {
  beforeEach(() => {
    Object.values(mocks).forEach(mock => mock.mockReset())
    mocks.getMintLocations.mockResolvedValue({ data: [] })
    mocks.getCoinPropertyUsage.mockResolvedValue({
      data: {
        categories: [{ value: 'Modern', count: 476 }],
        themes: [{ value: '', count: 470 }, { value: 'Sport', count: 3 }, { value: 'Rivers', count: 3 }],
        eras: [{ value: 'modern', count: 472 }, { value: '', count: 1 }],
      },
    })
    mocks.moveCoinProperty.mockResolvedValue({ data: { moved: 3 } })
  })

  const props = {
    themeOptions: 'Sport\nRivers',
    eraOptions: 'ancient\nmedieval\nmodern',
    themeLabelsPt: '',
    eraLabelsPt: '',
    eraDisplay: 'period' as const,
    saving: false,
    msg: '',
    error: false,
  }

  it('shows how many coins each option has', async () => {
    const wrapper = mount(AdminCoinPropertiesSection, { props })
    await flushPromises()

    const chips = wrapper.get('[aria-label="Theme preview"]').findAll('span').map((chip) => chip.text())
    expect(chips).toEqual(['No theme · 470', 'Sport · 3', 'Rivers · 3'])
    // The category is no longer offered.
    expect(wrapper.text()).not.toContain('Category')
    const eras = wrapper.get('[aria-label="Era option preview"]').findAll('span').map((chip) => chip.text())
    expect(eras).toEqual(['Unspecified · 1', 'ancient', 'medieval', 'modern · 472'])
    expect(wrapper.find('[data-testid="coin-option-moves"]').exists()).toBe(false)
  })

  it('moves the coins of a renamed option to its new name once the list is saved', async () => {
    const wrapper = mount(AdminCoinPropertiesSection, { props })
    await flushPromises()

    await wrapper.get('#theme-options').setValue('Sport\nRiver landscapes')
    const move = wrapper.get('[data-testid="theme-move-Rivers"]')
    expect(wrapper.get('[data-testid="coin-option-moves"]').text()).toContain('“Rivers” is no longer in the list, but 3 coins have it.')
    // One out and one in: read as a rename; or no theme at all.
    expect((move.element as HTMLSelectElement).value).toBe('to:River landscapes')
    expect(move.findAll('option').map((option) => option.text())).toContain('Move them to No theme')

    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('save')).toHaveLength(1)
    expect(mocks.moveCoinProperty).not.toHaveBeenCalled()

    // The parent saves the list; then the coins move.
    await wrapper.setProps({ saving: true })
    await wrapper.setProps({ saving: false })
    await flushPromises()
    expect(mocks.moveCoinProperty).toHaveBeenCalledWith({ property: 'theme', from: 'Rivers', to: 'River landscapes' })
    expect(wrapper.get('[data-testid="coin-properties-moved"]').text()).toBe('3 coins moved.')
    expect(mocks.getCoinPropertyUsage).toHaveBeenCalledTimes(2)
  })

  it('leaves the coins alone when asked, and moves nothing if the list was not saved', async () => {
    const wrapper = mount(AdminCoinPropertiesSection, { props })
    await flushPromises()

    await wrapper.get('#era-options').setValue('ancient\nmedieval')
    const move = wrapper.get('[data-testid="era-move-modern"]')
    expect((move.element as HTMLSelectElement).value).toBe('keep')
    expect(move.findAll('option').map((option) => option.text())).toEqual(['Leave them as they are', 'Move them to ancient', 'Move them to medieval', 'Move them to Unspecified'])

    await move.setValue('to:')
    await wrapper.get('form').trigger('submit')
    await wrapper.setProps({ saving: true })
    await wrapper.setProps({ saving: false, error: true })
    await flushPromises()
    expect(mocks.moveCoinProperty).not.toHaveBeenCalled()

    await wrapper.setProps({ error: false })
    await wrapper.get('form').trigger('submit')
    await wrapper.setProps({ saving: true })
    await wrapper.setProps({ saving: false })
    await flushPromises()
    expect(mocks.moveCoinProperty).toHaveBeenCalledWith({ property: 'era', from: 'modern', to: '' })
  })

  it('chooses how the era is shown, the period by default', async () => {
    const wrapper = mount(AdminCoinPropertiesSection, {
      props: {
        themeOptions: '',
        eraOptions: '',
        themeLabelsPt: '',
        eraLabelsPt: '',
        eraDisplay: 'period',
        saving: false,
        msg: '',
        error: false,
      },
    })
    await flushPromises()

    const fieldset = wrapper.get('[data-testid="era-display"]')
    expect(fieldset.text()).toContain('How to show the era')
    expect(fieldset.text()).toContain('Period in place of the era')
    expect((wrapper.get('[data-testid="era-display-period"]').element as HTMLInputElement).checked).toBe(true)

    await wrapper.get('[data-testid="era-display-hidden"]').setValue(true)

    expect(wrapper.emitted('update:eraDisplay')?.at(-1)).toEqual(['hidden'])
  })
})
