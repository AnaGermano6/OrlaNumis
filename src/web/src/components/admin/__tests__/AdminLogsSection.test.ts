import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AdminLogsSection from '../AdminLogsSection.vue'

describe('AdminLogsSection', () => {
  it('keeps the desktop log controls on one row without wrapping button labels', () => {
    const wrapper = mount(AdminLogsSection, {
      props: {
        logs: [],
        loading: false,
        filter: '',
        autoRefresh: false,
      },
    })

    const toolbar = wrapper.get('section > div')
    expect(toolbar.classes()).toContain('sm:flex-nowrap')

    const filter = wrapper.get('select')
    expect(filter.classes()).toContain('sm:max-w-56')

    for (const button of wrapper.findAll('button')) {
      expect(button.classes()).toContain('shrink-0')
      expect(button.classes()).toContain('whitespace-nowrap')
    }
  })

  it('filters by a level and those above, and dates an entry of another day', () => {
    const today = new Date().toISOString().substring(0, 10)
    const wrapper = mount(AdminLogsSection, {
      props: {
        logs: [
          { timestamp: '2026-01-05T22:14:03Z', level: 'ERROR', message: '[numista] key refused' },
          { timestamp: `${today}T09:41:02Z`, level: 'WARNING', message: '[agent] slow answer' },
        ],
        loading: false,
        filter: '',
        autoRefresh: false,
      },
    })

    expect(wrapper.findAll('option').map((option) => option.text())).toEqual(['All Levels', 'DEBUG and above', 'INFO and above', 'WARN and above', 'ERROR'])
    const rows = wrapper.findAll('.font-mono > div')
    expect(rows[0]!.text()).toContain('05/01 22:14:03')
    expect(rows[1]!.text()).toMatch(/^09:41:02/)
    // The agent's Python names get the colours of the app's.
    expect(rows[1]!.classes()).toContain('log-warn')
    expect(wrapper.text()).toContain('Warnings and errors are kept when the app restarts')
  })
})
