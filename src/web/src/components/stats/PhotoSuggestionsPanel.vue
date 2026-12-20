<template>
  <div class="flex flex-col gap-4">
    <p class="m-0 text-body text-text-secondary">{{ t(kind === 'none' ? 'stats.photoSuggestions.noneIntro' : 'stats.photoSuggestions.oneSideIntro') }}</p>

    <div v-if="loading" class="flex justify-center py-8">
      <div class="spinner"></div>
    </div>

    <div v-else-if="failed" class="flex flex-wrap rounded-md border border-border-subtle p-4 items-center justify-between gap-3" role="alert" data-testid="photo-suggestions-failed">
      <span class="text-body text-text-secondary">{{ t('stats.photoSuggestions.loadFailed') }}</span>
      <button type="button" class="btn btn-secondary" @click="load">{{ t('common.retry') }}</button>
    </div>

    <BaseEmptyState v-else-if="!rows.length" :title="t('stats.photoSuggestions.emptyTitle')" :message="t('stats.photoSuggestions.emptyBody')" data-testid="photo-suggestions-empty" />

    <template v-else>
      <!-- Numista's photos are its members': each keeps its author and licence in the coin's notes. -->
      <label class="flex cursor-pointer items-start gap-2 text-body text-text-secondary">
        <input v-model="withNumista" type="checkbox" class="mt-0.5 h-4 w-4 shrink-0 cursor-pointer accent-[var(--accent-gold)]" :disabled="refused" data-testid="photo-suggestions-numista" />
        <span>{{ t('stats.photoSuggestions.withNumista') }}</span>
      </label>
      <p v-if="refused" class="m-0 text-chip text-status-warning-fg" role="status" data-testid="photo-suggestions-refused">{{ t('stats.photoSuggestions.refused') }}</p>
      <!-- Seen first, each photo found is added only if it is kept ticked. -->
      <label class="flex cursor-pointer items-start gap-2 text-body text-text-secondary">
        <input v-model="review" type="checkbox" class="mt-0.5 h-4 w-4 shrink-0 cursor-pointer accent-[var(--accent-gold)]" :disabled="working" data-testid="photo-suggestions-review" />
        <span>{{ t('stats.photoSuggestions.review') }}</span>
      </label>
      <!-- Commons' photos are anyone's: never added unseen, each one's side chosen by hand. -->
      <label class="flex items-start gap-2 text-body text-text-secondary" :class="review ? 'cursor-pointer' : 'opacity-60'">
        <input v-model="withCommons" type="checkbox" class="mt-0.5 h-4 w-4 shrink-0 cursor-pointer accent-[var(--accent-gold)]" :disabled="working || !review" data-testid="photo-suggestions-commons" />
        <span>{{ t('stats.photoSuggestions.withCommons') }}</span>
      </label>

      <div class="flex flex-wrap items-center justify-between gap-3">
        <CountrySelect
          v-if="countryOptions.length > 2"
          v-model="country"
          class="w-full max-w-xs"
          :options="countryOptions"
          :label="t('stats.gradeBulk.country')"
          data-testid="photo-suggestions-country"
        />
        <div class="ms-auto flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary btn-sm" data-testid="photo-check-all" @click="tick(true)">{{ t('stats.themeSuggestions.checkAll') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" data-testid="photo-uncheck-all" @click="tick(false)">{{ t('stats.themeSuggestions.uncheckAll') }}</button>
        </div>
      </div>

      <ul class="m-0 flex list-none flex-col gap-1 p-0">
        <li v-for="row in shown.slice(0, visible)" :key="row.coinId" class="rounded-sm px-2 py-2 transition-colors hover:bg-card-hover" data-testid="photo-suggestion">
          <div class="flex items-center gap-3">
            <input :id="`photo-suggestion-${row.coinId}`" v-model="row.checked" type="checkbox" class="h-4 w-4 shrink-0 cursor-pointer accent-[var(--accent-gold)]" :disabled="working" />
            <span class="flex h-11 w-11 shrink-0 items-center justify-center overflow-hidden rounded-full border border-border-subtle bg-input">
              <AuthenticatedImage v-if="row.imagePath" :media-path="row.imagePath" :alt="row.name" class="h-full w-full object-cover" loading="lazy">
                <template #fallback><Coins :size="20" :stroke-width="1" class="text-text-primary/30" /></template>
              </AuthenticatedImage>
              <Coins v-else :size="20" :stroke-width="1" class="text-text-primary/30" aria-hidden="true" />
            </span>
            <label :for="`photo-suggestion-${row.coinId}`" class="min-w-0 flex-1 cursor-pointer">
              <span class="block truncate text-base text-text-primary" :title="row.name">{{ row.name }}</span>
              <span class="flex min-w-0 flex-wrap items-center gap-x-1.5 text-chip text-text-muted">
                <CountryFlag v-if="row.country" :country="row.country" class="shrink-0" />
                <span v-if="row.country">{{ row.country }}</span>
                <span v-if="row.year != null">· {{ formatNumistaYear(row.year) }}</span>
                <span v-if="row.denomination">· {{ row.denomination }}</span>
                <span v-if="row.sides[0]">· {{ t('stats.photoSuggestions.has', { side: sideName(row.sides[0]) }) }}</span>
              </span>
            </label>
            <span class="flex shrink-0 items-center gap-2 text-chip text-text-muted" data-testid="photo-suggestion-status">
              <span v-if="row.state === 'working'" class="spinner !h-4 !w-4" :aria-label="t('stats.photoSuggestions.searching')"></span>
              <template v-else-if="row.state === 'none'">{{ t('stats.photoSuggestions.notFound') }}</template>
              <template v-else-if="row.state === 'failed'">{{ t('stats.photoSuggestions.rowFailed') }}</template>
              <template v-else-if="row.state === 'manual'">{{ t('stats.photoSuggestions.manualSaved') }}</template>
              <!-- By hand: the photo search of the item's page (official sources, Numista, Wikimedia Commons, one's own). -->
              <button v-if="row.state !== 'working'" type="button" class="text-gold underline-offset-2 hover:underline disabled:opacity-50" :disabled="working" :data-testid="`photo-choose-${row.coinId}`" @click="picking = row">
                {{ t('stats.photoSuggestions.choose') }}
              </button>
            </span>
          </div>
          <!-- Found, to check before they are added: each one ticked is added. -->
          <ul v-if="row.candidates.length" class="m-0 mt-2 grid list-none grid-cols-2 gap-3 p-0 ps-7 sm:grid-cols-[repeat(auto-fill,minmax(9rem,10rem))]" data-testid="photo-suggestion-candidates">
            <li v-for="candidate in row.candidates" :key="candidate.imageUrl">
              <!-- A Commons photo: its side is chosen, or it is left out (as it comes). -->
              <div v-if="candidate.source === 'commons'" class="flex h-full flex-col gap-1.5 rounded-sm border p-1.5" :class="candidate.chosen ? 'border-gold bg-gold-glow' : 'border-border-subtle'" data-testid="photo-candidate-commons">
                <CatalogPhoto
                  v-if="!candidate.unavailable"
                  :url="candidate.thumbnail || candidate.imageUrl"
                  :via="loadVia(candidate)"
                  :alt="candidate.title || t('stats.photoSuggestions.fromCommons')"
                  :credit="candidate.credit"
                  fluid
                  @unavailable="candidate.unavailable = true"
                />
                <span v-else class="flex aspect-square w-full items-center justify-center rounded-sm border border-border-subtle p-2 text-center text-chip text-text-muted">{{ t('stats.photoSuggestions.noPreview') }}</span>
                <span class="truncate text-chip text-text-muted" :title="candidate.title">{{ candidate.title }}</span>
                <select
                  class="form-select !py-1 text-chip"
                  :value="candidate.chosen ? candidate.side : ''"
                  :aria-label="`${t('stats.photoSuggestions.commonsSide')}: ${candidate.title ?? ''}`"
                  :disabled="working"
                  data-testid="photo-candidate-side"
                  @change="chooseSide(row, candidate, ($event.target as HTMLSelectElement).value)"
                >
                  <option value="">{{ t('stats.photoSuggestions.leaveOut') }}</option>
                  <option v-for="side in openSides(row)" :key="side" :value="side">{{ sideName(side) }}</option>
                </select>
              </div>
              <label v-else class="flex h-full cursor-pointer flex-col gap-1.5 rounded-sm border p-1.5" :class="candidate.chosen ? 'border-gold bg-gold-glow' : 'border-border-subtle'">
                <CatalogPhoto
                  v-if="!candidate.unavailable"
                  :url="candidate.thumbnail || candidate.imageUrl"
                  :via="loadVia(candidate)"
                  :alt="sideName(candidate.side)"
                  :credit="candidate.credit"
                  fluid
                  @unavailable="candidate.unavailable = true"
                />
                <span v-else class="flex aspect-square w-full items-center justify-center rounded-sm border border-border-subtle p-2 text-center text-chip text-text-muted">{{ t('stats.photoSuggestions.noPreview') }}</span>
                <span class="flex items-center gap-1.5 text-chip text-text-primary">
                  <input
                    :checked="candidate.chosen"
                    type="checkbox"
                    class="h-4 w-4 shrink-0 cursor-pointer accent-[var(--accent-gold)]"
                    :disabled="working"
                    data-testid="photo-candidate-chosen"
                    @change="choose(row, candidate, ($event.target as HTMLInputElement).checked)"
                  />
                  {{ sideName(candidate.side) }} · {{ sourceName(candidate.source) }}
                </span>
              </label>
            </li>
          </ul>
          <!-- What was added, to check: a wrong photo can be taken away at once. -->
          <ul v-if="row.added.length" class="m-0 mt-2 flex list-none flex-wrap gap-3 p-0 ps-7" data-testid="photo-suggestion-added">
            <li v-for="added in row.added" :key="added.image.id" class="flex items-center gap-2 rounded-sm border border-border-subtle p-1.5 pe-2">
              <AuthenticatedImage :media-path="added.image.filePath" :alt="sideName(added.image.imageType)" class="h-16 w-16 rounded-sm object-contain" />
              <span class="flex flex-col gap-1 text-chip">
                <span class="text-text-primary">{{ sideName(added.image.imageType) }}</span>
                <span class="text-text-muted">{{ sourceName(added.source) }}</span>
                <button type="button" class="self-start text-status-error-fg underline-offset-2 hover:underline" :data-testid="`photo-remove-${added.image.id}`" @click="remove(row, added.image)">
                  {{ t('stats.photoSuggestions.remove') }}
                </button>
              </span>
            </li>
            <li class="self-center">
              <RouterLink :to="`/coin/${row.coinId}`" class="text-chip text-gold underline-offset-2 hover:underline">{{ t('stats.photoSuggestions.open') }}</RouterLink>
            </li>
          </ul>
        </li>
      </ul>

      <button v-if="shown.length > visible" type="button" class="btn btn-secondary self-center" data-testid="photo-suggestions-more" @click="visible += PAGE">
        {{ t('common.loadMore') }} ({{ shown.length - visible }})
      </button>

      <!-- The ticked ones, one at a time, then the photos found and kept; clear of the add button in the corner. -->
      <div class="sticky bottom-4 z-10 me-[4.5rem] flex flex-wrap items-center justify-between gap-3 rounded-md border border-border-subtle bg-card p-3 shadow-[0_8px_30px_var(--overlay-40)] 2xl:me-0" data-testid="photo-suggestions-apply-bar">
        <span class="text-body text-text-secondary">
          <template v-if="working">{{ t('stats.photoSuggestions.progress', { done, count: total }) }}</template>
          <template v-else-if="reviewing">{{ t('stats.photoSuggestions.chosen', { count: chosen }) }}</template>
          <template v-else>{{ t('stats.themeSuggestions.selected', { count: ticked.length }) }}</template>
        </span>
        <button v-if="working" type="button" class="btn btn-secondary" data-testid="photo-suggestions-stop" @click="stop = true">{{ t('stats.valueSuggestions.stop') }}</button>
        <div v-else-if="reviewing" class="flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary" data-testid="photo-suggestions-discard" @click="discard">{{ t('stats.photoSuggestions.discard') }}</button>
          <BaseButton variant="primary" :disabled="!chosen" data-testid="photo-suggestions-add" @click="addChosen">
            {{ t('stats.photoSuggestions.add', { count: chosen }) }}
          </BaseButton>
        </div>
        <BaseButton v-else variant="primary" :disabled="!ticked.length" data-testid="photo-suggestions-apply" @click="run">
          {{ t('stats.photoSuggestions.apply', { count: ticked.length }) }}
        </BaseButton>
      </div>
    </template>

    <RealPhotosModal
      v-if="picking"
      :coin-id="picking.coinId"
      :coin-name="picking.name"
      :numista-type-id="picking.numistaTypeId ?? null"
      :details="pickingDetails"
      :has-primary-image="picking.sides.length > 0 || picking.added.length > 0"
      :kind="picking.kind"
      @close="picking = null"
      @saved="manuallySaved"
    />
  </div>
</template>

<script setup lang="ts">
// The collection's coins and banknotes with no photo (kind none) or one only
// (oneSide). For the ticked ones, one at a time, the server finds the
// official photos of the sides they lack (the ECB's, a mint's), then, if
// wanted, the Numista catalogue's photos of their type, and, when they are
// seen first, Wikimedia Commons photos of their country, face value and
// year, which come unchosen, each one's side to be picked. Seen first
// (unless unticked), the ones kept are added, credited in their notes; what
// was added shows under each coin, to be taken away if wrong. Each can also
// be given photos by hand, from the photo search of its page.
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { Coins } from 'lucide-vue-next'
import {
  completeCoinPhotos,
  deleteImage,
  getPhotoSuggestions,
  importCoinImage,
  previewCoinPhotos,
  type CompletePhotoCandidate,
  type PhotoSuggestion,
} from '@/api/client'
import AuthenticatedImage from '@/components/AuthenticatedImage.vue'
import CatalogPhoto from '@/components/catalog/CatalogPhoto.vue'
import CountryFlag from '@/components/CountryFlag.vue'
import CountrySelect from '@/components/CountrySelect.vue'
import RealPhotosModal from '@/components/photos/RealPhotosModal.vue'
import { BaseButton, BaseEmptyState } from '@/components/ui'
import { useToast } from '@/composables/useToast'
import { intlLocale, t } from '@/i18n'
import type { Coin, CoinImage } from '@/types'
import { coinPhotoDetails, photoLoadVia } from '@/utils/coinPhotos'
import { countryEnglishName } from '@/utils/countryFlags'
import { formatNumistaYear } from '@/utils/numistaCatalog'

const props = defineProps<{ kind: 'none' | 'oneSide' }>()
// Saúde counts again what is missing once photos are added or taken away.
const emit = defineEmits<{ changed: [] }>()

type Side = 'obverse' | 'reverse'
type Source = CompletePhotoCandidate['source']

interface Candidate extends CompletePhotoCandidate {
  // Kept to be added; a Commons photo only once its side is chosen.
  chosen: boolean
  // The browser could not show it (Numista's photos may be refused it).
  unavailable: boolean
}

interface Row extends PhotoSuggestion {
  checked: boolean
  state: 'idle' | 'working' | 'done' | 'none' | 'failed' | 'review' | 'manual'
  added: { image: CoinImage; source: Source }[]
  // Found and not added yet: to check first.
  candidates: Candidate[]
}

/** How many coins are shown at first, and at each «Load more». */
const PAGE = 60
// The value of the coins with no country among the country menu's.
const NO_COUNTRY = '\u0000'

const { showToast } = useToast()
const rows = ref<Row[]>([])
const loading = ref(true)
const failed = ref(false)
const withNumista = ref(true)
// Commons' photos are looked for too (only when seen first).
const withCommons = ref(false)
// The photos found are shown before they are added.
const review = ref(true)
// The item given photos by hand.
const picking = ref<Row | null>(null)
// Numista did not give its photos: none is asked for again.
const refused = ref(false)
const working = ref(false)
const stop = ref(false)
const done = ref(0)
const total = ref(0)
const country = ref('')
const visible = ref(PAGE)

watch(country, () => { visible.value = PAGE })

const countryOptions = computed(() => {
  const counts = new Map<string, number>()
  for (const row of rows.value) counts.set(row.country ?? '', (counts.get(row.country ?? '') ?? 0) + 1)
  const countries = [...counts.entries()]
    .sort(([a], [b]) => a.localeCompare(b, intlLocale()))
    .map(([value, count]) => ({ value: value || NO_COUNTRY, label: `${value || t('stats.gradeBulk.noCountry')} (${count})`, country: value || undefined }))
  return [{ value: '', label: t('stats.gradeBulk.allCountries', { count: rows.value.length }) }, ...countries]
})

const shown = computed(() => rows.value.filter((row) => !country.value || (row.country || NO_COUNTRY) === country.value))
// Every ticked coin, shown or not.
const ticked = computed(() => rows.value.filter((row) => row.checked))
// Photos found, waiting to be added or left out.
const reviewing = computed(() => rows.value.some((row) => row.candidates.length > 0))
const chosen = computed(() => rows.value.reduce((count, row) => count + row.candidates.filter((candidate) => candidate.chosen).length, 0))

const pickingDetails = computed(() => {
  const row = picking.value
  return row ? coinPhotoDetails({ name: row.name, country: row.country ?? '', year: row.year ?? null, denomination: row.denomination ?? '' } as Pick<Coin, 'name' | 'country' | 'year' | 'denomination'>) : {}
})

function loadVia(candidate: Candidate): 'direct' | 'proxy' {
  return photoLoadVia({ source: candidate.origin })
}

function sideName(side: string): string {
  return side === 'reverse' ? t('stats.photoSuggestions.reverse') : t('stats.photoSuggestions.obverse')
}

function sourceName(source: Source): string {
  if (source === 'numista') return t('stats.photoSuggestions.fromNumista')
  if (source === 'commons') return t('stats.photoSuggestions.fromCommons')
  return t('stats.photoSuggestions.fromOfficial')
}

// The sides an item has no photo of: those a Commons photo can be added as.
function openSides(row: Row): Side[] {
  return (['obverse', 'reverse'] as const).filter((side) => !row.sides.includes(side) && !row.added.some((added) => added.image.imageType === side))
}

// One photo per side: choosing one leaves out the others of that side.
function leaveOutOthers(row: Row, candidate: Candidate) {
  for (const other of row.candidates) {
    if (other !== candidate && other.chosen && other.side === candidate.side) other.chosen = false
  }
}

function choose(row: Row, candidate: Candidate, chosen: boolean) {
  candidate.chosen = chosen
  if (chosen) leaveOutOthers(row, candidate)
}

// A Commons photo added as a side, or left out ('').
function chooseSide(row: Row, candidate: Candidate, side: string) {
  if (side !== 'obverse' && side !== 'reverse') {
    candidate.chosen = false
    return
  }
  candidate.side = side
  candidate.chosen = true
  leaveOutOthers(row, candidate)
}

function tick(checked: boolean) {
  for (const row of shown.value) row.checked = checked
}

async function load() {
  loading.value = true
  failed.value = false
  try {
    const { data } = await getPhotoSuggestions(props.kind)
    rows.value = (data.items ?? []).map((item) => ({ ...item, checked: false, state: 'idle', added: [], candidates: [] }))
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function run() {
  if (review.value) return findPhotos()
  const list = ticked.value
  working.value = true
  stop.value = false
  done.value = 0
  total.value = list.length
  let withPhotos = 0
  for (const row of list) {
    if (stop.value) break
    row.state = 'working'
    try {
      const { data } = await completeCoinPhotos(row.coinId, withNumista.value && !refused.value && row.numista)
      row.added.push(...data.images.map((image, index) => ({ image, source: data.sources[index] ?? 'official' })))
      if (data.refused) refused.value = true
      row.state = data.images.length ? 'done' : 'none'
      if (data.images.length) withPhotos++
      row.checked = false
    } catch {
      row.state = 'failed'
    }
    done.value++
  }
  working.value = false
  showToast(t('stats.photoSuggestions.finished', { count: withPhotos }), withPhotos ? 'success' : 'info')
  if (withPhotos) emit('changed')
}

// The photos each ticked item would get, one at a time, shown to be checked;
// nothing is added yet.
async function findPhotos() {
  const list = ticked.value
  working.value = true
  stop.value = false
  done.value = 0
  total.value = list.length
  for (const row of list) {
    if (stop.value) break
    row.state = 'working'
    try {
      const numista = withNumista.value && !refused.value && row.numista
      const { data } = withCommons.value
        ? await previewCoinPhotos(row.coinId, numista, { country: countryEnglishName(row.country) })
        : await previewCoinPhotos(row.coinId, numista)
      row.candidates = (data.candidates ?? []).map((candidate) => ({ ...candidate, chosen: candidate.source !== 'commons', unavailable: false }))
      row.state = row.candidates.length ? 'review' : 'none'
      row.checked = false
    } catch {
      row.state = 'failed'
    }
    done.value++
  }
  working.value = false
  if (!reviewing.value) showToast(t('stats.photoSuggestions.noneFound'), 'info')
}

// Numista refused the server its photo (bot protection).
function refusedByNumista(error: unknown): boolean {
  const response = (error as { response?: { status?: number; data?: { code?: string } } }).response
  return response?.status === 502 && response.data?.code === 'source_refused'
}

// The photos kept ticked, added one by one with their credit; the others are left out.
async function addChosen() {
  const list = rows.value.filter((row) => row.candidates.some((candidate) => candidate.chosen))
  working.value = true
  stop.value = false
  done.value = 0
  total.value = list.length
  let added = 0
  let failedPhotos = 0
  for (const row of list) {
    if (stop.value) break
    row.state = 'working'
    // The first photo of an item with none leads.
    let hasPrimary = row.sides.length > 0 || row.added.length > 0
    for (const candidate of row.candidates.filter((item) => item.chosen)) {
      if ((candidate.source === 'numista' && refused.value) || !candidate.side) continue
      try {
        const { data: image } = await importCoinImage(row.coinId, { url: candidate.imageUrl, imageType: candidate.side, isPrimary: !hasPrimary, credit: candidate.credit })
        hasPrimary = true
        row.added.push({ image, source: candidate.source })
        added++
      } catch (error) {
        if (candidate.source === 'numista' && refusedByNumista(error)) refused.value = true
        else failedPhotos++
      }
    }
    row.candidates = []
    row.state = row.added.length ? 'done' : 'none'
    done.value++
  }
  working.value = false
  if (failedPhotos) showToast(t('stats.photoSuggestions.addFailed', { count: failedPhotos }), 'error')
  if (added) {
    showToast(t('stats.photoSuggestions.added', { count: added }), 'success')
    emit('changed')
  }
}

// The photos found are left out.
function discard() {
  for (const row of rows.value) {
    if (!row.candidates.length) continue
    row.candidates = []
    row.state = row.added.length ? 'done' : 'idle'
  }
}

// Photos chosen by hand were saved: the item has them now.
function manuallySaved() {
  const row = picking.value
  if (!row) return
  row.state = 'manual'
  row.checked = false
  row.candidates = []
  emit('changed')
}

// A photo just added that is not the coin's: taken away again.
async function remove(row: Row, image: CoinImage) {
  try {
    await deleteImage(row.coinId, image.id)
    row.added = row.added.filter((added) => added.image.id !== image.id)
    if (!row.added.length) row.state = 'idle'
    emit('changed')
  } catch {
    showToast(t('stats.photoSuggestions.removeFailed'), 'error')
  }
}

onMounted(load)

// loading: Saúde waits for the list before going down to it.
defineExpose({ loading })
</script>
