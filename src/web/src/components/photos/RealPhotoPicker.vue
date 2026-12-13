<template>
  <div class="grid min-w-0 content-start gap-3">
    <form class="flex min-w-0 gap-2" role="search" @submit.prevent="search">
      <span class="relative block min-w-0 flex-1">
        <Search :size="18" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-text-muted" aria-hidden="true" />
        <input
          v-model="query"
          class="h-11 w-full rounded-md border border-border-subtle bg-input pl-10 pr-3 text-body text-text-primary placeholder:text-text-muted focus:border-gold focus:outline-none"
          type="search"
          maxlength="200"
          :aria-label="t('photos.query')"
          :placeholder="t('photos.queryPlaceholder')"
        />
      </span>
      <button type="submit" class="btn btn-secondary h-11 shrink-0" :disabled="searching || !query.trim()">
        {{ searching ? t('common.searching') : t('common.search') }}
      </button>
    </form>

    <p v-if="searching && !visiblePhotos.length" class="m-0 text-body text-text-secondary" role="status">{{ t('photos.searching') }}</p>
    <p v-else-if="failed" class="m-0 text-body text-text-secondary" role="status">{{ t('photos.searchFailed') }}</p>
    <!-- Nothing found: shorter searches made of the words, to try with a click. -->
    <div
      v-else-if="searched && !visiblePhotos.length"
      class="flex flex-col items-center gap-2 rounded-lg border border-border-subtle bg-input px-6 py-8 text-center"
      role="status"
      data-testid="real-photos-empty"
    >
      <ScanSearch :size="40" class="text-gold" aria-hidden="true" />
      <p class="m-0 text-base font-medium text-text-primary">{{ t('photos.emptyTitle') }}</p>
      <p class="m-0 text-body text-text-secondary">{{ suggestions.length ? t('photos.emptyTry') : t('photos.emptyHint') }}</p>
      <div v-if="suggestions.length" class="mt-1 flex flex-wrap justify-center gap-2">
        <button
          v-for="suggestion in suggestions"
          :key="suggestion"
          type="button"
          class="rounded-full border border-border-subtle bg-card px-3 py-1 text-chip text-text-secondary transition-colors hover:border-gold hover:text-text-primary"
          data-testid="real-photos-suggestion"
          @click="trySuggestion(suggestion)"
        >
          {{ t('photos.tryQuery', { query: suggestion }) }}
        </button>
      </div>
    </div>

    <p v-if="hasMintChoices" class="m-0 text-chip text-text-muted" data-testid="real-photos-mint-hint">{{ t('photos.mintChoicesHint') }}</p>
    <ul v-if="visiblePhotos.length" class="m-0 grid list-none grid-cols-2 gap-3 p-0 sm:grid-cols-3 lg:grid-cols-4" :aria-label="t('photos.results')">
      <li
        v-for="photo in visiblePhotos"
        :key="photo.imageUrl"
        class="flex min-w-0 flex-col gap-2 rounded-sm border p-2"
        :class="chosenSide(photo) ? 'border-gold bg-gold-glow' : 'border-border-subtle bg-card'"
      >
        <CatalogPhoto
          :url="photo.thumbnail"
          :via="photoLoadVia(photo)"
          :alt="photo.title || (kind === 'banknote' ? t('photos.banknote.photo') : t('photos.photo'))"
          :credit="photoCaption(photo)"
          fluid
          @unavailable="markUnavailable(photo)"
        />
        <!-- The mint's name for the coin, to tell its coins of one value and year apart. -->
        <p v-if="isMintPhoto(photo) && photo.title" class="m-0 text-chip font-medium text-text-primary [overflow-wrap:anywhere]" data-testid="real-photo-title">
          {{ photo.title }}<span v-if="photo.match === 'exact'" class="text-gold"> · {{ t('photos.thisCoin') }}</span>
        </p>
        <!-- Numista refuses the app's download: the photo is opened to be saved by hand. -->
        <a
          v-if="photo.source === 'numista'"
          :href="photo.imageUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="btn btn-secondary btn-sm min-w-0 justify-center px-1"
        >{{ t('photos.numistaOpen') }}</a>
        <div v-else class="grid grid-cols-2 gap-1">
          <button
            v-for="side in SIDES"
            :key="side"
            type="button"
            class="btn btn-sm min-w-0 justify-center px-1"
            :class="isChosen(side, photo) ? 'btn-primary' : 'btn-secondary'"
            :aria-pressed="isChosen(side, photo)"
            @click="toggle(side, photo)"
          >
            {{ photoSideLabel(side, kind) }}
          </button>
        </div>
        <a v-if="photo.pageUrl" :href="photo.pageUrl" target="_blank" rel="noopener noreferrer" class="text-2xs text-gold underline">{{ t('photos.viewSource') }}</a>
      </li>
    </ul>
    <p v-if="hasNumistaPhotos" class="m-0 text-chip text-text-muted">{{ kind === 'banknote' ? t('photos.banknote.numistaHint') : t('photos.numistaHint') }}</p>
    <p v-if="visiblePhotos.length" class="m-0 text-chip text-text-muted">{{ t('photos.licenseHint') }}</p>
  </div>
</template>

<script setup lang="ts">
// Find real photos of a coin (official ECB images, the mints' photos of the
// coin and of their other coins of its value and year, Numista catalogue,
// Wikimedia Commons) and pick one for each side. Photos identified as this very
// coin come chosen already. Nothing is saved here; the parent imports the choice.
import { computed, reactive, ref, watch } from 'vue'
import { ScanSearch, Search } from 'lucide-vue-next'
import { searchCoinPhotos, type CoinPhotoCandidate } from '@/api/client'
import { t } from '@/i18n'
import CatalogPhoto from '@/components/catalog/CatalogPhoto.vue'
import { numistaLang } from '@/utils/numistaCatalog'
import { isMintPhoto, photoCaption, photoLoadVia, photoQuerySuggestions, photoSideLabel, type CoinPhotoDetails, type PhotoSide, type RealPhotoChoice } from '@/utils/coinPhotos'

const SIDES: PhotoSide[] = ['obverse', 'reverse']

const props = withDefaults(defineProps<{
  initialQuery: string
  numistaTypeId?: number | null
  /** Year, country… so a €2 commemorative's ECB image is found too. */
  details?: CoinPhotoDetails
  modelValue: RealPhotoChoice
  /** What the photos are of: a coin, or a banknote. */
  kind?: 'coin' | 'banknote'
}>(), { numistaTypeId: null, details: () => ({}), kind: 'coin' })

const emit = defineEmits<{
  'update:modelValue': [value: RealPhotoChoice]
}>()

const query = ref(props.initialQuery)
const photos = ref<CoinPhotoCandidate[]>([])
const unavailable = reactive(new Set<string>())
const searching = ref(false)
const searched = ref(false)
const failed = ref(false)
// The words last searched, for the shorter searches offered when nothing is found.
const searchedQuery = ref('')
let searchSeq = 0
const suggestions = computed(() => photoQuerySuggestions(searchedQuery.value))

function trySuggestion(suggestion: string) {
  query.value = suggestion
  void search()
}

const visiblePhotos = computed(() => photos.value.filter((photo) => !unavailable.has(photo.imageUrl)))
const hasNumistaPhotos = computed(() => visiblePhotos.value.some((photo) => photo.source === 'numista'))
// The mint's coins of the same value and year, offered to choose from.
const hasMintChoices = computed(() => visiblePhotos.value.some((photo) => isMintPhoto(photo) && photo.match !== 'exact'))

function isChosen(side: PhotoSide, photo: CoinPhotoCandidate): boolean {
  return props.modelValue[side]?.imageUrl === photo.imageUrl
}

function chosenSide(photo: CoinPhotoCandidate): PhotoSide | null {
  return SIDES.find((side) => isChosen(side, photo)) ?? null
}

function toggle(side: PhotoSide, photo: CoinPhotoCandidate) {
  const next: RealPhotoChoice = { ...props.modelValue }
  if (isChosen(side, photo)) delete next[side]
  else next[side] = photo
  // One photo shows one side.
  const other: PhotoSide = side === 'obverse' ? 'reverse' : 'obverse'
  if (next[side] && next[other]?.imageUrl === photo.imageUrl) delete next[other]
  emit('update:modelValue', next)
}

function markUnavailable(photo: CoinPhotoCandidate) {
  unavailable.add(photo.imageUrl)
  const chosen = SIDES.filter((side) => isChosen(side, photo))
  if (!chosen.length) return
  const next: RealPhotoChoice = { ...props.modelValue }
  for (const side of chosen) delete next[side]
  emit('update:modelValue', next)
}

function chooseExactPhotos(found: CoinPhotoCandidate[]) {
  const next: RealPhotoChoice = { ...props.modelValue }
  for (const photo of found) {
    if (photo.match === 'exact' && photo.side && !next[photo.side]) next[photo.side] = photo
  }
  if (next.obverse !== props.modelValue.obverse || next.reverse !== props.modelValue.reverse) emit('update:modelValue', next)
}

async function search() {
  const text = query.value.trim()
  if (!text && !props.numistaTypeId) return
  const seq = ++searchSeq
  searching.value = true
  failed.value = false
  try {
    // The coin's details (for the ECB, the mints and Commons in English) go
    // with its own search; a text typed instead is searched as it is.
    const details = text === props.initialQuery.trim() ? props.details : {}
    const res = await searchCoinPhotos({ q: text || undefined, numistaTypeId: props.numistaTypeId ?? undefined, lang: numistaLang(), kind: props.kind, ...details })
    if (seq !== searchSeq) return
    searchedQuery.value = text
    photos.value = res.data.photos
    failed.value = res.data.status !== 'ok' && !res.data.photos.length
    chooseExactPhotos(res.data.photos)
  } catch {
    if (seq === searchSeq) {
      photos.value = []
      failed.value = true
    }
  } finally {
    if (seq === searchSeq) {
      searching.value = false
      searched.value = true
    }
  }
}

watch(() => [props.initialQuery, props.numistaTypeId] as const, ([initial]) => {
  query.value = initial
  void search()
}, { immediate: true })
</script>
