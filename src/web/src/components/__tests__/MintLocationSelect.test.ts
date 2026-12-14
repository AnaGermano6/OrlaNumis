import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import MintLocationSelect from '../MintLocationSelect.vue'
import type { MintLocation } from '@/types'

function location(id: number, displayName: string, region: string, aliases: string[] = [], userId: number | null = null): MintLocation {
  return { id, userId, displayName, region, aliases, lat: 1, lng: 1, createdAt: '', updatedAt: '' }
}

const LOCATIONS = [
  location(1, 'Imprensa Nacional - Casa da Moeda', 'Lisboa, Portugal', ['INCM']),
  location(2, 'Porto', 'Porto, Portugal'),
  location(3, 'Casa da Moeda da Áustria', 'Viena, Áustria', ['Austrian Mint', 'Münze Österreich']),
  location(4, 'Munique (D)', 'Munique, Alemanha'),
  location(5, 'Berlim (A)', 'Berlim, Alemanha'),
  location(6, 'Oficina do avô', '', [], 7),
  location(7, 'Sem região', ''),
]

const panel = () => document.querySelector<HTMLElement>('[data-testid="mint-select-panel"]')
const groups = () => [...document.querySelectorAll<HTMLElement>('[data-testid="mint-select-group"]')].map((group) => group.textContent?.trim())
const options = () => [...document.querySelectorAll<HTMLElement>('[data-testid="mint-select-option"]')]
const search = () => document.querySelector<HTMLInputElement>('[data-testid="mint-select-search"]')!

function render(modelValue = '') {
  return mount(MintLocationSelect, { props: { modelValue, locations: LOCATIONS, label: 'Casa da moeda' }, attachTo: document.body })
}

describe('MintLocationSelect', () => {
  afterEach(() => { document.body.innerHTML = '' })

  it('shows the chosen mint with its country\'s flag, or Unknown', () => {
    expect(render('3').get('button').text()).toBe('🇦🇹Casa da Moeda da Áustria')
    expect(render('').get('button').text()).toBe('Unknown')
  })

  it('lists Unknown, the user\'s own mints, then the others grouped by country, and Create new last', async () => {
    const wrapper = render('2')
    await wrapper.get('button').trigger('click')
    expect(panel()).not.toBeNull()
    expect(groups()).toEqual(['My Mints', '🇩🇪Alemanha', '🇦🇹Áustria', '🇵🇹Portugal', 'No country'])
    expect(options().map((option) => option.querySelector('span')?.textContent)).toEqual([
      'Unknown', 'Oficina do avô', 'Berlim (A)', 'Munique (D)', 'Casa da Moeda da Áustria',
      'Imprensa Nacional - Casa da Moeda', 'Porto', 'Sem região', '+ Create new mint…',
    ])
    // The city beside a name that does not say it.
    expect(options()[5]!.textContent).toContain('Lisboa')
    expect(options()[6]!.textContent).not.toContain('Porto Porto')
    expect(options().find((option) => option.getAttribute('aria-selected') === 'true')?.textContent).toContain('Porto')
    expect(document.activeElement).toBe(search())
    wrapper.unmount()
  })

  it('finds a mint by another name, its city or its country, accents aside', async () => {
    const wrapper = render()
    await wrapper.get('button').trigger('click')
    const shown = async (text: string) => {
      search().value = text
      search().dispatchEvent(new Event('input'))
      await wrapper.vm.$nextTick()
      return options().map((option) => option.querySelector('span')?.textContent).filter((label) => label !== '+ Create new mint…')
    }
    expect(await shown('austrian')).toEqual(['Casa da Moeda da Áustria'])
    expect(await shown('austria')).toEqual(['Casa da Moeda da Áustria'])
    expect(await shown('lisboa')).toEqual(['Imprensa Nacional - Casa da Moeda'])
    expect(await shown('alemanha')).toEqual(['Berlim (A)', 'Munique (D)'])
    expect(await shown('xyz')).toEqual([])
    expect(document.querySelector('[data-testid="mint-select-empty"]')).not.toBeNull()
    // Create new is always there.
    expect(options().at(-1)?.textContent).toContain('Create new mint')
    wrapper.unmount()
  })

  it('opens on a typed letter, picks the first match with Enter, and closes with Escape', async () => {
    const wrapper = render()
    const button = wrapper.get('button')
    await button.trigger('keydown', { key: 'm' })
    expect(search().value).toBe('m')
    search().value = 'munique'
    search().dispatchEvent(new Event('input'))
    await wrapper.vm.$nextTick()
    panel()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('update:modelValue')).toEqual([['4']])
    expect(panel()).toBeNull()

    await button.trigger('click')
    panel()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await wrapper.vm.$nextTick()
    expect(panel()).toBeNull()
    expect(wrapper.emitted('update:modelValue')).toHaveLength(1)
    wrapper.unmount()
  })

  it('asks for a new mint with the last option, even when it is the one chosen before', async () => {
    const wrapper = render()
    await wrapper.get('button').trigger('click')
    options().at(-1)!.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.emitted('update:modelValue')).toEqual([['__create__']])
  })
})
