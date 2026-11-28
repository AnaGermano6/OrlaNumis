<template>
  <div class="flex flex-col gap-3 border-b border-border-subtle py-3" data-testid="settings-menu-order">
    <div class="flex flex-col gap-[0.15rem]">
      <span class="text-base font-medium">{{ t('settings.appearance.menuOrder') }}</span>
      <span class="text-sm text-text-muted">{{ t('settings.appearance.menuOrderHint') }}</span>
    </div>
    <ol class="m-0 flex list-none flex-col gap-1 p-0 md:max-w-sm">
      <li
        v-for="(item, index) in items"
        :key="item.id"
        class="flex items-center gap-3 rounded-md border border-border-subtle bg-input py-1 pr-1 pl-3"
        :data-id="item.id"
      >
        <component :is="item.icon" :size="18" class="shrink-0 text-gold" aria-hidden="true" />
        <span class="min-w-0 flex-1 truncate text-body text-text-primary">{{ item.label }}</span>
        <button
          type="button"
          :class="MOVE"
          :disabled="index === 0"
          :aria-label="t('settings.appearance.menuOrderUp', { label: item.label })"
          :title="t('settings.appearance.menuOrderUp', { label: item.label })"
          data-testid="menu-order-up"
          @click="move(item.id, -1)"
        >
          <ChevronUp :size="18" aria-hidden="true" />
        </button>
        <button
          type="button"
          :class="MOVE"
          :disabled="index === items.length - 1"
          :aria-label="t('settings.appearance.menuOrderDown', { label: item.label })"
          :title="t('settings.appearance.menuOrderDown', { label: item.label })"
          data-testid="menu-order-down"
          @click="move(item.id, 1)"
        >
          <ChevronDown :size="18" aria-hidden="true" />
        </button>
      </li>
    </ol>
  </div>
</template>

<script setup lang="ts">
// The order of the menu's sections in the top bar: each with a button to
// move it up and one to move it down. The menu follows at once.
import { ChevronDown, ChevronUp } from 'lucide-vue-next'
import { useNavMenu } from '@/composables/useNavMenu'
import { t } from '@/i18n'

const MOVE = 'flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-sm border-0 bg-transparent text-text-secondary transition-colors hover:bg-gold-glow hover:text-gold focus-visible:outline-2 focus-visible:outline-gold disabled:cursor-default disabled:opacity-30 disabled:hover:bg-transparent disabled:hover:text-text-secondary'

const { items, move } = useNavMenu()
</script>
