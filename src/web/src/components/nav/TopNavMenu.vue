<template>
  <nav :aria-label="t('app.nav.label')" data-testid="top-nav">
    <ul class="m-0 flex list-none items-center p-0" :class="compact ? 'justify-around' : 'gap-0.5'">
      <li v-for="item in items" :key="item.id" :data-id="item.id">
        <!-- With pages under it: a list that opens as the pointer passes (on a
             phone, on a tap, across the screen, under its name). -->
        <NavDropdown
          v-if="item.children?.length"
          :label="item.label"
          :button-class="[itemClass, isActive(item) ? ACTIVE : '']"
          :hover="!compact"
          :sheet="compact"
        >
          <template #button>
            <component :is="item.icon" :size="compact ? 20 : 18" aria-hidden="true" />
            <template v-if="!compact">
              <span class="hidden lg:inline">{{ item.label }}</span>
              <ChevronDown :size="14" class="shrink-0 text-text-muted" aria-hidden="true" />
            </template>
          </template>
          <p v-if="compact" class="m-0 border-b border-border-subtle px-4 pt-2 pb-2.5 text-label font-semibold tracking-[0.08em] uppercase text-text-muted">{{ item.label }}</p>
          <router-link
            v-for="child in item.children"
            :key="child.id"
            :to="menuLink(child.to)"
            class="block px-4 text-text-secondary no-underline transition-colors hover:bg-gold-glow hover:text-gold"
            :class="[compact ? 'py-3 text-base' : 'py-2 text-body', child.id === activeChild(item)?.id ? 'text-gold' : '']"
            :data-testid="`top-nav-${child.id}`"
          >
            {{ child.label }}
          </router-link>
        </NavDropdown>
        <!-- One that does something rather than open a page: the agent. -->
        <button
          v-else-if="!item.to"
          type="button"
          :class="itemClass"
          :aria-label="item.label"
          :title="item.label"
          @click="$emit('action', item)"
        >
          <component :is="item.icon" :size="compact ? 20 : 18" aria-hidden="true" />
          <span v-if="!compact" class="hidden lg:inline">{{ item.label }}</span>
        </button>
        <router-link
          v-else
          :to="menuLink(item.to)"
          :class="[itemClass, isActive(item) ? ACTIVE : '']"
          :aria-label="item.label"
          :title="item.label"
        >
          <component :is="item.icon" :size="compact ? 20 : 18" aria-hidden="true" />
          <span v-if="!compact" class="hidden lg:inline">{{ item.label }}</span>
        </router-link>
      </li>
    </ul>
  </nav>
</template>

<script setup lang="ts">
// The app's menu in the top bar: each section in a row, in the order chosen
// in Settings; those with pages under them open a list. Between 768 and 1023
// pixels only their icons show; on a phone too, a little larger, and a tap
// opens a section's list across the screen, with its name above its pages.
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ChevronDown } from 'lucide-vue-next'
import NavDropdown from '@/components/nav/NavDropdown.vue'
import type { NavMenuItem } from '@/composables/useNavMenu'
import { menuLink } from '@/composables/useBackNavigation'
import { t } from '@/i18n'

const props = withDefaults(defineProps<{
  items: NavMenuItem[]
  /** A phone's: icons only, the lists across the screen. */
  compact?: boolean
}>(), { compact: false })
defineEmits<{ action: [item: NavMenuItem] }>()

const ITEM = 'flex items-center gap-1.5 rounded-sm border-0 bg-transparent py-2 text-body font-medium whitespace-nowrap text-text-secondary no-underline transition-colors hover:bg-gold-glow hover:text-gold cursor-pointer'
const ACTIVE = 'bg-gold-glow text-gold'
const itemClass = computed(() => `${ITEM} ${props.compact ? 'px-2' : 'px-2.5'}`)

const route = useRoute()

// A page and the pages under it ("/stats" and "/stats/timeline"); the gallery's "/" alone.
function matches(to: string): boolean {
  return route.path === to || (to !== '/' && route.path.startsWith(`${to}/`))
}

// The page open in a list: the most specific link that leads to it ("/stats/timeline" rather than "/stats").
function activeChild(item: NavMenuItem) {
  return item.children?.filter((child) => matches(child.to)).sort((a, b) => b.to.length - a.to.length)[0]
}

function isActive(item: NavMenuItem): boolean {
  return Boolean((item.to && matches(item.to)) || item.children?.some((child) => matches(child.to)))
}
</script>
