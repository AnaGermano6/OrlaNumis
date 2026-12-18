import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import en from '@/i18n/locales/en'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const srcRoot = path.resolve(__dirname, '..', '..')

describe('MintMap navigation entry points', () => {
  it('moves mint map and timeline under Stats with legacy redirects', () => {
    const routerSource = fs.readFileSync(path.resolve(srcRoot, 'router/index.ts'), 'utf8')

    expect(routerSource).toContain("path: '/stats/mint-map'")
    expect(routerSource).toContain("name: 'stats-mint-map'")
    expect(routerSource).toContain("path: '/stats/timeline'")
    expect(routerSource).toContain("name: 'stats-timeline'")
    expect(routerSource).toContain("path: '/stats/health'")
    expect(routerSource).toContain("name: 'stats-health'")
    // The value details page was removed.
    expect(routerSource).not.toContain("path: '/stats/value-trends'")
    // The old statistics page opens the statistics.
    expect(routerSource).toContain("{ path: '/stats/distribution', redirect: '/stats' }")
    expect(routerSource).not.toContain('/stats/composition')
    expect(routerSource).not.toContain('CollectionDistributionPage')
    expect(routerSource).toContain("path: '/mint-map'")
    expect(routerSource).toContain("redirect: '/stats/mint-map'")
    expect(routerSource).toContain("path: '/timeline'")
    expect(routerSource).toContain("redirect: '/stats/timeline'")
  })

  it('keeps stats subviews nested under the Stats menu section', () => {
    const appSource = fs.readFileSync(path.resolve(srcRoot, 'composables', 'useNavMenu.ts'), 'utf8')

    expect(appSource).toContain("id: 'stats'")
    expect(appSource).toContain("labelKey: 'nav.stats'")
    expect(appSource).toContain("labelKey: 'nav.timeline', to: '/stats/timeline'")
    expect(appSource).toContain("labelKey: 'nav.map', to: '/stats/mint-map'")
    expect(appSource).toContain("labelKey: 'nav.health', to: '/stats/health'")
    expect(appSource).not.toContain("to: '/stats/value-trends'")
    expect([en.nav.stats, en.nav.timeline, en.nav.map, en.nav.health])
      .toEqual(['Stats', 'Timeline', 'Map', 'Health'])
    expect(appSource).not.toContain("id: 'timeline'")
    expect(appSource).not.toContain("labelKey: 'nav.collectionDistribution'")
    expect(appSource).not.toContain('#collection-health')
    expect(appSource).not.toContain('#value-over-time')
  })

  it('keeps the map controls under the top bar, its menu lists and the overlays (fixes #294)', () => {
    // Leaflet's map controls sit at z-index 1000 at most. The map keeps its
    // layers to itself (a stacking context of its own), so the top bar and the
    // lists its menu opens stay above it; the overlays clear them anyway.
    const mapSource = fs.readFileSync(path.resolve(srcRoot, 'components', 'map', 'CountryCoinsMap.vue'), 'utf8')
    const css = fs.readFileSync(path.resolve(srcRoot, 'assets', 'styles', 'main.css'), 'utf8')

    expect(mapSource).toMatch(/class="country-coins-map isolate /)
    const overlayZ = Number(css.match(/--z-overlay:\s*(\d+);/)?.[1])
    expect(overlayZ).toBeGreaterThan(1000)
  })
})
