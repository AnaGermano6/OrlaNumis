<template>
  <div
    ref="root"
    class="fixed z-(--z-fab) flex flex-col items-end gap-2"
    :class="isMobile ? 'right-[calc(24px+env(safe-area-inset-right))]' : 'right-8 bottom-8'"
    :style="isMobile ? { bottom } : undefined"
    @keydown.esc="close(true)"
  >
    <!-- What to add, above the button: a coin, a banknote, and what the page adds. -->
    <div v-if="open" :id="menuId" role="menu" :aria-label="t('nav.add')" class="flex flex-col items-end gap-2" data-testid="add-menu">
      <component
        :is="option.to ? 'router-link' : 'button'"
        v-for="option in options"
        :key="option.id"
        v-bind="option.to ? { to: option.to } : { type: 'button' }"
        role="menuitem"
        class="flex cursor-pointer items-center gap-2 rounded-full border border-border-accent bg-card py-2 pr-4 pl-3 text-body font-medium whitespace-nowrap text-text-primary no-underline shadow-card transition-colors hover:border-gold hover:text-gold focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
        :data-testid="`add-${option.id}`"
        @click="choose(option)"
      >
        <component :is="option.icon" :size="18" class="shrink-0 text-gold" aria-hidden="true" />
        {{ option.label }}
      </component>
    </div>
    <button
      ref="button"
      type="button"
      class="flex cursor-pointer items-center justify-center rounded-full border border-border-accent bg-card text-gold shadow-card transition-colors hover:bg-gold hover:text-surface focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
      :class="[isMobile ? 'h-[52px] w-[52px]' : 'h-14 w-14', open ? '!bg-gold !text-surface' : '']"
      :aria-label="t('nav.add')"
      :title="t('nav.add')"
      aria-haspopup="menu"
      :aria-expanded="open"
      :aria-controls="open ? menuId : undefined"
      data-testid="add-fab"
      @click="open ? close() : show()"
    >
      <Plus :size="isMobile ? 24 : 26" class="transition-transform" :class="open ? 'rotate-45' : ''" aria-hidden="true" />
    </button>
  </div>
</template>

<script setup lang="ts">
// The floating "+", on every page but those adding a coin or a banknote:
// a tap opens what can be added, above it: a coin, a banknote, and what the
// page shown adds (the wishlist a wanted coin, in its dialog). A choice, a
// tap elsewhere, Escape or another page closes it.
import { computed, onBeforeUnmount, ref, useId, watch, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { Banknote, Coins, Heart, Plus } from 'lucide-vue-next'
import { useFloatingButtons } from '@/composables/useFloatingButtons'
import { t } from '@/i18n'

defineProps<{
  isMobile: boolean
  /** On a phone, how high above the bottom it floats (CSS). */
  bottom?: string
}>()

interface AddOption {
  id: string
  label: string
  icon: Component
  to?: string
  action?: () => void
}

const { pageOption } = useFloatingButtons()
const options = computed<AddOption[]>(() => [
  { id: 'coin', label: t('nav.addCoin'), icon: Coins, to: '/add' },
  { id: 'banknote', label: t('banknotes.add'), icon: Banknote, to: '/banknotes/add' },
  ...(pageOption.value ? [{ id: 'page', label: pageOption.value.label, icon: Heart, to: pageOption.value.to, action: pageOption.value.action }] : []),
])

const root = ref<HTMLElement | null>(null)
const button = ref<HTMLElement | null>(null)
const open = ref(false)
const menuId = `add-menu-${useId()}`
const route = useRoute()

function onDocumentClick(event: MouseEvent) {
  if (root.value && !root.value.contains(event.target as Node)) close()
}

function show() {
  open.value = true
  document.addEventListener('click', onDocumentClick)
}

function close(focusButton = false) {
  if (!open.value) return
  open.value = false
  document.removeEventListener('click', onDocumentClick)
  if (focusButton) button.value?.focus()
}

function choose(option: AddOption) {
  close()
  option.action?.()
}

watch(() => route.fullPath, () => close())
onBeforeUnmount(() => document.removeEventListener('click', onDocumentClick))
</script>
