<template>
  <div class="container">
    <!-- The catalogue's filters beside its results need the page's whole width. -->
    <div class="mx-auto min-w-0" :class="entryMode === 'catalog' ? 'max-w-[1280px]' : 'max-w-[900px]'">
      <fieldset :disabled="formDisabled" class="min-w-0 border-0 p-0">
        <DesktopPageContext :title="t('nav.addCoin')">
          <template #actions>
            <AppIconButton :active="entryMode === 'manual'" :disabled="formDisabled" :title="t('addCoin.manualMode')" @click="entryMode = 'manual'">
              <PencilLine :size="20" />
            </AppIconButton>
            <AppIconButton v-if="aiAvailable" :active="entryMode === 'agentic'" :disabled="formDisabled" :title="t('addCoin.aiMode')" @click="entryMode = 'agentic'">
              <Sparkles :size="20" />
            </AppIconButton>
            <AppIconButton :active="entryMode === 'catalog'" :disabled="formDisabled" :title="t('addCoin.catalogMode')" @click="entryMode = 'catalog'">
              <Library :size="20" />
            </AppIconButton>
          </template>
          <!-- On a phone: the modes beside the title, or below it when they do not fit. -->
          <header class="page-header !flex-wrap !gap-y-3">
            <h1>{{ t('nav.addCoin') }}</h1>
            <div class="ml-auto flex shrink-0 flex-wrap justify-end gap-[0.35rem]">
              <button type="button" class="chip border border-border-subtle" :class="{ 'border-gold': entryMode === 'manual' }" @click="entryMode = 'manual'">
                {{ t('addCoin.manualMode') }}
              </button>
              <button v-if="aiAvailable" type="button" class="chip border border-border-subtle" :class="{ 'border-gold': entryMode === 'agentic' }" @click="entryMode = 'agentic'">
                {{ t('addCoin.aiMode') }}
              </button>
              <button type="button" class="chip border border-border-subtle" :class="{ 'border-gold': entryMode === 'catalog' }" @click="entryMode = 'catalog'">
                {{ t('addCoin.catalogMode') }}
              </button>
            </div>
          </header>
        </DesktopPageContext>

        <!-- Mounted on first use, then kept so returning from the form keeps the search and results. -->
        <NumistaCatalogBrowser v-if="catalogOpened" v-show="entryMode === 'catalog'" @use="applyCatalogSelection" />

        <section v-if="entryMode === 'agentic'" class="relative grid gap-4">
          <!-- Loading overlay for AI analysis -->
          <div v-if="intakeLoading" class="fixed inset-0 z-(--z-overlay) flex items-center justify-center bg-overlay-full backdrop-blur-[4px]">
            <div class="mx-4 flex max-w-[20rem] flex-col items-center gap-4 rounded-md border border-border-subtle bg-card p-8">
              <div class="flex h-12 w-12 items-center justify-center">
                <div class="h-10 w-10 animate-spin rounded-full border-[3px] border-border-subtle border-t-gold"></div>
              </div>
              <p class="m-0 text-center text-base text-text-primary">{{ t('addCoin.analyzing') }}</p>
            </div>
          </div>

          <CoinLookupCaptureWizard
            v-if="!isMobile || !draft"
            ref="captureWizard"
            purpose="intake"
            :obverse="captureImages.obverse"
            :reverse="captureImages.reverse"
            :notes-image="captureImages.notes"
            notes=""
            :submitting="intakeLoading"
            :preparing-image="preparingImage"
            :upload-error="intakeError"
            @captured="handleCameraCapture"
            @selected="handleGallerySelection"
            @remove="clearCapturedImage"
            @analyze="generateDraft"
            @manual="switchToManualMode"
          />
          <form v-if="draft" class="rounded-md border border-border-subtle bg-card p-4 pb-5" @submit.prevent="confirmDraft">
            <p v-if="intakeWarning" role="status" class="mb-3 text-sm text-warning">{{ intakeWarning }}</p>
            <div class="mb-3 flex items-center justify-between gap-3">
              <h2 class="font-display text-xl font-medium text-heading">{{ t('addCoin.reviewDraft') }}</h2>
              <span
                class="chip-sm border border-border-subtle capitalize"
                :class="confidenceClass === 'confidence-high' ? 'border-confidence-high text-confidence-high' : confidenceClass === 'confidence-medium' ? 'border-confidence-medium text-confidence-medium' : 'border-confidence-low text-confidence-low'"
              >
                {{ t('common.confidenceLabel', { level: confidenceLabel(draft.confidenceSummary.overall) }) }}
              </span>
            </div>

            <div class="grid gap-3 md:grid-cols-2">
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.name') }}</span>
                <input v-model="reviewForm.name" class="form-input" type="text">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('collection.menu.category') }}</span>
                <select v-model="reviewForm.category" class="form-select">
                  <option v-for="category in categoryOptions" :key="category" :value="category">{{ categoryLabel(category) }}</option>
                </select>
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.material') }}</span>
                <select v-model="reviewForm.material" class="form-select">
                  <option v-for="material in materialOptions" :key="material" :value="material">{{ materialLabel(material) }}</option>
                </select>
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.era') }}</span>
                <select v-model="reviewForm.era" class="form-select">
                  <option value="">{{ t('addCoin.eraUnknown') }}</option>
                  <option v-for="era in eraOptions" :key="era" :value="era">{{ eraLabel(era) }}</option>
                </select>
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.denomination') }}</span>
                <input v-model="reviewForm.denomination" class="form-input" type="text">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.ruler') }}</span>
                <input v-model="reviewForm.ruler" class="form-input" type="text">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.mint') }}</span>
                <input v-model="reviewForm.mint" class="form-input" type="text">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.grade') }}</span>
                <input v-model="reviewForm.grade" class="form-input" type="text">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.weightG') }}</span>
                <input v-model.number="reviewForm.weightGrams" class="form-input" type="number" step="any" min="0">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinForm.diameterMm') }}</span>
                <input v-model.number="reviewForm.diameterMm" class="form-input" type="number" step="any" min="0">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.purchasePrice') }}</span>
                <input v-model.number="reviewForm.purchasePrice" class="form-input" type="number" step="0.01" min="0">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.currentValue') }}</span>
                <input v-model.number="reviewForm.currentValue" class="form-input" type="number" step="0.01" min="0">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.purchaseDate') }}</span>
                <input v-model="reviewForm.purchaseDate" class="form-input" type="date">
              </label>
              <label class="grid gap-[0.35rem]">
                <span class="section-label">{{ t('coinFields.purchaseLocation') }}</span>
                <input v-model="reviewForm.purchaseLocation" class="form-input" type="text">
              </label>
              <label class="grid gap-[0.35rem] md:col-span-2">
                <span class="section-label">{{ t('coinForm.obverseDescription') }}</span>
                <textarea v-model="reviewForm.obverseDescription" class="form-input min-h-20 resize-y" rows="2"></textarea>
              </label>
              <label class="grid gap-[0.35rem] md:col-span-2">
                <span class="section-label">{{ t('coinForm.reverseDescription') }}</span>
                <textarea v-model="reviewForm.reverseDescription" class="form-input min-h-20 resize-y" rows="2"></textarea>
              </label>
              <label class="grid gap-[0.35rem] md:col-span-2">
                <span class="section-label">{{ t('coinFields.notes') }}</span>
                <textarea v-model="reviewForm.notes" class="form-input min-h-20 resize-y" rows="3"></textarea>
              </label>
            </div>

            <SimilarCoinsNotice class="mt-4" :matches="draftSimilarCoins" :adding="reviewForm.isWishlist ? 'wishlist' : 'collection'" />
            <p v-if="draft.unresolvedFields.length > 0" class="mt-[0.6rem] text-chip text-text-secondary">
              {{ t('addCoin.needsReview', { fields: draft.unresolvedFields.join(', ') }) }}
            </p>

            <div class="mt-4 flex flex-col-reverse gap-3 md:flex-row md:justify-end">
              <button type="button" class="btn btn-secondary" @click="switchToManualMode">
                {{ t('addCoin.useManual') }}
              </button>
              <button type="submit" class="btn btn-primary" :disabled="committingDraft">
                {{ committingDraft ? t('common.saving') : t('addCoin.confirmSave') }}
              </button>
            </div>
          </form>
        </section>

        <template v-else-if="entryMode === 'manual'">
          <div v-if="catalogSource" class="mb-4 flex flex-wrap items-center justify-between gap-3 rounded-md border border-gold bg-gold-glow p-3" role="status">
            <p class="m-0 min-w-0 text-body text-text-primary">
              <I18nT keypath="addCoin.fromCatalog">
                <template #title><strong>{{ catalogSource.title }}</strong></template>
              </I18nT>
              {{ catalogSource.wishlist ? t('addCoin.fromCatalogWishlistHint') : t('addCoin.fromCatalogHint') }}
              <span v-if="catalogPhotoSides" class="mt-1 block text-chip text-text-secondary">{{ t('photos.chosenForCoin', { sides: catalogPhotoSides }) }}</span>
            </p>
            <button type="button" class="btn btn-secondary btn-sm" @click="entryMode = 'catalog'">{{ t('addCoin.chooseAnother') }}</button>
          </div>
          <div v-else-if="releaseSource" class="mb-4 rounded-md border border-gold bg-gold-glow p-3" role="status" data-testid="release-source">
            <p class="m-0 min-w-0 text-body text-text-primary">
              <I18nT keypath="addCoin.fromRelease">
                <template #title><strong>{{ releaseSource.title }}</strong></template>
              </I18nT>
              {{ releaseSource.wishlist ? t('addCoin.fromCatalogWishlistHint') : t('addCoin.fromCatalogHint') }}
              <span class="mt-1 block text-chip text-text-secondary">{{ t('addCoin.releaseImages') }}</span>
            </p>
            <!-- The coin's Numista type completes what the release says. -->
            <div v-if="releaseNumista" class="mt-3 border-t border-border-subtle pt-3" data-testid="release-numista">
              <p v-if="releaseNumista.state === 'loading'" class="m-0 text-chip text-text-secondary">{{ t('addCoin.releaseNumista.loading') }}</p>
              <template v-else-if="releaseNumista.state === 'found'">
                <p class="m-0 text-body text-text-primary">
                  <I18nT keypath="addCoin.releaseNumista.found">
                    <template #title><SafeExternalLink :href="releaseNumista.type.url" class="font-medium text-gold">{{ releaseNumista.type.title }}</SafeExternalLink></template>
                  </I18nT>
                </p>
                <button type="button" class="btn btn-secondary btn-sm mt-2" data-testid="release-numista-other" @click="chooseReleaseNumista">{{ t('addCoin.releaseNumista.notThis') }}</button>
              </template>
              <template v-else-if="releaseNumista.state === 'choose' || releaseNumista.state === 'none'">
                <p class="m-0 text-body text-text-primary">
                  {{ releaseNumista.state === 'none' ? t('addCoin.releaseNumista.none') : releaseNumista.candidates.length ? t('addCoin.releaseNumista.choose') : t('addCoin.releaseNumista.search') }}
                </p>
                <ul v-if="releaseNumista.state === 'choose' && releaseNumista.candidates.length" class="m-0 mt-2 grid list-none gap-2 p-0 md:grid-cols-2">
                  <li v-for="item in releaseNumista.candidates" :key="item.id" class="min-w-0">
                    <button
                      type="button"
                      class="flex w-full min-w-0 items-center gap-3 rounded-sm border bg-card p-2 text-left transition-colors hover:border-gold focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
                      :class="item.id === releaseNumistaTypeId ? 'border-gold' : 'border-border-subtle'"
                      :aria-pressed="item.id === releaseNumistaTypeId"
                      data-testid="release-numista-candidate"
                      @click="applyReleaseNumistaType(item.id)"
                    >
                      <CatalogPhoto :url="item.obverseThumbnail" :alt="t('catalog.obversePhoto')" size="3rem" />
                      <span class="min-w-0">
                        <strong class="block font-medium text-text-primary [overflow-wrap:anywhere]">{{ item.title }}</strong>
                        <span class="block text-chip text-text-secondary">{{ numistaYearRange(item.minYear, item.maxYear) }}</span>
                      </span>
                    </button>
                  </li>
                </ul>
                <span class="mt-2 flex flex-wrap gap-2">
                  <button type="button" class="btn btn-secondary btn-sm" data-testid="release-numista-search" @click="entryMode = 'catalog'">{{ t('addCoin.releaseNumista.searchCatalog') }}</button>
                  <button v-if="releaseNumistaTypeId" type="button" class="btn btn-secondary btn-sm" data-testid="release-numista-only" @click="useReleaseOnly">{{ t('addCoin.releaseNumista.releaseOnly') }}</button>
                </span>
              </template>
              <p v-else class="m-0 text-chip text-text-secondary" role="alert">{{ releaseNumista.message }}</p>
            </div>
          </div>
          <!-- The coin is in the collection or on the wishlist already. -->
          <SimilarCoinsNotice :matches="manualSimilarCoins" :adding="form.isWishlist ? 'wishlist' : 'collection'" />
          <CoinForm
            ref="coinFormRef"
            :form="form"
            :submit-label="form.isWishlist ? t('addCoin.addToWishlist') : t('addCoin.addToCollection')"
            :loading="saving"
            @submit="handleManualSubmit"
          />
        </template>
      </fieldset>
      <div v-if="savedCoinId && saveCompletionError" role="alert" class="mt-4 grid gap-3 rounded-md border border-border-subtle bg-card p-4">
        <p>{{ t('addCoin.coinSaved', { error: saveCompletionError }) }}</p>
        <div class="flex flex-wrap gap-3">
          <button class="btn btn-primary" :disabled="saving" @click="retrySavedCoin">
            {{ saving ? t('upload.uploading') : t('addCoin.retryUploads') }}
          </button>
          <RouterLink class="btn btn-secondary" :to="`/coin/${savedCoinId}`">{{ t('addCoin.openSaved') }}</RouterLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { CatalogRegistry, Category, Coin, CoinLookupImageRole, CoinMutationPayload, CoinReference, CoinReferenceInput, IntakeDraft, Material } from '@/types'
import {
  addOfficialCoinPhotos,
  commitIntakeDraft,
  createIntakeDraft,
  extractText,
  importCoinImage,
  getNumistaCatalogType,
  getReleaseNumistaType,
  listCatalogs,
  updateCoin,
  uploadImage,
  type CoinRelease,
  type NumistaCatalogSearchItem,
  type NumistaCatalogType,
} from '@/api/client'
import type { SimilarCoinsQuery } from '@/api/client'
import { useCoinsStore } from '@/stores/coins'
import CoinForm from '@/components/CoinForm.vue'
import SimilarCoinsNotice from '@/components/collection/SimilarCoinsNotice.vue'
import { numistaTypeOf, useSimilarCoins } from '@/composables/useSimilarCoins'
import I18nT from '@/components/I18nT.vue'
import NumistaCatalogBrowser from '@/components/catalog/NumistaCatalogBrowser.vue'
import CatalogPhoto from '@/components/catalog/CatalogPhoto.vue'
import SafeExternalLink from '@/components/SafeExternalLink.vue'
import { buildCatalogPrefill, type CatalogSelection } from '@/utils/numistaCatalogPrefill'
import { buildReleasePrefill, completeReleasePrefill, releaseFromQuery } from '@/utils/releasePrefill'
import { numistaLang, numistaYearRange } from '@/utils/numistaCatalog'
import { numistaStatusMessage } from '@/utils/numistaMarketValue'
import { photoCreditLine, type RealPhotoChoice } from '@/utils/coinPhotos'
import { validQuantity } from '@/utils/coinAttributes'
import type { CoinPhotoCandidate } from '@/api/client'
import { useDialog } from '@/composables/useDialog'
import { useOverlayLayer } from '@/composables/useOverlayLayer'
import { useLayout } from '@/composables/useLayout'
import { useAiAvailability } from '@/composables/useAiAvailability'
import { useCoinOptions } from '@/composables/useCoinOptions'
import { useWishlistLeave } from '@/composables/useWishlistLeave'
import CoinLookupCaptureWizard from '@/components/coin-lookup/CoinLookupCaptureWizard.vue'
import { normalizeGalleryImage } from '@/utils/galleryImage'
import { Library, PencilLine, Sparkles } from 'lucide-vue-next'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import AppIconButton from '@/components/ui/AppIconButton.vue'
import { confidenceLabel, materialLabel } from '@/utils/format'
import { t } from '@/i18n'
import { categoryLabel, eraLabel } from '@/i18n/coinVocabulary'

type EntryMode = 'manual' | 'agentic' | 'catalog'

const route = useRoute()
const router = useRouter()
const store = useCoinsStore()
const { showAlert } = useDialog()
const { isMobile } = useLayout()
const { categoryOptions, materialOptions, eraOptions, loadOptions } = useCoinOptions()
const { offerToLeaveWishlist } = useWishlistLeave()

const wishlistDefault = route.query.wishlist === 'true'
// Typed in first, on a phone too, as a banknote: from photos only with the
// AI set up (Admin › IA), which reads them.
const { aiAvailable } = useAiAvailability()
const entryMode = ref<EntryMode>('manual')

const saving = ref(false)
const intakeLoading = ref(false)
// The page waits behind the loading overlay while the draft is prepared.
useOverlayLayer(intakeLoading)
const committingDraft = ref(false)
const intakeError = ref('')
const intakeWarning = ref('')
const savedCoinId = ref<number | null>(null)
const saveCompletionError = ref('')
const formDisabled = computed(() =>
  saving.value
  || committingDraft.value
  || intakeLoading.value
  || preparingImage.value
  || savedCoinId.value !== null,
)
// A photo to attach after the coin is created: a local file, or a real photo
// chosen in the catalogue and imported by the server with its credit.
type PendingImage =
  | { file: File; remote?: undefined; face: 'obverse' | 'reverse'; primary: boolean; circleClip: boolean }
  | { file?: undefined; remote: CoinPhotoCandidate; face: 'obverse' | 'reverse'; primary: boolean; circleClip: boolean }
const pendingImages: PendingImage[] = []
let pendingCard: File | null = null
let savedNotes = ''

const obverseFile = ref<File | null>(null)
const reverseFile = ref<File | null>(null)
const cardFile = ref<File | null>(null)

// Track which images came from camera (for circleClip flag)
const obverseFromCamera = ref(false)
const reverseFromCamera = ref(false)

const captureWizard = ref<InstanceType<typeof CoinLookupCaptureWizard> | null>(null)
const preparingImage = ref(false)
let imageGeneration = 0
const captureImages = reactive<Record<CoinLookupImageRole, { file: File; preview: string } | null>>({
  obverse: null, reverse: null, notes: null,
})

const draft = ref<IntakeDraft | null>(null)

const coinFormRef = ref<InstanceType<typeof CoinForm> | null>(null)

function createEmptyForm(category: Category, material: Material): Partial<Coin> {
  return {
    name: '',
    category,
    material,
    denomination: '',
    ruler: '',
    mint: '',
    era: '',
    dateRange: '',
    year: null,
    country: '',
    quantity: 1,
    presentation: '',
    rarity: '',
    circulation: '',
    weightGrams: undefined,
    diameterMm: undefined,
    grade: '',
    obverseInscription: '',
    reverseInscription: '',
    obverseDescription: '',
    reverseDescription: '',
    rarityRating: '',
    purchasePrice: undefined,
    currentValue: undefined,
    purchaseDate: '',
    purchaseLocation: '',
    vendorSku: '',
    vendorInvoice: '',
    notes: '',
    referenceUrl: '',
    referenceText: 'Store Link',
    isWishlist: wishlistDefault,
  }
}

// Use first option from settings, or fallback to hardcoded defaults
const defaultCategory = computed(() => (categoryOptions.value?.[0] ?? 'Modern') as Category)
const defaultMaterial = computed(() => (materialOptions.value?.[0] ?? 'Silver') as Material)

const form = reactive<Partial<Coin>>(createEmptyForm(defaultCategory.value, defaultMaterial.value))
const reviewForm = reactive<Partial<Coin>>(createEmptyForm('Other', 'Other'))

const observationImages = computed(() => [obverseFile.value, reverseFile.value].filter(Boolean) as File[])

const confidenceClass = computed(() => {
  const level = draft.value?.confidenceSummary?.overall ?? 'low'
  return `confidence-${level}`
})

function toRecord(value: unknown): Record<string, unknown> {
  if (!value || typeof value !== 'object') return {}
  return value as Record<string, unknown>
}

function readString(record: Record<string, unknown>, ...keys: string[]): string {
  for (const key of keys) {
    const value = record[key]
    if (typeof value === 'string') return value
  }
  return ''
}

function readNumber(record: Record<string, unknown>, ...keys: string[]): number | undefined {
  for (const key of keys) {
    const value = record[key]
    if (typeof value === 'number' && Number.isFinite(value)) return value
    if (typeof value === 'string' && value.trim() !== '') {
      const numeric = Number(value)
      if (Number.isFinite(numeric)) return numeric
    }
  }
  return undefined
}

function readBoolean(record: Record<string, unknown>, ...keys: string[]): boolean | undefined {
  for (const key of keys) {
    const value = record[key]
    if (typeof value === 'boolean') return value
  }
  return undefined
}

function readDateString(record: Record<string, unknown>, ...keys: string[]): string {
  for (const key of keys) {
    const value = record[key]
    if (typeof value === 'string' && value.length >= 10) return value.slice(0, 10)
  }
  return ''
}

function normalizeCategory(value: string): Category {
  return categoryOptions.value.includes(value as Category) ? (value as Category) : 'Other'
}

function normalizeMaterial(value: string): Material {
  return materialOptions.value.includes(value as Material) ? (value as Material) : 'Other'
}

function normalizeDraftCoin(coin: CoinMutationPayload): Partial<Coin> {
  const source = toRecord(coin)
  const suggestedEra = readString(source, 'era').trim()
  const era = eraOptions.value.find(option => option.toLowerCase() === suggestedEra.toLowerCase()) ?? ''
  const notes = readString(source, 'notes')
  const unsupportedEra = suggestedEra && !era
  intakeWarning.value = unsupportedEra
    ? `AI suggested era "${suggestedEra}", which is not a configured option. Choose an era or leave it Unknown; the suggestion is preserved in Notes.`
    : ''
  return {
    name: readString(source, 'name'),
    category: normalizeCategory(readString(source, 'category')),
    material: normalizeMaterial(readString(source, 'material')),
    denomination: readString(source, 'denomination'),
    ruler: readString(source, 'ruler'),
    mint: readString(source, 'mint'),
    era,
    weightGrams: readNumber(source, 'weightGrams', 'weight_grams'),
    diameterMm: readNumber(source, 'diameterMm', 'diameter_mm'),
    grade: readString(source, 'grade'),
    quantity: 1,
    obverseInscription: readString(source, 'obverseInscription', 'obverse_inscription'),
    reverseInscription: readString(source, 'reverseInscription', 'reverse_inscription'),
    obverseDescription: readString(source, 'obverseDescription', 'obverse_description'),
    reverseDescription: readString(source, 'reverseDescription', 'reverse_description'),
    rarityRating: readString(source, 'rarityRating', 'rarity_rating'),
    purchasePrice: readNumber(source, 'purchasePrice', 'purchase_price'),
    currentValue: readNumber(source, 'currentValue', 'current_value'),
    purchaseDate: readDateString(source, 'purchaseDate', 'purchase_date'),
    purchaseLocation: readString(source, 'purchaseLocation', 'purchase_location'),
    vendorSku: readString(source, 'vendorSku', 'vendor_sku'),
    vendorInvoice: readString(source, 'vendorInvoice', 'vendor_invoice'),
    notes: unsupportedEra ? [notes, `AI-suggested era: ${suggestedEra}`].filter(Boolean).join('\n\n') : notes,
    referenceUrl: readString(source, 'referenceUrl', 'reference_url'),
    referenceText: readString(source, 'referenceText', 'reference_text') || 'Store Link',
    isWishlist: readBoolean(source, 'isWishlist', 'is_wishlist') ?? wishlistDefault,
  }
}

function buildCoinPayload(source: Partial<Coin>): CoinMutationPayload {
  const payload: CoinMutationPayload = {
    name: source.name?.trim() || 'Untitled Coin',
    category: source.category || 'Other',
    material: source.material || 'Other',
    denomination: source.denomination?.trim() || undefined,
    ruler: source.ruler?.trim() || undefined,
    mint: source.mint?.trim() || undefined,
    mintLocationId: source.mintLocationId ?? null,
    era: source.era?.trim() ?? '',
    dateRange: source.dateRange?.trim() || undefined,
    // Empty: the server reads the year from dateRange.
    year: source.year ?? null,
    weightGrams: source.weightGrams ?? undefined,
    diameterMm: source.diameterMm ?? undefined,
    grade: source.grade?.trim() || undefined,
    country: source.country?.trim() || undefined,
    quantity: validQuantity(source.quantity),
    presentation: source.presentation || undefined,
    rarity: source.rarity || undefined,
    circulation: source.circulation || undefined,
    obverseInscription: source.obverseInscription?.trim() || undefined,
    reverseInscription: source.reverseInscription?.trim() || undefined,
    obverseDescription: source.obverseDescription?.trim() || undefined,
    reverseDescription: source.reverseDescription?.trim() || undefined,
    rarityRating: source.rarityRating?.trim() || undefined,
    purchasePrice: source.purchasePrice ?? undefined,
    currentValue: source.currentValue ?? undefined,
    purchaseDate: source.purchaseDate || undefined,
    purchaseLocation: source.purchaseLocation?.trim() || undefined,
    vendorSku: source.vendorSku?.trim() || undefined,
    vendorInvoice: source.vendorInvoice?.trim() || undefined,
    notes: source.notes?.trim() || undefined,
    referenceUrl: source.referenceUrl?.trim() || undefined,
    referenceText: source.referenceText?.trim() || undefined,
    isWishlist: source.isWishlist ?? wishlistDefault,
  }
  return payload
}

function applyCoinToTarget(target: Partial<Coin>, value: Partial<Coin>) {
  const defaults = target === form ? createEmptyForm(defaultCategory.value, defaultMaterial.value) : createEmptyForm('Other', 'Other')
  Object.assign(target, defaults, value)
}

function apiErrorMessage(error: unknown, fallback: string): string {
  if (typeof error === 'object' && error !== null) {
    const e = error as {
      response?: { data?: { error?: string } }
      message?: string
    }
    if (typeof e.response?.data?.error === 'string' && e.response.data.error) return e.response.data.error
    if (typeof e.message === 'string' && e.message) return e.message
  }
  return fallback
}

function setCapturedImage(role: CoinLookupImageRole, file: File | null, fromCamera = false) {
  const previous = captureImages[role]
  if (previous) URL.revokeObjectURL(previous.preview)
  captureImages[role] = file ? { file, preview: URL.createObjectURL(file) } : null
  if (role === 'obverse') {
    obverseFile.value = file
    obverseFromCamera.value = fromCamera
  }
  if (role === 'reverse') {
    reverseFile.value = file
    reverseFromCamera.value = fromCamera
  }
  if (role === 'notes') cardFile.value = file
}

function handleCameraCapture(role: CoinLookupImageRole, file: File) {
  imageGeneration += 1
  preparingImage.value = false
  intakeError.value = ''
  setCapturedImage(role, file, true)
}

async function handleGallerySelection(role: CoinLookupImageRole, file: File) {
  const generation = ++imageGeneration
  preparingImage.value = true
  intakeError.value = ''
  try {
    const normalized = await normalizeGalleryImage(file)
    if (generation === imageGeneration) setCapturedImage(role, normalized)
  } catch (error) {
    if (generation === imageGeneration) intakeError.value = apiErrorMessage(error, t('addCoin.prepareFailed'))
  } finally {
    if (generation === imageGeneration) preparingImage.value = false
  }
}

function clearCapturedImage(role: CoinLookupImageRole) {
  imageGeneration += 1
  preparingImage.value = false
  setCapturedImage(role, null)
}

function switchToManualMode() {
  if (draft.value) {
    applyCoinToTarget(form, reviewForm)
  }
  entryMode.value = 'manual'
}

async function generateDraft() {
  if (intakeLoading.value || preparingImage.value) return
  if (!obverseFile.value) {
    intakeError.value = t('addCoin.needObverse')
    return
  }
  intakeLoading.value = true
  intakeError.value = ''
  captureWizard.value?.stopCamera()
  try {
    const response = await createIntakeDraft(observationImages.value, cardFile.value ?? undefined)
    draft.value = response.data
    applyCoinToTarget(reviewForm, normalizeDraftCoin(response.data.coin))
  } catch (error) {
    intakeError.value = apiErrorMessage(error, t('addCoin.draftFailed'))
  } finally {
    intakeLoading.value = false
  }
}

async function confirmDraft() {
  if (!draft.value || committingDraft.value || savedCoinId.value !== null) return
  if (!(await confirmDraftNotDuplicate(reviewForm.isWishlist ? 'wishlist' : 'collection'))) return
  committingDraft.value = true
  try {
    const response = await commitIntakeDraft({
      draftId: draft.value.draftId,
      confirm: true,
      overrides: buildCoinPayload(reviewForm),
    })
    savedCoinId.value = response.data.coinId
    const official = await addOfficialSides(response.data.coinId, { obverse: Boolean(obverseFile.value), reverse: Boolean(reverseFile.value) })
    if (obverseFile.value) {
      pendingImages.push({ file: obverseFile.value, face: 'obverse', primary: true, circleClip: obverseFromCamera.value })
    }
    if (reverseFile.value) {
      pendingImages.push({ file: reverseFile.value, face: 'reverse', primary: !obverseFile.value && !official.obverse, circleClip: reverseFromCamera.value })
    }
    await completeSavedCoin()
  } catch (error) {
    if (savedCoinId.value !== null) {
      saveCompletionError.value = apiErrorMessage(error, t('addCoin.imageUploadFailed'))
    } else {
      await showAlert(apiErrorMessage(error, t('addCoin.draftSaveFailed')), { title: t('common.error') })
    }
  } finally {
    committingDraft.value = false
  }
}

// Set when the form was filled from the Numista catalogue: shown as a notice
// and saved with the coin as its catalogue references.
const catalogSource = ref<{ title: string; wishlist: boolean } | null>(null)
const catalogReferences = ref<CoinReferenceInput[]>([])
const catalogOpened = ref(false)
const catalogPhotos = ref<RealPhotoChoice>({})
const catalogPhotoSides = computed(() => [
  catalogPhotos.value.obverse ? t('common.obverse') : '',
  catalogPhotos.value.reverse ? t('common.reverse') : '',
].filter(Boolean).join(', '))

async function applyCatalogSelection(selection: CatalogSelection) {
  let registry: CatalogRegistry[] = []
  try {
    registry = await listCatalogs()
  } catch {
    // Without the registry only the Numista reference is saved; others go to notes.
  }
  const { fields, references } = buildCatalogPrefill(selection, {
    categories: categoryOptions.value,
    eras: eraOptions.value,
    materials: materialOptions.value,
    registry,
  })
  Object.assign(form, createEmptyForm(defaultCategory.value, defaultMaterial.value), fields)
  catalogReferences.value = references
  catalogSource.value = { title: selection.type.title, wishlist: selection.wishlist }
  catalogPhotos.value = selection.photos ?? {}
  entryMode.value = 'manual'
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

// Set when the form was filled from a new release (the Collection page's
// "Releases"): shown as a notice; a coin from Numista keeps its reference.
const releaseSource = ref<{ title: string; wishlist: boolean } | null>(null)
const releaseReferences = ref<CoinReferenceInput[]>([])

function applyRelease() {
  const release = releaseFromQuery(route.query.release)
  if (!release) return
  const { fields, references } = buildReleasePrefill(release, { categories: categoryOptions.value, materials: materialOptions.value })
  Object.assign(form, createEmptyForm(defaultCategory.value, defaultMaterial.value), fields)
  releaseReferences.value = references
  releaseSource.value = { title: release.title, wishlist: release.upcoming }
  entryMode.value = 'manual'
  openedRelease = release
  filledIn = { ...form }
  void lookUpReleaseNumista(release)
}

// The release's Numista type, looked up when the page opens with a release:
// its details fill in the fields the user has not changed, or the user
// chooses among Numista's coins of its country, year and face value.
type ReleaseNumista =
  | { state: 'loading' }
  | { state: 'found'; type: NumistaCatalogType; candidates: NumistaCatalogSearchItem[] }
  | { state: 'choose'; candidates: NumistaCatalogSearchItem[] }
  | { state: 'none' }
  | { state: 'failed'; message: string }
const releaseNumista = ref<ReleaseNumista | null>(null)
const releaseNumistaTypeId = ref<number | null>(null)
let openedRelease: CoinRelease | null = null
let releaseCandidates: NumistaCatalogSearchItem[] = []
// What the page last put in each field: one that still holds it is not the user's.
let filledIn: Partial<Coin> = {}
let numistaLookup = 0

function fillUntouched(values: Partial<Coin>) {
  const fields = form as Record<string, unknown>
  const filled = filledIn as Record<string, unknown>
  for (const [key, value] of Object.entries({ ...createEmptyForm(defaultCategory.value, defaultMaterial.value), ...values })) {
    if (fields[key] === filled[key]) {
      fields[key] = value
      filled[key] = value
    }
  }
}

async function lookUpReleaseNumista(release: CoinRelease) {
  const lookup = ++numistaLookup
  releaseNumista.value = { state: 'loading' }
  try {
    const { data } = await getReleaseNumistaType(release)
    if (lookup !== numistaLookup) return
    releaseCandidates = data.candidates ?? []
    if (data.status !== 'ok') releaseNumista.value = { state: 'failed', message: numistaStatusMessage(data.status) }
    else if (data.typeId) await applyReleaseNumistaType(data.typeId)
    else releaseNumista.value = releaseCandidates.length ? { state: 'choose', candidates: releaseCandidates } : { state: 'none' }
  } catch {
    if (lookup === numistaLookup) releaseNumista.value = { state: 'failed', message: t('addCoin.releaseNumista.failed') }
  }
}

async function applyReleaseNumistaType(typeId: number) {
  const release = openedRelease
  if (!release) return
  const lookup = ++numistaLookup
  releaseNumista.value = { state: 'loading' }
  try {
    const { data } = await getNumistaCatalogType(typeId, numistaLang())
    let registry: CatalogRegistry[] = []
    try {
      registry = await listCatalogs()
    } catch {
      // Without the registry only the Numista reference is saved; others go to notes.
    }
    if (lookup !== numistaLookup) return
    if (data.status !== 'ok' || !data.type) {
      releaseNumista.value = { state: 'failed', message: numistaStatusMessage(data.status) || t('addCoin.releaseNumista.failed') }
      return
    }
    // The issue of the release's year, when Numista has one only.
    const year = Number.parseInt(release.from.slice(0, 4), 10)
    const issues = (data.issues ?? []).filter((issue) => issue.year === year)
    const catalog = buildCatalogPrefill(
      { type: data.type, issue: issues.length === 1 ? issues[0] : undefined, wishlist: release.upcoming },
      { categories: categoryOptions.value, eras: eraOptions.value, materials: materialOptions.value, registry },
    )
    const { fields, references } = completeReleasePrefill(release, catalog, { categories: categoryOptions.value, materials: materialOptions.value })
    fillUntouched(fields)
    releaseReferences.value = references
    releaseNumistaTypeId.value = typeId
    releaseNumista.value = { state: 'found', type: data.type, candidates: releaseCandidates }
  } catch {
    if (lookup === numistaLookup) releaseNumista.value = { state: 'failed', message: t('addCoin.releaseNumista.failed') }
  }
}

// "Not this coin": Numista's other coins of its country, year and face value.
function chooseReleaseNumista() {
  releaseNumista.value = { state: 'choose', candidates: releaseCandidates }
}

// Back to what the release says alone.
function useReleaseOnly() {
  const release = openedRelease
  if (!release) return
  numistaLookup += 1
  const { fields, references } = buildReleasePrefill(release, { categories: categoryOptions.value, materials: materialOptions.value })
  fillUntouched(fields)
  releaseReferences.value = references
  releaseNumistaTypeId.value = null
  releaseNumista.value = { state: 'choose', candidates: releaseCandidates }
}

// The user's coins like the one being added: told about as it is filled in,
// and asked about before it is saved (see SimilarCoinsNotice).
function similarQuery(source: Partial<Coin>, references: Array<CoinReference | CoinReferenceInput>): SimilarCoinsQuery {
  return {
    kind: 'coin',
    name: source.name?.trim() || undefined,
    country: source.country?.trim() || undefined,
    denomination: source.denomination?.trim() || undefined,
    year: source.year ?? undefined,
    numistaTypeId: numistaTypeOf(references),
  }
}
const { matches: manualSimilarCoins, confirmNotDuplicate: confirmManualNotDuplicate } = useSimilarCoins(() => (entryMode.value === 'manual'
  ? similarQuery(form, [...catalogReferences.value, ...releaseReferences.value, ...(form.references ?? [])])
  : null))
const { matches: draftSimilarCoins, confirmNotDuplicate: confirmDraftNotDuplicate } = useSimilarCoins(() => (entryMode.value === 'agentic' && draft.value
  ? similarQuery(reviewForm, reviewForm.references ?? [])
  : null))

async function handleManualSubmit() {
  if (saving.value || savedCoinId.value !== null) return
  if (!(await confirmManualNotDuplicate(form.isWishlist ? 'wishlist' : 'collection'))) return
  saving.value = true
  try {
    const payload = buildCoinPayload(form)
    if (catalogSource.value && catalogReferences.value.length) payload.references = catalogReferences.value
    else if (releaseSource.value && releaseReferences.value.length) payload.references = releaseReferences.value
    const coin = await store.addCoin(payload)
    savedCoinId.value = coin.id
    const formComp = coinFormRef.value

    // The user's own photos come first, then the real photos chosen in the
    // catalogue; the official images fill the sides left without one.
    const own = { obverse: formComp?.obverseFile ?? null, reverse: formComp?.reverseFile ?? null }
    const chosen = catalogSource.value ? catalogPhotos.value : {}
    const obverseRemote = own.obverse ? undefined : chosen.obverse
    const reverseRemote = own.reverse ? undefined : chosen.reverse
    const official = await addOfficialSides(coin.id, { obverse: Boolean(own.obverse || obverseRemote), reverse: Boolean(own.reverse || reverseRemote) })
    const hasObverse = Boolean(own.obverse || obverseRemote || official.obverse)
    if (own.obverse) pendingImages.push({ file: own.obverse, face: 'obverse', primary: true, circleClip: false })
    if (own.reverse) pendingImages.push({ file: own.reverse, face: 'reverse', primary: !hasObverse, circleClip: false })
    if (obverseRemote) pendingImages.push({ remote: obverseRemote, face: 'obverse', primary: true, circleClip: false })
    if (reverseRemote) pendingImages.push({ remote: reverseRemote, face: 'reverse', primary: !hasObverse, circleClip: false })

    pendingCard = formComp?.cardFile ?? null
    savedNotes = form.notes || ''
    await completeSavedCoin()
  } catch (error: unknown) {
    if (savedCoinId.value !== null) {
      saveCompletionError.value = apiErrorMessage(error, t('addCoin.imageOrCardFailed'))
    } else {
      await showAlert(apiErrorMessage(error, t('addCoin.addFailed')), { title: t('common.error') })
    }
  } finally {
    saving.value = false
  }
}

// Gives a new euro coin the ECB's images of the sides the user brings no photo
// of; reports which sides got one. A coin without them is saved all the same.
async function addOfficialSides(coinId: number, provided: { obverse: boolean; reverse: boolean }) {
  const sides = (['obverse', 'reverse'] as const).filter((side) => !provided[side])
  const added = { obverse: false, reverse: false }
  if (!sides.length) return added
  try {
    const res = await addOfficialCoinPhotos(coinId, [...sides])
    for (const image of res.data.images) {
      if (image.imageType === 'obverse' || image.imageType === 'reverse') added[image.imageType] = true
    }
  } catch {
    // The official images are a convenience; the coin is already saved.
  }
  return added
}

async function completeSavedCoin() {
  const coinID = savedCoinId.value
  if (coinID === null) return
  const refused: Array<'obverse' | 'reverse'> = []
  for (let image = pendingImages[0]; image; image = pendingImages[0]) {
    if (image.remote) {
      try {
        await importCoinImage(coinID, { url: image.remote.imageUrl, imageType: image.face, isPrimary: image.primary, credit: photoCreditLine(image.face, image.remote) })
      } catch {
        // A source refusing a photo should not block the coin; report it below.
        refused.push(image.face)
      }
    } else {
      await uploadImage(coinID, image.file, image.face, image.primary, image.circleClip)
    }
    pendingImages.shift()
  }
  if (refused.length) {
    // The official image, when there is one, stands in for a refused photo.
    const official = await addOfficialSides(coinID, { obverse: !refused.includes('obverse'), reverse: !refused.includes('reverse') })
    const missing = refused.filter((face) => !official[face]).map((face) => (face === 'obverse' ? t('common.obverse') : t('common.reverse')))
    if (missing.length) await showAlert(t('photos.importFailed', { sides: missing.join(', ') }), { title: t('photos.title') })
  }
  if (pendingCard) {
    const res = await extractText(pendingCard)
    if (res.data.text) {
      const notes = [savedNotes, `--- Store Card ---\n${res.data.text}`].filter(Boolean).join('\n\n')
      await updateCoin(coinID, { notes })
    }
    pendingCard = null
  }
  saveCompletionError.value = ''
  await offerToLeaveWishlist(coinID)
  // In the form's place: going back does not return to the form sent.
  await router.replace(`/coin/${coinID}`)
}

async function retrySavedCoin() {
  if (saving.value) return
  saving.value = true
  try {
    await completeSavedCoin()
  } catch (error) {
    saveCompletionError.value = apiErrorMessage(error, t('addCoin.retryFailed'))
  } finally {
    saving.value = false
  }
}

watch(aiAvailable, (available) => {
  if (!available && entryMode.value === 'agentic') switchToManualMode()
})

watch(entryMode, (mode) => {
  if (mode !== 'agentic') captureWizard.value?.stopCamera()
  if (mode === 'catalog') catalogOpened.value = true
})

// A coin picked in the Numista catalogue replaces the release's.
watch(catalogSource, (source) => {
  if (!source) return
  releaseSource.value = null
  releaseNumista.value = null
  numistaLookup += 1
})

onMounted(async () => {
  // Load coin property options from settings
  await loadOptions()
  applyRelease()
})

onBeforeUnmount(() => {
  imageGeneration += 1
  captureWizard.value?.stopCamera()
  for (const image of Object.values(captureImages)) {
    if (image) URL.revokeObjectURL(image.preview)
  }
})
</script>
