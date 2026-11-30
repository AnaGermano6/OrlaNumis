// The map's words for its coins or its banknotes: the banknotes' tab says
// "notas" where the coins' says "moedas".
import { t, type MessageKey, type MessageParams } from '@/i18n'

export type MapKind = 'coin' | 'banknote'

const BANKNOTE_KEYS: Partial<Record<MessageKey, MessageKey>> = {
  'map.country.coins': 'map.banknote.items',
  'map.country.empty': 'map.banknote.empty',
  'map.country.choose': 'map.banknote.choose',
  'map.country.showInGallery': 'map.banknote.showInList',
  'map.controls.metricCoins': 'map.banknote.metricItems',
  'map.controls.filtered': 'map.banknote.filtered',
  'map.target.progress': 'map.banknote.targetProgress',
  'map.target.complete': 'map.banknote.targetComplete',
  'map.legend.coins': 'map.banknote.legendItems',
  'map.extinct.tooltip': 'map.banknote.extinctTooltip',
  'map.panel.noCoins': 'map.banknote.noItems',
  'map.places.empty': 'map.banknote.placesEmpty',
  'collection.worldMap.countryCoins': 'map.banknote.countryItems',
  'collection.menu.showResults': 'banknotes.showResults',
}

/** The message for the coins, or its banknotes' version on the banknotes' tab. */
export function mapT(kind: MapKind, key: MessageKey, params?: MessageParams): string {
  return t(kind === 'banknote' ? BANKNOTE_KEYS[key] ?? key : key, params)
}
