<template>
  <div class="stats-section card">
    <h2 class="mb-5 text-md">{{ t('stats.heatMap.title') }}</h2>
    <p v-if="by === 'period'" class="-mt-3 mb-4 text-body text-text-secondary">{{ t('stats.heatMap.byPeriod') }}</p>
    <div v-if="heatMapEras.length && heatMapThemes.length" class="flex flex-col gap-3">
      <!-- As the euro grid: never taller than the screen leaves it, the rest a
           scroll away inside, the themes kept on top and the rows' names on the
           left. Each part has its own spacing (no gaps in the grid), so the cells
           going under those kept do not show between them. -->
      <div
        class="max-h-[calc(100dvh-14rem)] overflow-auto overscroll-contain rounded-sm border border-border-subtle bg-input md:max-h-[calc(100dvh-16rem)]"
        role="region"
        tabindex="0"
        :aria-label="t('stats.heatMap.aria')"
        data-testid="heat-map-scroller"
      >
        <div class="grid min-w-[300px] max-[480px]:min-w-0" :style="{ gridTemplateColumns: `${by === 'period' ? 'minmax(90px, 180px)' : 'minmax(60px, 80px)'} repeat(${heatMapThemes.length}, 1fr)` }">
          <div class="sticky top-0 left-0 z-30 bg-input" aria-hidden="true"></div>
          <div v-for="cat in heatMapThemes" :key="cat" class="sticky top-0 z-20 overflow-hidden text-ellipsis whitespace-nowrap bg-input px-[0.15rem] py-[0.4rem] text-center text-micro font-semibold text-text-secondary max-[480px]:px-[0.1rem] max-[480px]:text-2xs" data-testid="heat-map-theme">{{ themeLabel(cat) }}</div>
          <template v-for="era in heatMapEras" :key="era">
            <div class="sticky left-0 z-20 flex items-center overflow-hidden text-ellipsis whitespace-nowrap bg-input px-[0.5rem] text-micro font-semibold text-text-secondary max-[480px]:px-[0.3rem] max-[480px]:text-2xs" :class="by === 'period' ? 'max-w-[180px] max-[480px]:max-w-[90px]' : 'max-w-[80px] max-[480px]:max-w-[60px]'" :title="rowTitle(era)" data-testid="heat-map-row">{{ rowLabel(era) }}</div>
            <div v-for="cat in heatMapThemes" :key="`${era}-${cat}`" class="p-px">
              <div
                class="relative flex aspect-square min-h-[28px] cursor-pointer items-center justify-center rounded-sm border border-border-subtle transition hover:z-10 hover:scale-110 hover:shadow-[var(--shadow-gold-hover)] max-[480px]:min-h-[24px]"
                :style="{ backgroundColor: cellColor(heatMapData[`${era}|${cat}`] ?? 0) }"
                :title="t('stats.heatMap.cell', { era: rowTitle(era), theme: themeLabel(cat), count: heatMapData[`${era}|${cat}`] ?? 0 })"
                @click="navigateToFiltered(era, cat)"
              >
                <span v-if="(heatMapData[`${era}|${cat}`] ?? 0) > 0" class="text-micro font-bold text-text-primary max-[480px]:text-2xs">{{ heatMapData[`${era}|${cat}`] }}</span>
              </div>
            </div>
          </template>
        </div>
      </div>
      <div class="mt-3 flex items-center justify-center gap-2">
        <span class="text-label text-text-muted">0</span>
        <div class="h-[10px] w-[120px] rounded-full bg-[linear-gradient(to_right,color-mix(in_srgb,var(--color-gold)_10%,transparent),color-mix(in_srgb,var(--color-gold)_85%,transparent))]"></div>
        <span class="text-label text-text-muted">{{ heatMapMax }}</span>
      </div>
    </div>
    <p v-else class="py-4 text-body italic text-text-muted">{{ t('stats.heatMap.empty') }}</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useOpenBanknotes } from '@/composables/useOpenBanknotes'
import { useOpenGallery } from '@/composables/useOpenGallery'
import { getDistribution, type DistributionCell, type StatsKind } from '@/api/client'
import { t } from '@/i18n'
import { eraLabel, themeLabel } from '@/i18n/coinVocabulary'

const props = withDefaults(defineProps<{
  /** The rows: the eras, or each country's periods (when they take the era's place). */
  by?: 'era' | 'period'
  /** Every item's, or only the coins' or the banknotes' (whose cells open their own gallery). */
  kind?: StatsKind
}>(), { by: 'era', kind: '' })

const openGallery = useOpenGallery()
const openBanknotes = useOpenBanknotes()

// A period row is one of its country, keyed by both.
const SEPARATOR = '\u241F'
const rowKey = (cell: DistributionCell) => (props.by === 'period' ? `${cell.country ?? ''}${SEPARATOR}${cell.period ?? ''}` : cell.era)
const rowParts = (key: string) => {
  const [country = '', period = ''] = key.split(SEPARATOR)
  return { country, period }
}
const rowLabel = (key: string) => (props.by === 'period' ? rowParts(key).period : eraLabel(key))
const rowTitle = (key: string) => {
  if (props.by !== 'period') return eraLabel(key)
  const { country, period } = rowParts(key)
  return `${period} · ${country}`
}

const heatMapData = ref<Record<string, number>>({})
const heatMapEras = ref<string[]>([])
const heatMapThemes = ref<string[]>([])
const heatMapMax = ref(1)

async function fetchDistribution() {
  try {
    const res = await getDistribution(props.by, props.kind)
    const cells = res.data?.cells ?? []
    const eras = new Set<string>()
    const cats = new Set<string>()
    const map: Record<string, number> = {}
    let max = 1
    for (const cell of cells) {
      const row = rowKey(cell)
      eras.add(row)
      cats.add(cell.theme)
      map[`${row}|${cell.theme}`] = cell.count
      if (cell.count > max) max = cell.count
    }
    // The eras in order; the periods as they come, by country.
    heatMapEras.value = props.by === 'period' ? [...eras] : [...eras].sort()
    heatMapThemes.value = [...cats].sort()
    heatMapData.value = map
    heatMapMax.value = max
  } catch { /* ignore */ }
}

function cellColor(count: number): string {
  if (count === 0) return 'color-mix(in srgb, var(--accent-gold) 5%, transparent)'
  const intensity = Math.min(count / heatMapMax.value, 1)
  const percentage = Math.round((0.15 + intensity * 0.7) * 100)
  return `color-mix(in srgb, var(--accent-gold) ${percentage}%, transparent)`
}

// The coins of that era (or period) and theme, in the gallery.
function navigateToFiltered(row: string, theme: string) {
  if ((heatMapData.value[`${row}|${theme}`] ?? 0) === 0) return
  const filter = props.by === 'period' ? { ...rowParts(row), theme } : { era: row, theme }
  if (props.kind === 'banknote') openBanknotes(filter)
  else openGallery(filter)
}

// It loads when it appears (the pages show it once the stats say there is
// more than one era, or a period, and a theme); a page refreshes it through
// fetchDistribution.
onMounted(() => { void fetchDistribution() })

defineExpose({ fetchDistribution })
</script>
