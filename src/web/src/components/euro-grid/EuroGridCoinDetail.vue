<template>
  <BaseModal :open="selection !== null" :aria-labelledby="titleId" :padded="false" testid="euro-grid-detail" @close="emit('close')">
    <template v-if="selection">
      <div class="flex items-center justify-between gap-3 border-b border-border-subtle px-5 py-3">
        <h2 :id="titleId" class="m-0 text-md text-heading">{{ heading }}</h2>
        <button
          type="button"
          class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-sm text-text-muted transition-colors hover:bg-white/5 hover:text-text-primary"
          :aria-label="t('common.close')"
          @click="emit('close')"
        >
          <X :size="20" />
        </button>
      </div>

      <div class="flex flex-col gap-4 px-5 py-4">
        <div class="flex items-center gap-4">
          <img v-if="image" :src="image" alt="" class="h-28 w-28 shrink-0 object-contain" data-testid="euro-grid-detail-image" />
          <div class="flex min-w-0 flex-col gap-1">
            <p v-if="selection.kind === 'commemorative'" class="m-0 text-body font-medium text-text-primary">{{ selection.release.title }}</p>
            <p class="m-0 text-chip text-text-secondary" data-testid="euro-grid-detail-years">{{ years }}</p>
            <p v-if="ownable" class="m-0 inline-flex items-center gap-1.5 text-body" :class="ownedText ? 'text-gold' : 'text-text-muted'" data-testid="euro-grid-detail-owned">
              <Check v-if="ownedText" :size="16" aria-hidden="true" />
              {{ ownedText || t('sets.euroGrid.notOwned') }}
            </p>
          </div>
        </div>

        <!-- A circulation coin: how many were struck each year, from Numista. -->
        <section v-if="selection.kind === 'circulation' && selection.country" class="flex flex-col gap-2" data-testid="euro-grid-mintages">
          <h3 class="section-label mb-0">{{ t('sets.euroGrid.mintages.title') }}</h3>
          <p v-if="mintages.state === 'loading'" class="m-0 text-body text-text-muted" role="status">{{ t('sets.euroGrid.mintages.loading') }}</p>
          <p v-else-if="mintages.state === 'message'" class="m-0 text-body text-text-secondary" role="status">{{ mintages.text }}</p>
          <template v-else>
            <div v-for="type in mintages.types" :key="type.typeId" class="flex flex-col gap-1">
              <p v-if="mintages.types.length > 1" class="m-0 text-chip font-medium text-text-secondary">{{ type.title }}</p>
              <table class="data-table text-body [&_td]:py-1.5 [&_td]:pr-3 [&_th]:py-1 [&_th]:pr-3">
                <thead>
                  <tr>
                    <th>{{ t('sets.euroGrid.mintages.year') }}</th>
                    <th v-if="hasMints(type.issues)">{{ t('sets.euroGrid.mintages.mint') }}</th>
                    <th class="text-right">{{ t('sets.euroGrid.mintages.mintage') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="issue in type.issues" :key="issue.id" data-testid="euro-grid-mintage">
                    <td class="whitespace-nowrap text-text-primary">
                      <span class="inline-flex items-center gap-1">
                        {{ issue.year }}
                        <Check v-if="issue.year !== undefined && ownedYears.includes(issue.year)" :size="14" class="text-gold" :aria-label="t('sets.euroGrid.owned')" />
                      </span>
                      <span v-if="issue.comment" class="block text-chip text-text-muted">{{ issue.comment }}</span>
                    </td>
                    <td v-if="hasMints(type.issues)" class="text-text-secondary">{{ issue.mintLetter }}</td>
                    <td class="text-right whitespace-nowrap text-text-primary">{{ issue.mintage != null ? formatNumber(issue.mintage) : t('sets.euroGrid.mintages.unknown') }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p class="m-0 text-chip text-text-muted">
              {{ t('sets.euroGrid.mintages.source') }}:
              <template v-for="(type, index) in mintages.types" :key="type.typeId">
                <template v-if="index">, </template>
                <SafeExternalLink :href="`https://en.numista.com/catalogue/pieces${type.typeId}.html`" class="text-gold">{{ type.title }}</SafeExternalLink>
              </template>
            </p>
          </template>
        </section>

        <!-- A commemorative: how many were struck, as the ECB says; adding it, and its page at the ECB. -->
        <section v-else-if="selection.kind === 'commemorative'" class="flex flex-col gap-3">
          <p class="m-0 text-body text-text-primary" data-testid="euro-grid-detail-volume">
            {{ selection.release.volume ? t('sets.euroGrid.volume', { volume: formatNumber(selection.release.volume) }) : t('sets.euroGrid.noVolume') }}
          </p>
          <div class="flex flex-wrap gap-2">
            <RouterLink v-if="!selection.release.owned" :to="releaseAddRoute(selection.release)" class="btn btn-primary btn-sm" data-testid="euro-grid-detail-add">
              {{ t('sets.euroGrid.add') }}
            </RouterLink>
            <!-- The wishlist's heart: saves it, or takes it off with a second press. -->
            <button
              v-if="!selection.release.owned || wishlisted"
              type="button"
              class="btn btn-secondary btn-sm"
              :aria-pressed="wishlisted"
              :disabled="saving || (wishlisted && !selection.release.wishlistCoinId)"
              :title="wishlistTitle"
              data-testid="euro-grid-detail-wishlist"
              @click="toggleWishlist(selection.release)"
            >
              <Heart :size="14" :class="wishlisted ? 'fill-current text-gold' : ''" aria-hidden="true" />
              {{ wishlisted ? t('collectionOverview.releases.onWishlist') : t('collectionOverview.releases.saveWishlist') }}
            </button>
            <SafeExternalLink :href="selection.release.pageUrl" class="btn btn-secondary btn-sm">{{ t('sets.euroGrid.ecbPage') }}</SafeExternalLink>
          </div>
        </section>
      </div>
    </template>
  </BaseModal>
</template>

<script setup lang="ts">
// A coin of the euro grid, chosen: its image, years and whether the
// collection has it. A circulation coin lists how many were struck each
// year (Numista's issues of the series' years, asked once a session for
// each coin, the collection's years ticked); a commemorative, how many the
// ECB says were struck, with buttons adding it to the collection and
// saving it to the wishlist (or taking it off).
import { computed, reactive, ref, useId, watch } from 'vue'
import { Check, Heart, X } from 'lucide-vue-next'
import { getEuroGridMintages, type CoinRelease, type EuroGridMintages, type NumistaIssueSummary } from '@/api/client'
import SafeExternalLink from '@/components/SafeExternalLink.vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import { useReleaseWishlist } from '@/composables/useReleaseWishlist'
import { useToast } from '@/composables/useToast'
import { t } from '@/i18n'
import { formatFaceValue, releaseCountryName } from '@/utils/coinReleases'
import { euroValueLabel, releaseYear, seriesYears, type EuroGridSelection } from '@/utils/euroGrid'
import { formatNumber } from '@/utils/numberFormat'
import { releaseAddRoute } from '@/utils/releasePrefill'

const props = defineProps<{ selection: EuroGridSelection | null }>()
const emit = defineEmits<{
  close: []
  /** A commemorative saved to the wishlist (with its wishlist coin) or taken off. */
  wishlist: [release: CoinRelease, wishlisted: boolean, coinId: number | null]
}>()

const { saveToWishlist, removeFromWishlist } = useReleaseWishlist()
const { showToast } = useToast()
const saving = ref(false)
const wishlisted = computed(() => props.selection?.kind === 'commemorative' && props.selection.release.wishlist === true)
const wishlistTitle = computed(() => {
  const release = props.selection?.kind === 'commemorative' ? props.selection.release : null
  if (!release?.wishlist) return t('collectionOverview.releases.saveWishlist')
  return release.wishlistCoinId ? t('collectionOverview.releases.removeWishlist') : t('collectionOverview.releases.onWishlist')
})

async function toggleWishlist(release: CoinRelease) {
  if (saving.value) return
  saving.value = true
  try {
    if (release.wishlist) {
      if (!release.wishlistCoinId) return
      try {
        await removeFromWishlist(release.wishlistCoinId)
        emit('wishlist', release, false, null)
        showToast(t('collectionOverview.releases.removedWishlist', { title: release.title }), 'success')
      } catch {
        showToast(t('collectionOverview.releases.removeWishlistFailed'), 'error')
      }
      return
    }
    try {
      const { result, coinId } = await saveToWishlist(release)
      emit('wishlist', release, true, coinId ?? null)
      showToast(result === 'saved'
        ? t('collectionOverview.releases.savedWishlist', { title: release.title })
        : t('collectionOverview.releases.alreadyWishlist'), result === 'saved' ? 'success' : 'info')
    } catch {
      showToast(t('collectionOverview.releases.wishlistFailed'), 'error')
    }
  } finally {
    saving.value = false
  }
}

const titleId = useId()

const heading = computed(() => {
  const selection = props.selection
  if (!selection) return ''
  if (selection.kind === 'commemorative') {
    return [formatFaceValue(selection.release.faceValue), releaseCountryName(selection.release.country), releaseYear(selection.release)].join(' · ')
  }
  const place = selection.country ? releaseCountryName(selection.country) : t('sets.euroGrid.commonSide')
  return `${euroValueLabel(selection.coin.value)} · ${place}`
})

const image = computed(() => {
  const selection = props.selection
  if (!selection) return ''
  return selection.kind === 'commemorative' ? selection.release.imageUrl : selection.coin.imageUrl ?? ''
})

const years = computed(() => {
  const selection = props.selection
  if (!selection) return ''
  return selection.kind === 'commemorative' ? String(releaseYear(selection.release)) : seriesYears(selection.series)
})

// The common side is no coin of its own to have.
const ownable = computed(() => props.selection?.kind === 'commemorative' || Boolean(props.selection?.country))
const ownedYears = computed(() => (props.selection?.kind === 'circulation' ? props.selection.coin.ownedYears : []))
const ownedText = computed(() => {
  const selection = props.selection
  if (!selection) return ''
  if (selection.kind === 'commemorative') return selection.release.owned ? t('sets.euroGrid.owned') : ''
  return selection.coin.ownedYears.length ? t('sets.euroGrid.ownedYears', { years: selection.coin.ownedYears.join(', ') }) : ''
})

type MintageView =
  | { state: 'loading' }
  | { state: 'message'; text: string }
  | { state: 'ready'; types: EuroGridMintages['types'] }

const mintages = reactive<{ state: MintageView['state']; text: string; types: EuroGridMintages['types'] }>({ state: 'loading', text: '', types: [] })
// Asked once a session for each coin of a series.
const answers = new Map<string, EuroGridMintages>()
let asking = 0

function show(answer: EuroGridMintages) {
  const messages: Record<string, string> = {
    no_issues: t('sets.euroGrid.mintages.none'),
    unconfigured: t('sets.euroGrid.mintages.unconfigured'),
    quota_limited: t('sets.euroGrid.mintages.quota'),
  }
  if (answer.status === 'ok' && answer.types.length) {
    Object.assign(mintages, { state: 'ready', text: '', types: answer.types })
    return
  }
  Object.assign(mintages, { state: 'message', text: messages[answer.status] ?? t('sets.euroGrid.mintages.failed'), types: [] })
}

async function loadMintages(country: string, value: Parameters<typeof getEuroGridMintages>[1], from: number, to?: number) {
  const key = [country, value, from, to ?? ''].join('|')
  const known = answers.get(key)
  if (known) {
    show(known)
    return
  }
  const request = ++asking
  Object.assign(mintages, { state: 'loading', text: '', types: [] })
  try {
    const answer = (await getEuroGridMintages(country, value, from, to)).data
    // Only an answer that stays is kept: Numista may answer later.
    if (answer.status === 'ok' || answer.status === 'no_issues') answers.set(key, answer)
    if (request === asking) show(answer)
  } catch {
    if (request === asking) Object.assign(mintages, { state: 'message', text: t('sets.euroGrid.mintages.failed'), types: [] })
  }
}

watch(() => props.selection, (selection) => {
  if (selection?.kind === 'circulation' && selection.country) {
    void loadMintages(selection.country, selection.coin.value, selection.series.from, selection.series.to)
  }
}, { immediate: true })

function hasMints(issues: NumistaIssueSummary[]): boolean {
  return issues.some((issue) => issue.mintLetter)
}
</script>
