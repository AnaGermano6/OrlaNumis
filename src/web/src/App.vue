<template>
  <div class="flex min-h-screen flex-col">
    <!-- The top bar: the arrow back (when there is a page to go back to; on
         a phone in the brand's place), the brand, the menu (on a phone, only
         its icons) and, on the right, the language (a wider screen's; a
         phone has it in Settings) and the account's menu. Its links are the
         menu's (see useBackNavigation). Adding floats (see below). -->
    <nav v-if="auth.isAuthenticated && !immersive" class="fixed inset-x-0 top-0 z-(--z-header) border-b border-border-subtle bg-surface/95 backdrop-blur-md">
      <div class="mx-auto flex h-[60px] max-w-[1200px] items-center justify-between gap-2 px-4 max-md:gap-1 max-md:px-2">
        <div class="flex min-w-0 flex-1 items-center gap-2 max-md:gap-1">
          <button
            v-if="backVisible"
            type="button"
            class="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-full border-0 bg-transparent p-0 text-gold transition-colors hover:bg-gold-glow focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
            :title="backLabel"
            :aria-label="backLabel"
            data-testid="app-back"
            @click="goBack"
          >
            <ArrowLeft :size="22" aria-hidden="true" />
          </button>
          <router-link v-if="!(isMobile && backVisible)" :to="menuLink('/collection')" class="flex shrink-0 items-center gap-2 rounded-sm px-1.5 py-1.5 no-underline transition-colors hover:bg-gold-glow" :title="t('nav.collectionOverview')" data-testid="brand-home">
            <img src="/coin-logo.jpg" :alt="t('app.brandFull')" class="h-9 w-9 rounded-full border-2 border-gold-dim object-cover" />
            <span class="hidden font-display text-lg font-semibold whitespace-nowrap text-gold xl:inline">Orla Numis</span>
          </router-link>
          <TopNavMenu :items="menuItems" :compact="isMobile" class="min-w-0" :class="{ 'flex-1': isMobile }" @action="handleMenuAction" />
        </div>
        <div class="flex shrink-0 items-center gap-1">
          <LanguageSwitcher v-if="!isMobile" class="mx-1" />
          <NavDropdown
            :label="t('app.nav.account')"
            align="right"
            :sheet="isMobile"
            button-class="flex items-center justify-center rounded-sm border-0 bg-transparent p-1.5 text-text-secondary transition-colors hover:bg-gold-glow hover:text-gold cursor-pointer"
            data-testid="account-menu"
          >
            <template #button><CircleUserRound :size="22" /></template>
            <router-link :to="menuLink('/settings')" :class="[ACCOUNT_ITEM, isMobile ? 'py-3 text-base' : 'py-2 text-body']">
              <Settings :size="16" aria-hidden="true" /> {{ t('nav.settings') }}
            </router-link>
            <router-link v-if="auth.isAdmin" :to="menuLink('/admin')" :class="[ACCOUNT_ITEM, isMobile ? 'py-3 text-base' : 'py-2 text-body']">
              <ShieldCheck :size="16" aria-hidden="true" /> {{ t('nav.admin') }}
            </router-link>
            <button type="button" :class="[ACCOUNT_ITEM, isMobile ? 'py-3 text-base' : 'py-2 text-body', 'w-full hover:!bg-red-400/10 hover:!text-red-400']" @click="handleLogout">
              <LogOut :size="16" aria-hidden="true" /> {{ t('nav.logout') }}
            </button>
          </NavDropdown>
        </div>
      </div>
    </nav>

    <!-- Room at the end of the page: on a phone, above the floating assistant button. -->
    <main
      class="flex-1 overflow-x-clip"
      :class="{
        'pt-[76px]': auth.isAuthenticated && !immersive,
        'pb-[calc(5.5rem+env(safe-area-inset-bottom))]': isMobile && !immersive,
        'pb-24': !isMobile && !immersive,
      }"
    >
      <router-view />
    </main>

    <Teleport to="body">
      <!-- PWA floating agent button -->
      <button
        v-if="isMobile && aiAvailable && auth.isAuthenticated && !showChat && !bulkSelectActive && !immersive && !overlayOpen"
        class="fixed z-(--z-fab) flex h-[52px] w-[52px] touch-none items-center justify-center rounded-full border border-border-accent bg-card text-gold shadow-card bottom-[calc(24px+env(safe-area-inset-bottom))] right-[calc(24px+env(safe-area-inset-right))]"
        :style="fabPositionStyle"
        @click="handleAgentFabClick"
        @pointerdown="startAgentFabDrag"
        @pointermove="moveAgentFabDrag"
        @pointerup="stopAgentFabDrag"
        @pointercancel="stopAgentFabDrag"
        :aria-label="t('app.openAgent')"
      >
        <Bot :size="22" />
      </button>

      <!-- Adding, from every page but those adding: a coin or a banknote,
           and what the page shown adds besides (see AddFab). The only button
           adding a coin or a banknote. On a phone above the agent's button
           and a gallery's search, as they float. -->
      <AddFab
        v-if="auth.isAuthenticated && !immersive && !onAddPage && !bulkSelectActive && !overlayOpen && !showChat"
        :is-mobile="isMobile"
        :bottom="`calc(${addFabBottom}px + env(safe-area-inset-bottom))`"
      />
    </Teleport>

    <!-- AI Agent Chat -->
    <CoinSearchChat v-if="showChat && aiAvailable" :initial-prompt="agentInitialPrompt" @close="closeAgentChat" />

    <!-- Email prompt modal for legacy users -->
    <BaseModal :open="showEmailPrompt" :aria-label="t('app.emailPrompt.title')" max-width="md:max-w-[360px]" @close="dismissEmailPrompt">
      <h3 class="mb-2">{{ t('app.emailPrompt.title') }}</h3>
      <p class="mb-0 text-base text-text-secondary">{{ t('app.emailPrompt.body') }}</p>
      <div class="form-group my-4">
        <input v-model="promptEmail" type="email" class="form-input" :placeholder="t('common.emailPlaceholder')" />
      </div>
      <div class="mt-6 flex justify-end gap-3">
        <button class="btn btn-secondary" @click="dismissEmailPrompt">{{ t('common.later') }}</button>
        <button class="btn btn-primary" @click="savePromptEmail" :disabled="!promptEmail">{{ t('common.save') }}</button>
      </div>
    </BaseModal>

    <BaseModal :open="showOnboardingPrompt" :aria-label="t('app.brandFull')" max-width="md:max-w-[360px]" @close="dismissOnboardingPrompt">
      <h3 class="mb-2">{{ t('app.brandFull') }}</h3>
      <p class="mb-0 text-base text-text-secondary">{{ t('app.onboarding.body') }}</p>
      <div class="mt-6 flex justify-end gap-3">
        <button class="btn btn-secondary" @click="dismissOnboardingPrompt">{{ t('common.notNow') }}</button>
        <button class="btn btn-primary" @click="openOnboardingGuide">{{ t('app.onboarding.openGuide') }}</button>
      </div>
    </BaseModal>

    <AppDialog />
    <AppToasts />
    <PwaInstallPrompt />
    <PwaUpdateBanner />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, CircleUserRound, Settings, ShieldCheck, LogOut, Bot } from 'lucide-vue-next'
import { updateProfile, getMe } from '@/api/client'
import { useBulkSelect } from '@/composables/useBulkSelect'
import { useLayout } from '@/composables/useLayout'
import { overlayOpen } from '@/composables/useOverlayLayer'
import BaseModal from '@/components/ui/BaseModal.vue'
import { useImmersiveShell } from '@/composables/useImmersiveShell'
import CoinSearchChat from '@/components/CoinSearchChat.vue'
import AppDialog from '@/components/AppDialog.vue'
import AppToasts from '@/components/AppToasts.vue'
import PwaInstallPrompt from '@/components/PwaInstallPrompt.vue'
import PwaUpdateBanner from '@/components/PwaUpdateBanner.vue'
import LanguageSwitcher from '@/components/LanguageSwitcher.vue'
import TopNavMenu from '@/components/nav/TopNavMenu.vue'
import AddFab from '@/components/nav/AddFab.vue'
import NavDropdown from '@/components/nav/NavDropdown.vue'
import { useNavMenu, type NavMenuItem } from '@/composables/useNavMenu'
import { menuLink, useBackButton } from '@/composables/useBackNavigation'
import { loadAiAvailability, resetAiAvailability, useAiAvailability } from '@/composables/useAiAvailability'
import { useFloatingButtons } from '@/composables/useFloatingButtons'
import { t } from '@/i18n'
import { loadCoinVocabulary, resetCoinVocabulary } from '@/i18n/coinVocabulary'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const { isMobile } = useLayout()
// Full-bleed surfaces (PWA coin capture) take the whole viewport; the nav bar
// and the floating agent button step aside while one is mounted.
const { immersive } = useImmersiveShell()

const showChat = ref(false)
const agentInitialPrompt = ref<string | null>(null)
const showEmailPrompt = ref(false)
const showOnboardingPrompt = ref(false)
const promptEmail = ref('')
const onboardingPromptKey = ref('')
const { bulkSelectActive } = useBulkSelect()
const agentFabPosition = ref<{ x: number; y: number } | null>(null)
const isDraggingAgentFab = ref(false)
const agentFabSuppressClick = ref(false)
const agentFabPointerId = ref<number | null>(null)
const agentFabPointerOffset = ref({ x: 0, y: 0 })
const agentFabDragStart = ref({ x: 0, y: 0 })

const AGENT_FAB_SIZE = 52
const AGENT_FAB_VIEWPORT_MARGIN = 8

interface OpenAgentChatEvent extends Event {
  detail?: {
    prompt?: string
  }
}

// The account menu's items (their height is the screen's).
const ACCOUNT_ITEM = 'flex items-center gap-2 border-0 bg-transparent px-4 text-left text-text-secondary no-underline transition-colors hover:bg-gold-glow hover:text-gold cursor-pointer'

const { items: menuItems } = useNavMenu()
const { visible: backVisible, label: backLabel, goBack } = useBackButton()
// Identifying a coin and the agent: only with the AI the admin set up.
const { aiAvailable } = useAiAvailability()
// The floating "+": none where a coin or a banknote is being added. On a
// phone it floats above the agent's button (with the AI) and a gallery's
// search (52 pixels each, 12 apart).
const { searchFloating } = useFloatingButtons()
const onAddPage = computed(() => route.path === '/add' || route.path === '/banknotes/add')
const addFabBottom = computed(() => 24 + (aiAvailable.value ? 64 : 0) + (searchFloating.value ? 64 : 0))

// The menu's one section that opens no page: the agent's chat.
function handleMenuAction(item: NavMenuItem) {
  if (item.id === 'agent') showChat.value = true
}

const fabPositionStyle = computed<Record<string, string> | undefined>(() => {
  if (!agentFabPosition.value) return undefined
  return {
    left: `${agentFabPosition.value.x}px`,
    top: `${agentFabPosition.value.y}px`,
    right: 'auto',
    bottom: 'auto',
  }
})

function clampAgentFabPosition(x: number, y: number): { x: number; y: number } {
  const maxX = Math.max(AGENT_FAB_VIEWPORT_MARGIN, window.innerWidth - AGENT_FAB_SIZE - AGENT_FAB_VIEWPORT_MARGIN)
  const maxY = Math.max(AGENT_FAB_VIEWPORT_MARGIN, window.innerHeight - AGENT_FAB_SIZE - AGENT_FAB_VIEWPORT_MARGIN)
  return {
    x: Math.min(Math.max(x, AGENT_FAB_VIEWPORT_MARGIN), maxX),
    y: Math.min(Math.max(y, AGENT_FAB_VIEWPORT_MARGIN), maxY),
  }
}

function startAgentFabDrag(event: PointerEvent) {
  if (event.pointerType === 'mouse' && event.button !== 0) return
  const target = event.currentTarget
  if (!(target instanceof HTMLElement)) return
  const rect = target.getBoundingClientRect()
  agentFabPointerId.value = event.pointerId
  agentFabPointerOffset.value = { x: event.clientX - rect.left, y: event.clientY - rect.top }
  agentFabDragStart.value = { x: event.clientX, y: event.clientY }
  isDraggingAgentFab.value = false
  target.setPointerCapture(event.pointerId)
}

function moveAgentFabDrag(event: PointerEvent) {
  if (agentFabPointerId.value !== event.pointerId) return
  const moved = Math.hypot(event.clientX - agentFabDragStart.value.x, event.clientY - agentFabDragStart.value.y) > 4
  if (moved) {
    isDraggingAgentFab.value = true
  }
  if (!isDraggingAgentFab.value) return
  const next = clampAgentFabPosition(
    event.clientX - agentFabPointerOffset.value.x,
    event.clientY - agentFabPointerOffset.value.y,
  )
  agentFabPosition.value = next
}

function stopAgentFabDrag(event: PointerEvent) {
  if (agentFabPointerId.value !== event.pointerId) return
  const target = event.currentTarget
  if (target instanceof HTMLElement && target.hasPointerCapture(event.pointerId)) {
    target.releasePointerCapture(event.pointerId)
  }
  agentFabPointerId.value = null
  if (isDraggingAgentFab.value) {
    agentFabSuppressClick.value = true
    window.setTimeout(() => {
      agentFabSuppressClick.value = false
    }, 0)
  }
}

function handleAgentFabClick(event: MouseEvent) {
  if (agentFabSuppressClick.value) {
    event.preventDefault()
    event.stopPropagation()
    return
  }
  showChat.value = true
}

function openAgentChat(prompt?: string) {
  agentInitialPrompt.value = prompt?.trim() || null
  showChat.value = true
}

function closeAgentChat() {
  showChat.value = false
  agentInitialPrompt.value = null
}

function handleOpenAgentChat(event: Event) {
  const prompt = (event as OpenAgentChatEvent).detail?.prompt
  openAgentChat(prompt)
}

function handleAgentFabViewportResize() {
  if (!agentFabPosition.value) return
  agentFabPosition.value = clampAgentFabPosition(agentFabPosition.value.x, agentFabPosition.value.y)
}

let accountGeneration = 0
watch(() => auth.isAuthenticated ? auth.user?.id : undefined, (userId) => {
  accountGeneration += 1
  showEmailPrompt.value = false
  showOnboardingPrompt.value = false
  resetCoinVocabulary()
  if (userId) {
    // Category/era display names are site-wide; every page that shows them reads this.
    void loadCoinVocabulary()
    void loadAiAvailability(true)
  } else {
    resetAiAvailability()
  }
}, { immediate: true, flush: 'sync' })

onMounted(async () => {
  window.addEventListener('resize', handleAgentFabViewportResize)
  window.addEventListener('open-agent-chat', handleOpenAgentChat)
  if (auth.isAuthenticated) {
    const currentAccountGeneration = accountGeneration
    try {
      const res = await getMe()
      if (currentAccountGeneration !== accountGeneration) return
      const data = res.data
      onboardingPromptKey.value = `onboardingPromptSeen:${data.id}`

      // Sync auth store with fresh server-side user data so preferences
      // changed elsewhere are always up-to-date.
      if (auth.user) {
        auth.user.pwaSwipeNavEnabled = data.pwaSwipeNavEnabled
        localStorage.setItem('user', JSON.stringify(auth.user))
      }

      if (data.emailMissing) {
        const dismissed = localStorage.getItem('emailPromptDismissed')
        if (!dismissed || Date.now() - Number.parseInt(dismissed, 10) > 7 * 24 * 60 * 60 * 1000) {
          showEmailPrompt.value = true
        }
      } else if (shouldShowOnboardingPrompt(data.createdAt, onboardingPromptKey.value)) {
        showOnboardingPrompt.value = true
      }
    } catch { /* ignore */ }
  }
})

function shouldShowOnboardingPrompt(createdAt: string, storageKey: string): boolean {
  if (!storageKey || localStorage.getItem(storageKey) === 'true') {
    return false
  }
  const createdAtMs = Date.parse(createdAt)
  if (Number.isNaN(createdAtMs)) {
    return false
  }
  const ageMs = Date.now() - createdAtMs
  return ageMs >= 0 && ageMs <= 14 * 24 * 60 * 60 * 1000
}

function dismissEmailPrompt() {
  showEmailPrompt.value = false
  localStorage.setItem('emailPromptDismissed', Date.now().toString())
}

function dismissOnboardingPrompt() {
  showOnboardingPrompt.value = false
  if (onboardingPromptKey.value) {
    localStorage.setItem(onboardingPromptKey.value, 'true')
  }
}

async function savePromptEmail() {
  if (!promptEmail.value) return
  try {
    await updateProfile({ email: promptEmail.value })
    showEmailPrompt.value = false
    localStorage.removeItem('emailPromptDismissed')
  } catch { /* ignore */ }
}

function openOnboardingGuide() {
  dismissOnboardingPrompt()
  router.push({ path: '/settings', query: { tab: 'help' } })
}

function handleLogout() {
  auth.logout()
  router.push('/login')
}

onUnmounted(() => {
  accountGeneration += 1
  window.removeEventListener('resize', handleAgentFabViewportResize)
  window.removeEventListener('open-agent-chat', handleOpenAgentChat)
})
</script>
